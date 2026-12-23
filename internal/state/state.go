package state

import (
	"os"
	"sort"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// DirName is the folder, next to the build file, that holds build state.
const DirName = ".forge"

// FileName is the state file inside DirName.
const FileName = "state.json"

// Version is the state file format version. A file with another version
// is ignored and rebuilt.
const Version = 1

// State is the saved result of earlier successful task runs.
type State struct {
	Version int                  `json:"version"`
	Tasks   map[string]TaskState `json:"tasks"`
}

// TaskState describes one task after its last successful run.
type TaskState struct {
	// Commands is the execution hash (arguments and explicit environment) when the task ran.
	Commands string `json:"commands"`
	// Inputs maps each literal or expanded input, by Key, to its hash before the run.
	Inputs map[string]string `json:"inputs"`
	// Outputs maps each declared output, by Key, to its hash after the run.
	Outputs map[string]string `json:"outputs"`
}

// New returns an empty state.
func New() *State {
	return &State{Version: Version, Tasks: map[string]TaskState{}}
}

// HashFiles hashes each path and returns the hashes by Key.
func HashFiles(dir string, paths []string) (map[string]string, error) {
	out := make(map[string]string, len(paths))
	for _, p := range paths {
		h, err := HashFile(dir, p)
		if err != nil {
			return nil, err
		}
		out[Key(p)] = h
	}
	return out, nil
}

// Snapshot returns the current state of t: its command hash and the
// hashes of its inputs and outputs as they are on disk now.
func Snapshot(dir string, t *buildfile.Task) (TaskState, error) {
	return SnapshotWithEnvironment(dir, t, nil)
}

// SnapshotWithEnvironment takes the same filesystem snapshot as Snapshot
// and fingerprints the configured environment with the arguments.
func SnapshotWithEnvironment(dir string, t *buildfile.Task, env []string) (TaskState, error) {
	return SnapshotWithScope(dir, t, env, "")
}

// SnapshotWithScope excludes other profiles' generated artifacts from broad input globs.
func SnapshotWithScope(dir string, t *buildfile.Task, env []string, outputRoot string) (TaskState, error) {
	inputs, err := buildfile.ExpandProfileInputs(os.DirFS(dir), t.Inputs, outputRoot)
	if err != nil {
		return TaskState{}, err
	}
	outputs := texts(t.Outputs)
	in, err := HashFiles(dir, inputs)
	if err != nil {
		return TaskState{}, err
	}
	out, err := HashFiles(dir, outputs)
	if err != nil {
		return TaskState{}, err
	}
	return TaskState{Commands: ExecutionHash(t, env), Inputs: in, Outputs: out}, nil
}

func texts(vs []buildfile.Value) []string {
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Text
	}
	sort.Strings(out)
	return out
}
