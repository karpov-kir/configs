package ecoreport

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"configs/ai/tools/shell"
)

// The receipt is left in Git metadata if the outcome cannot be established.
type prototypeFinalizeAttempt struct {
	Slug, Worktree, Active, Archive, Registry, Outcome string
	IndexBefore, RegistryBefore, RegistryNext          string
	IntentBefore, ReportBefore, ExpectedTree           string
	Started                                            int64
	OwnSlot                                            bool
}

func prototypeDigest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func prototypeFileDigest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	return prototypeDigest(data), nil
}

func (r *run) prototypePendingPath() string {
	return r.gitCommonPath("idsd-prototype-finalize.pending")
}

func (r *run) prototypePendingError() error {
	path := r.prototypePendingPath()
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return fmt.Errorf("cannot inspect finalize receipt %s: %w", path, err)
	}
	return fmt.Errorf("unfinished finalize receipt %s; compare index, registry and ICE with recorded fingerprints before recovery", path)
}

func (r *run) refusePrototypePending() {
	if err := r.prototypePendingError(); err != nil {
		r.refuse(shell.Oneline(err.Error()))
	}
}

func (r *run) runPrototypeFinalize(slug, target, outcome string, ownSlot bool) {
	if r.repoMode() != "committed" {
		r.refuse("prototype requires a committed IDSD root")
	}
	r.refusePrototypePending()
	active := r.shipDir(slug)
	intent := filepath.Join(active, intentName)
	state, pending := r.preparePrototypeState(intent, slug, outcome)
	defer os.Remove(pending)
	prior, priorErr := os.ReadFile(state)
	next, nextErr := os.ReadFile(pending)
	index := r.gitPath("index")
	indexBefore, indexErr := prototypeFileDigest(index)
	intentBefore, intentErr := prototypeFileDigest(intent)
	reportBefore, reportErr := prototypeFileDigest(r.report)
	if priorErr != nil || nextErr != nil || indexErr != nil || intentErr != nil || reportErr != nil {
		r.refuse("prototype: cannot snapshot finalize inputs")
	}
	attempt := prototypeFinalizeAttempt{slug, r.root, active, target, state, outcome, indexBefore,
		prototypeDigest(prior), prototypeDigest(next), intentBefore, reportBefore, "", time.Now().UnixNano(), ownSlot}
	path := r.prototypePendingPath()
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		r.refuse("prototype: cannot create finalize receipt: " + shell.Oneline(err.Error()))
	}
	writeErr := json.NewEncoder(file).Encode(attempt)
	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		r.refuse("prototype: cannot persist finalize receipt " + shell.Oneline(path))
	}

	staged := false
	defer func() {
		if staged {
			return
		}
		if err := attempt.restore(index, prior); err != nil {
			r.errLines("prototype: recovery needs inspection: " + shell.Oneline(err.Error()))
			return
		}
		log := fmt.Sprintf("%s.%d.rolled-back", path, attempt.Started)
		if err := os.Rename(path, log); err != nil {
			r.errLines("prototype: restored active ICE but could not retire receipt " + shell.Oneline(path))
			return
		}
		r.errLines("prototype: prior state restored; finalize may be retried; receipt " + shell.Oneline(log))
	}()
	r.line("prototype: prepared %s state for %s under the merge slot", outcome, slug)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		r.refuse("prototype: cannot create archive directory: " + shell.Oneline(err.Error()))
	}
	if err := os.Rename(active, target); err != nil {
		r.refuse("prototype: could not move intent to archive: " + shell.Oneline(err.Error()))
	}
	r.activatePrototypeState(pending, state)
	paths := append(r.archivedStagePaths(slug), state)
	expectedTree, err := r.prototypeIndexTree(index, paths)
	if err != nil {
		r.refuse("prototype: cannot prepare expected staged tree: " + shell.Oneline(err.Error()))
	}
	attempt.ExpectedTree = expectedTree
	receipt, err := json.Marshal(attempt)
	if err != nil {
		r.refuse("prototype: cannot encode expected staged tree")
	}
	if err := prototypeRestoreRegistry(path, receipt); err != nil {
		r.refuse("prototype: cannot persist expected staged tree: " + shell.Oneline(err.Error()))
	}
	staging := r.stageArchivedShip(slug, state)
	staged = true
	actual, err := r.prototypeIndexTree(index, nil)
	if err != nil || actual != expectedTree {
		r.refuse("prototype: staged tree does not match the finalize receipt")
	}
	r.finishPrototypeFinalize(slug, target, staging, path)
}

func (r *run) prototypeIndexTree(index string, stage []string) (string, error) {
	file, err := os.CreateTemp("", "idsd-index-verify-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	body, err := os.ReadFile(index)
	if err == nil {
		_, err = file.Write(body)
	}
	closeErr := file.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	run := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"-C", r.root}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_INDEX_FILE="+file.Name(), "GIT_OPTIONAL_LOCKS=0")
		return cmd.Output()
	}
	if len(stage) != 0 {
		if _, err := run(append([]string{"add", "--"}, stage...)...); err != nil {
			return "", err
		}
	}
	tree, err := run("write-tree")
	return strings.TrimSpace(string(tree)), err
}

func (r *run) resumePrototypeFinalize(slug, outcome string) bool {
	path := r.prototypePendingPath()
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		return false
	}
	check := func() { r.refusePrototypePending() }
	if !shell.IsRegularFile(path) || shell.IsSymlink(path) {
		check()
	}
	body, err := os.ReadFile(path)
	var attempt prototypeFinalizeAttempt
	if err != nil || json.Unmarshal(body, &attempt) != nil || attempt.Slug != slug ||
		attempt.Outcome != outcome || attempt.Worktree != r.root || attempt.Active != r.shipDir(slug) ||
		attempt.Archive != r.archiveDir(slug) ||
		attempt.Registry != filepath.Join(r.idsdDir, prototypeStatesPath) ||
		attempt.ExpectedTree == "" {
		check()
	}
	held := r.readMergeSlot()
	if held != nil && (held.intent != slug || held.worktree != r.root) {
		check()
	}
	tree, treeErr := r.prototypeIndexTree(r.gitPath("index"), nil)
	state, stateErr := prototypeFileDigest(attempt.Registry)
	active, activeErr := prototypeFileDigest(filepath.Join(attempt.Active, intentName))
	archived, archiveErr := prototypeFileDigest(filepath.Join(attempt.Archive, intentName))
	report, reportErr := prototypeFileDigest(filepath.Join(attempt.Archive, agentsDirName, reportName))
	if treeErr != nil || tree != attempt.ExpectedTree || stateErr != nil || state != attempt.RegistryNext ||
		activeErr != nil || active != "absent" || archiveErr != nil || archived != attempt.IntentBefore ||
		reportErr != nil || (report != attempt.ReportBefore && report != "absent") {
		check()
	}
	if tookSlot := r.takeMergeSlot(slug, false); tookSlot {
		defer r.releaseMergeSlot()
	}
	r.setReportPaths(slug)
	r.finishPrototypeFinalize(slug, attempt.Archive, " and verified staged", path)
	// The unfinished receipt can outlive the process that acquired this slot.
	if attempt.OwnSlot {
		r.releaseMergeSlot()
	}
	return true
}

func (r *run) finishPrototypeFinalize(slug, target, staging, path string) {
	if err := os.Remove(filepath.Join(target, agentsDirName, reportName)); err != nil && !os.IsNotExist(err) {
		r.refuse("cannot retire the archived report; finalize receipt kept: " + shell.Oneline(err.Error()))
	}
	if err := os.RemoveAll(r.stageReturnsDir); err != nil {
		r.refuse("cannot clear stage receipts; finalize receipt kept: " + shell.Oneline(err.Error()))
	}
	r.clearResultManifest()
	rmdirIfEmpty(r.intentsDir)
	if err := os.Remove(path); err != nil {
		r.refuse("prototype: staged archive and state; inspect receipt before continuing: " + shell.Oneline(path))
	}
	r.line("finalized %s — it is archived%s at %s", slug, staging, target)
}

func (a prototypeFinalizeAttempt) restore(index string, prior []byte) error {
	indexNow, err := prototypeFileDigest(index)
	if err != nil || indexNow != a.IndexBefore {
		return fmt.Errorf("index diverged; preserve the pending receipt before recovering")
	}
	stateNow, err := prototypeFileDigest(a.Registry)
	if err != nil || (stateNow != a.RegistryBefore && stateNow != a.RegistryNext) {
		return fmt.Errorf("terminal registry diverged; preserve the pending receipt")
	}
	active, err := prototypeFileDigest(filepath.Join(a.Active, intentName))
	if err != nil {
		return err
	}
	archived, err := prototypeFileDigest(filepath.Join(a.Archive, intentName))
	if err != nil {
		return err
	}
	switch {
	case active == a.IntentBefore && archived == "absent":
	case active == "absent" && archived == a.IntentBefore:
		if err := os.Rename(a.Archive, a.Active); err != nil {
			return err
		}
	default:
		return fmt.Errorf("ICE locations no longer match the finalize receipt")
	}
	if stateNow == a.RegistryNext {
		return prototypeRestoreRegistry(a.Registry, prior)
	}
	return nil
}

func prototypeRestoreRegistry(path string, body []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".terminal-states-rollback-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(body)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
