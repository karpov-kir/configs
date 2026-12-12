package ecoreport

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"configs/ai/tools/shell"
)

// This fixture path and row syntax serve the prototype only.
const prototypeStatesPath = "for-agents/supporting/terminal-states.prototype"
const prototypeWorkflowMarker = "for-agents/supporting/terminal-states.enabled"

func (r *run) prototypeWorkflowEnabled() (bool, error) {
	root, err := os.OpenRoot(r.idsdDir)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer root.Close()
	info, err := root.Lstat(prototypeWorkflowMarker)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("workflow marker must be a regular file")
	}
	file, err := root.Open(prototypeWorkflowMarker)
	if err != nil {
		return false, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false, fmt.Errorf("workflow marker changed before reading")
	}
	body, err := io.ReadAll(io.LimitReader(file, 64))
	if err != nil {
		return false, err
	}
	if string(body) != "prototype-v1\n" {
		return false, fmt.Errorf("unknown workflow marker version")
	}
	return true, nil
}

type prototypeNumberState struct {
	status, slug string
}

func (r *run) prototypeTerminalStates() (map[string]prototypeNumberState, error) {
	root, err := os.OpenRoot(r.idsdDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(prototypeStatesPath)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", prototypeStatesPath)
	}
	file, err := root.Open(prototypeStatesPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%s changed before reading", prototypeStatesPath)
	}

	return decodePrototypeStates(file)
}

func decodePrototypeStates(source io.Reader) (map[string]prototypeNumberState, error) {
	states := make(map[string]prototypeNumberState)
	scan := bufio.NewScanner(source)
	for line := 1; scan.Scan(); line++ {
		fields := strings.Fields(scan.Text())
		if len(fields) == 0 {
			continue
		}
		if (len(fields) != 2 && len(fields) != 3) || len(fields[0]) != 3 || strings.Trim(fields[0], "0123456789") != "" {
			return nil, fmt.Errorf("line %d: expected an intent number and terminal status", line)
		}
		number, status := fields[0], fields[1]
		if status != "built" && status != "declined" && status != "reserved" {
			return nil, fmt.Errorf("line %d: unknown terminal status %q for %s", line, shell.Oneline(status), number)
		}
		if _, exists := states[number]; exists {
			return nil, fmt.Errorf("line %d: duplicate terminal states for %s", line, number)
		}
		var slug string
		if len(fields) == 3 {
			slug = fields[2]
			if status == "reserved" || !isSlugCharset(slug) || leadingNumber(slug) != number {
				return nil, fmt.Errorf("line %d: invalid name for number %s", line, number)
			}
		}
		states[number] = prototypeNumberState{status, slug}
	}
	return states, scan.Err()
}

// preparePrototypeState writes the next registry bytes to a temporary file.
// Readers cannot see the next state until the archive move succeeds.
func (r *run) preparePrototypeState(intent, slug, want string) (string, string) {
	number := leadingNumber(slug)
	if len(number) != 3 || yamlValue(intent, "status") != want {
		r.refuse("prototype: expected a numbered intent with status " + want)
	}
	states, err := r.prototypeTerminalStates()
	if err != nil {
		r.refuse("prototype: cannot read the terminal states: " + shell.Oneline(err.Error()))
	}
	if _, found := states[number]; found {
		r.refuse("prototype: terminal state already exists for " + number)
	}
	states[number] = prototypeNumberState{want, slug}
	numbers := make([]string, 0, len(states))
	for number := range states {
		numbers = append(numbers, number)
	}
	slices.Sort(numbers)
	var content strings.Builder
	for _, number := range numbers {
		state := states[number]
		fmt.Fprintf(&content, "%s %s", number, state.status)
		if state.slug != "" {
			fmt.Fprintf(&content, " %s", state.slug)
		}
		content.WriteByte('\n')
	}
	active := filepath.Join(r.idsdDir, prototypeStatesPath)
	r.assertRealPathParents(active, "no terminal state was prepared")
	file, err := os.CreateTemp(filepath.Dir(active), ".terminal-states-pending-*")
	if err != nil {
		r.refuse("prototype: cannot prepare terminal state: " + shell.Oneline(err.Error()))
	}
	_, writeErr := file.WriteString(content.String())
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(file.Name())
		r.refuse("prototype: cannot finish writing pending terminal state")
	}
	return active, file.Name()
}

func (r *run) activatePrototypeState(pending, active string) {
	if err := os.Rename(pending, active); err != nil {
		r.refuse("prototype: archive moved but terminal state was not installed: " + shell.Oneline(err.Error()))
	}
}

// A declined ICE has the recorded decision in its active file before it is moved.
func (r *run) cmdCloseDeclined(slug string) {
	if slug == "" || reportNameFor(slug) != slug || leadingNumber(slug) == "" || r.repoMode() != "committed" {
		r.refuse("expected a numbered decline in committed IDSD")
	}
	enabled, err := r.prototypeWorkflowEnabled()
	if err != nil || !enabled {
		r.refuse("decline closure requires configured terminal states")
	}
	if r.resumePrototypeFinalize(slug, "declined") {
		return
	}
	r.setReportPaths(slug)
	r.assertScratchDirsAreReal("nothing was recorded")
	target := r.archiveDir(slug)
	r.assertRealPathParents(filepath.Join(target, intentName), "nothing was recorded")
	if shell.PathExists(target) || shell.IsSymlink(target) {
		r.refuse("decline archive target already exists")
	}
	intent := filepath.Join(r.shipDir(slug), intentName)
	r.assertRealPathParents(intent, "nothing was recorded")
	if !shell.IsRegularFile(intent) || shell.IsSymlink(intent) {
		r.refuse("decline requires a regular active ICE")
	}
	tookSlot := r.takeMergeSlot(slug, false)
	if tookSlot {
		defer r.releaseMergeSlot()
	}
	r.runPrototypeFinalize(slug, target, "declined", tookSlot)
}
