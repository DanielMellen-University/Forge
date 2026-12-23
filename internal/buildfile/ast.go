package buildfile

// File is a parsed build file.
type File struct {
	Path              string
	Default           *Value // nil when the file sets no default task
	Tasks             []*Task
	Settings          []Setting
	Profiles          []Profile
	profileName       string
	profileOutputRoot string
}

// Profile is a named build-file configuration with an optional root task.
type Profile struct {
	Name     Value
	Default  *Value
	Settings []Setting
	Env      []EnvBinding
}

// Setting is a project-level value declared with setting NAME = VALUE.
type Setting struct {
	Name  Value
	Value Value
}

// Task is one task block.
type Task struct {
	Name     string
	Pos      Pos
	Deps     []Value
	Inputs   []Value
	Outputs  []Value
	Commands []Command
	Env      []EnvBinding
	keys     map[string]Pos
}

// EnvBinding sets a variable for the child processes of a task.
type EnvBinding struct {
	Name    Value
	Setting *Value // nil for a literal assignment
	Value   Value  // literal or fallback; a zero position means no fallback
}

// Command is one command line, stored as its argument list.
type Command struct {
	Args []Value
	Pos  Pos
}

// Value is a string from the build file with its location.
type Value struct {
	Text string
	Pos  Pos
}

// Task returns the task with the given name, or nil.
func (f *File) Task(name string) *Task {
	for _, t := range f.Tasks {
		if t.Name == name {
			return t
		}
	}
	return nil
}
