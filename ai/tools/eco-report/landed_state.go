package ecoreport

import (
	"os/exec"
	"regexp"
	"strings"

	"configs/ai/tools/shell"
)

var literalCommit = regexp.MustCompile(`^(?:[a-f0-9]{40}|[a-f0-9]{64})$`)

func (r *run) cmdWorkflowMode() {
	enabled, err := r.prototypeWorkflowEnabled()
	if err != nil {
		r.refuse(shell.Oneline(err.Error()))
	}
	if enabled {
		r.refusePrototypePending()
		r.line("terminal-v1")
		return
	}
	r.line("legacy")
}

// Read the two files from the same commit, never from a staged closure or a worktree.
func (r *run) cmdLandedState() {
	pin, slug := r.arg(1), r.arg(2)
	number := leadingNumber(slug)
	if !literalCommit.MatchString(pin) || number == "" || !isSlugCharset(slug) {
		r.refuse("landed-state requires a literal target commit and numbered intent slug")
	}
	git := func(args ...string) (string, error) {
		body, err := exec.Command("git", append([]string{"-C", r.root}, args...)...).Output()
		return string(body), err
	}
	commit, err := git("rev-parse", "--verify", pin+"^{commit}")
	if err != nil || strings.TrimSpace(commit) != pin {
		r.refuse("cannot verify the literal target commit")
	}
	marker := ".idsd/" + prototypeWorkflowMarker
	markerEntry, err := git("ls-tree", "--full-tree", pin, "--", marker)
	if err != nil {
		r.refuse("cannot inspect target workflow mode")
	}
	if markerEntry == "" {
		r.line("legacy")
		return
	}
	const regular = "100644 blob "
	if !strings.HasPrefix(markerEntry, regular) {
		r.refuse("target workflow marker must be an ordinary tracked file")
	}
	version, err := git("show", pin+":"+marker)
	if err != nil || version != "prototype-v1\n" {
		r.refuse("cannot verify target workflow marker")
	}
	path := ".idsd/" + prototypeStatesPath
	entry, err := git("ls-tree", "--full-tree", pin, "--", path)
	if err != nil || !strings.HasPrefix(entry, regular) {
		r.refuse("target commit has no ordinary tracked terminal state")
	}
	content, err := git("show", pin+":"+path)
	if err != nil {
		r.refuse("cannot read target terminal state")
	}
	states, err := decodePrototypeStates(strings.NewReader(content))
	if err != nil {
		r.refuse("cannot verify target terminal state: " + shell.Oneline(err.Error()))
	}
	state, ok := states[number]
	if !ok {
		r.line("unlanded")
		return
	}
	if state.slug != slug || state.status == "reserved" {
		r.refuse("target number has no matching published intent name")
	}
	active, err := git("ls-tree", "--full-tree", "-d", "--name-only", pin, "--", ".idsd/intents/")
	if err != nil {
		r.refuse("cannot inspect target active intent numbers")
	}
	for _, path := range strings.Fields(active) {
		if strings.HasPrefix(strings.TrimPrefix(path, ".idsd/intents/"), number+"-") {
			r.refuse("target number is both active and terminal")
		}
	}
	r.line("%s", state.status)
}
