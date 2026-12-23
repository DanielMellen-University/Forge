package state

// Reasons a task is rebuilt. An empty reason means the task is up to date.
const (
	ReasonNoRecord      = "no previous build recorded"
	ReasonCommand       = "command or environment changed"
	ReasonInputs        = "inputs changed"
	ReasonInputChanged  = "input changed: "
	ReasonInputMissing  = "input missing: "
	ReasonOutputs       = "outputs changed"
	ReasonOutputMissing = "output missing: "
	ReasonOutputChanged = "output changed: "
	ReasonUpstream      = "dependency rebuilt: "
)

// Check decides whether a task must run. saved is the record of its last
// successful run, or nil when there is none. now is the snapshot of the
// task as it is on disk before this run. upstream is the name of a
// dependency that ran in this build, or "".
//
// It returns "" when the task is up to date, otherwise the reason it
// must run. Checks run in this order, and the first match wins:
//
//  1. no saved record
//  2. the execution hash (command or environment) differs
//  3. the set of declared inputs differs
//  4. a declared input went missing, or its hash differs
//  5. the set of declared outputs differs
//  6. a declared output is missing now, or its hash differs
//  7. a dependency ran in this build
func Check(saved *TaskState, now TaskState, upstream string) string {
	if saved == nil {
		return ReasonNoRecord
	}
	if saved.Commands != now.Commands {
		return ReasonCommand
	}
	if !sameKeys(saved.Inputs, now.Inputs) {
		return ReasonInputs
	}
	for _, p := range sortedKeys(now.Inputs) {
		// A missing input that was also missing last time has not
		// changed, so it does not force a rebuild by itself.
		if saved.Inputs[p] != now.Inputs[p] && now.Inputs[p] == Missing {
			return ReasonInputMissing + p
		}
		if saved.Inputs[p] != now.Inputs[p] {
			return ReasonInputChanged + p
		}
	}
	if !sameKeys(saved.Outputs, now.Outputs) {
		return ReasonOutputs
	}
	for _, p := range sortedKeys(now.Outputs) {
		if now.Outputs[p] == Missing {
			return ReasonOutputMissing + p
		}
		if saved.Outputs[p] != now.Outputs[p] {
			return ReasonOutputChanged + p
		}
	}
	if upstream != "" {
		return ReasonUpstream + upstream
	}
	return ""
}
