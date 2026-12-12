package ecoreport

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"configs/ai/tools/shell"
)

func (r *run) prototypeNamedState(name string) (string, bool) {
	workflow, err := r.readPrototypeWorkflow()
	if err != nil {
		r.refuse("cannot read workflow state: " + shell.Oneline(err.Error()))
	}
	number := leadingNumber(name)
	state, ok := workflow.terminal[number]
	if !ok {
		return "", false
	}
	if state.slug != name || state.status == "reserved" {
		r.refuse("terminal number " + number + " has no matching published intent name")
	}
	if state.status == "built" {
		return "done", true
	}
	return "declined", true
}

// Local branch reservations and checkout claims complement the published numbers.
// The common Git directory shares an exclusive claim across linked worktrees.
func (r *run) cmdPrototypeReserveNumber() {
	pin := r.arg(1)
	head, err := exec.Command("git", "-C", r.root, "rev-parse", "HEAD").Output()
	if err != nil || !literalCommit.MatchString(pin) || strings.TrimSpace(string(head)) != pin {
		r.refuse("reserve-number requires the exact published parent checked out at HEAD")
	}
	enabled, err := r.prototypeWorkflowEnabled()
	if err != nil || !enabled {
		r.refuse("number reservation requires configured workflow states")
	}
	w, err := r.readPrototypeWorkflow()
	if err != nil {
		r.refuse("cannot read occupied numbers: " + shell.Oneline(err.Error()))
	}
	highest := 0
	observe := func(number string) {
		if n, err := strconv.Atoi(number); err == nil {
			highest = max(highest, n)
		}
	}
	for number := range w.terminal {
		observe(number)
	}
	for number := range w.active {
		observe(number)
	}
	refs, err := exec.Command("git", "-C", r.root, "for-each-ref", "--format=%(objectname)", "refs/heads").Output()
	if err != nil {
		r.refuse("cannot enumerate local intent branches")
	}
	for _, oid := range strings.Fields(string(refs)) {
		names, err := exec.Command("git", "-C", r.root, "ls-tree", "-z", "-d", "--name-only", oid, ".idsd/intents/").Output()
		if err != nil {
			r.refuse("cannot inspect local branch intent numbers")
		}
		for _, name := range strings.Split(string(names), "\x00") {
			observe(leadingNumber(filepath.Base(name)))
		}
	}
	dir := r.gitCommonPath("idsd-prototype-number-claims")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		r.refuse("cannot create number claim directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		r.refuse("cannot inspect number claims")
	}
	for _, entry := range entries {
		observe(entry.Name())
	}
	for n := highest + 1; n <= 999; n++ {
		number := fmt.Sprintf("%03d", n)
		claim, err := os.OpenFile(filepath.Join(dir, number), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			r.refuse("cannot claim number " + number)
		}
		_, writeErr := fmt.Fprintln(claim, r.root)
		closeErr := claim.Close()
		if writeErr != nil || closeErr != nil {
			r.refuse("number " + number + " was claimed but its receipt needs inspection")
		}
		r.line("%s", number)
		return
	}
	r.refuse("no three-digit intent numbers remain")
}
