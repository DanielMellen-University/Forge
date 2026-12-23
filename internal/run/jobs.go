package run

import "runtime"

// maxAutoJobs caps the automatic concurrency limit, so a machine with
// many cores does not start an unbounded number of commands at once.
const maxAutoJobs = 8

// effectiveJobs returns how many tasks may run at the same time. A
// Jobs value of zero or less means automatic: one task per CPU, up to
// maxAutoJobs.
func (r *Runner) effectiveJobs() int {
	if r.Jobs > 0 {
		return r.Jobs
	}
	n := runtime.NumCPU()
	if n > maxAutoJobs {
		n = maxAutoJobs
	}
	if n < 1 {
		n = 1
	}
	return n
}
