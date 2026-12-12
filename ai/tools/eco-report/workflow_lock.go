package ecoreport

import (
	"os"
	"syscall"

	"configs/ai/tools/shell"
)

// The lock covers the full command, including forward and reverse edge reads.
// It uses a stable filename because each closure atomically replaces the registry.
func (r *run) holdWorkflow(write bool) func() {
	enabled, err := r.prototypeWorkflowEnabled()
	if err != nil {
		r.refuse("cannot read workflow configuration: " + shell.Oneline(err.Error()))
	}
	if !enabled {
		return func() {}
	}
	path := r.gitCommonPath("idsd-workflow.lock")
	handle, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0o600)
	if err != nil {
		r.refuse("cannot open workflow lock: " + shell.Oneline(err.Error()))
	}
	opened, statErr := handle.Stat()
	named, nameErr := os.Lstat(path)
	if statErr != nil || nameErr != nil || !opened.Mode().IsRegular() || !os.SameFile(opened, named) {
		handle.Close()
		r.refuse("workflow lock is no longer a regular file at its original path")
	}
	if stat, ok := opened.Sys().(*syscall.Stat_t); !ok || stat.Nlink != 1 {
		handle.Close()
		r.refuse("workflow lock must have exactly one name")
	}
	mode := syscall.LOCK_SH
	if write {
		mode = syscall.LOCK_EX
	}
	if err := syscall.Flock(int(handle.Fd()), mode|syscall.LOCK_NB); err != nil {
		handle.Close()
		r.refuse("workflow operation is busy or unavailable; retry after it ends: " + shell.Oneline(err.Error()))
	}
	return func() { _ = handle.Close() }
}
