package ecoreport

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"configs/ai/tools/shell"
)

type prototypeIntent struct {
	slug, title, status, milestone string
	links                          []prototypeLink
}

type prototypeLink struct {
	source, kind, target string
}

type prototypeWorkflow struct {
	active   map[string]prototypeIntent
	terminal map[string]prototypeNumberState
}

func prototypeLinks(number string, lines []string) []prototypeLink {
	var links []prototypeLink
	for _, kind := range append([]string{"depends-on"}, existenceOnlyRelations...) {
		for _, target := range linkNumbers(lines, kind) {
			links = append(links, prototypeLink{number, kind, target})
		}
	}
	return links
}

func (r *run) readPrototypeWorkflow() (*prototypeWorkflow, error) {
	if err := r.prototypePendingError(); err != nil {
		return nil, err
	}
	terminal, err := r.prototypeTerminalStates()
	if err != nil {
		return nil, err
	}
	active := make(map[string]prototypeIntent)
	entries, err := os.ReadDir(r.intentsDir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, entry := range entries {
		slug := entry.Name()
		number := leadingNumber(slug)
		if number == "" {
			continue
		}
		path := filepath.Join(r.intentsDir, slug, intentName)
		if !entry.IsDir() || shell.IsSymlink(path) || !shell.IsRegularFile(path) {
			return nil, fmt.Errorf("active intent %s has no regular ICE", shell.Oneline(slug))
		}
		if _, exists := active[number]; exists {
			return nil, fmt.Errorf("duplicate active number %s", number)
		}
		if _, exists := terminal[number]; exists {
			return nil, fmt.Errorf("number %s has both an active intent and a terminal state", number)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		active[number] = prototypeIntent{slug, yamlValue(path, "title"), yamlValue(path, "status"), yamlValue(path, "milestone"), prototypeLinks(number, shell.SplitLines(string(body)))}
	}
	return &prototypeWorkflow{active, terminal}, nil
}

func (w *prototypeWorkflow) resolve(link prototypeLink) (string, bool, error) {
	if intent, ok := w.active[link.target]; ok {
		return intent.status, false, nil
	}
	if state, ok := w.terminal[link.target]; ok && state.status != "reserved" {
		return state.status, true, nil
	}
	return "", false, fmt.Errorf("%s %s has no active intent or recorded terminal state", link.kind, link.target)
}

func (r *run) prototypeForwardFindings(lines []string) []string {
	links := prototypeLinks("", lines)
	workflow, err := r.readPrototypeWorkflow()
	if err != nil {
		return []string{"  cannot verify workflow states: " + shell.Oneline(err.Error())}
	}
	var findings []string
	for _, link := range links {
		status, terminal, err := workflow.resolve(link)
		switch {
		case err != nil:
			findings = append(findings, "  "+err.Error())
		case link.kind == "depends-on" && (!terminal || status != "built"):
			findings = append(findings, "  depends-on "+link.target+" is "+shell.Oneline(status)+" and has no terminal built state")
		}
	}
	return findings
}

func (r *run) cmdPrototypeRoadmap() {
	enabled, err := r.prototypeWorkflowEnabled()
	if err != nil || !enabled {
		r.refuse("cannot generate prototype roadmap without a valid workflow marker")
	}
	workflow, err := r.readPrototypeWorkflow()
	if err != nil {
		r.refuse("cannot generate roadmap: " + shell.Oneline(err.Error()))
	}
	body, err := workflow.roadmap()
	if err != nil {
		r.refuse("cannot generate roadmap: " + shell.Oneline(err.Error()))
	}
	r.line("%s", strings.TrimSuffix(body, "\n"))
}

func (w *prototypeWorkflow) roadmap() (string, error) {
	groups := make(map[string][]string)
	var numbers, milestones []string
	for number, intent := range w.active {
		switch intent.status {
		case "draft", "approved":
		case "built", "declined":
			continue
		default:
			return "", fmt.Errorf("open intent %s has invalid status %q", number, intent.status)
		}
		if intent.title == "" || intent.milestone == "" {
			return "", fmt.Errorf("open intent %s has no title or milestone", number)
		}
		if !isSlugCharset(intent.slug) {
			return "", fmt.Errorf("invalid intent slug for %s", number)
		}
		if _, ok := groups[intent.milestone]; !ok {
			milestones = append(milestones, intent.milestone)
		}
		groups[intent.milestone] = append(groups[intent.milestone], number)
		numbers = append(numbers, number)
	}
	slices.Sort(milestones)
	slices.Sort(numbers)
	var out strings.Builder
	out.WriteString("# Roadmap\n\nGenerated from open intent frontmatter and workflow states; do not hand-edit.\n")
	for _, milestone := range milestones {
		title := milestone
		if milestone == "none" {
			title = "Unscheduled"
		}
		fmt.Fprintf(&out, "\n## %s\n\n| # | Title | Status |\n|---|---|---|\n", title)
		rows := groups[milestone]
		slices.Sort(rows)
		for _, n := range rows {
			intent := w.active[n]
			fmt.Fprintf(&out, "| %s | [%s](intents/%s/intent.md) | %s |\n", n, prototypeMarkdownLabel(intent.title), intent.slug, intent.status)
		}
	}
	var links []prototypeLink
	for _, source := range numbers {
		for _, link := range w.active[source].links {
			if _, _, err := w.resolve(link); err != nil {
				return "", fmt.Errorf("intent %s: %w", source, err)
			}
			links = append(links, link)
		}
	}
	depths, prerequisites, err := w.graphDepths(numbers, links)
	if err != nil {
		return "", err
	}
	var visible []string
	parked, deep, throughParked := 0, 0, 0
	var declinedBlocked []string
	for _, n := range numbers {
		switch {
		case depths[n] == -2:
			declinedBlocked = append(declinedBlocked, n)
		case prototypeParked(w.active[n]):
			parked++
		case depths[n] < 0:
			throughParked++
		case depths[n] > 3:
			deep++
		default:
			visible = append(visible, n)
		}
	}
	if len(visible) > 0 {
		out.WriteString("\n## Build graph\n\n```mermaid\ngraph TD\n")
		for _, n := range visible {
			fmt.Fprintf(&out, "  I%s[\"%s\"]\n", n, n)
		}
		for _, from := range visible {
			for _, to := range visible {
				if slices.Contains(prerequisites[to], from) {
					fmt.Fprintf(&out, "  I%s --> I%s\n", from, to)
				}
			}
		}
		out.WriteString("```\n")
		fmt.Fprintf(&out, "\nOmitted: %d parked, %d deeper than three levels, %d dependent on parked intents.\n", parked, deep, throughParked)
	}
	if len(declinedBlocked) > 0 {
		fmt.Fprintf(&out, "\nBlocked by declined prerequisites: %s.\n", strings.Join(declinedBlocked, ", "))
	}
	if len(links) > 0 {
		out.WriteString("\n## Working links\n\n| Open intent | Relation | Target | Target status |\n|---|---|---|---|\n")
		for _, link := range links {
			status, _, _ := w.resolve(link)
			fmt.Fprintf(&out, "| %s | %s | %s | %s |\n", link.source, link.kind, link.target, status)
		}
	}
	return out.String(), nil
}

func prototypeMarkdownLabel(label string) string {
	return strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "|", "\\|").Replace(label)
}

func prototypeParked(intent prototypeIntent) bool {
	return intent.milestone == "vnext" || intent.milestone == "none"
}

func (w *prototypeWorkflow) graphDepths(numbers []string, links []prototypeLink) (map[string]int, map[string][]string, error) {
	prerequisites := make(map[string][]string)
	declined := make(map[string]bool)
	for _, link := range links {
		if link.kind == "depends-on" && w.terminal[link.target].status == "declined" {
			declined[link.source] = true
		}
		if !slices.Contains(numbers, link.target) {
			continue
		}
		switch link.kind {
		case "depends-on":
			prerequisites[link.source] = append(prerequisites[link.source], link.target)
		case "blocks":
			prerequisites[link.target] = append(prerequisites[link.target], link.source)
		}
	}
	depths := make(map[string]int)
	visiting := make(map[string]bool)
	var visit func(string) (int, error)
	visit = func(number string) (int, error) {
		if depth, ok := depths[number]; ok {
			return depth, nil
		}
		if visiting[number] {
			return 0, fmt.Errorf("cycle in open build graph at %s", number)
		}
		visiting[number] = true
		depth, hidden := 1, prototypeParked(w.active[number])
		blocked := declined[number]
		for _, prior := range prerequisites[number] {
			level, err := visit(prior)
			if err != nil {
				return 0, err
			}
			hidden = hidden || level < 0
			blocked = blocked || level == -2
			depth = max(depth, level+1)
		}
		delete(visiting, number)
		if hidden {
			depth = -1
		}
		if blocked {
			depth = -2
		}
		depths[number] = depth
		return depth, nil
	}
	for _, number := range numbers {
		if _, err := visit(number); err != nil {
			return nil, nil, err
		}
	}
	return depths, prerequisites, nil
}
