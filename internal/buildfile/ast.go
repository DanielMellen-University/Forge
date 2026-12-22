package buildfile

// File is a parsed build file.
type File struct {
	Path    string
	Default *Value // nil when the file sets no default task
	Tasks   []*Task
}

// Task is one task block.
type Task struct {
	Name     string
	Pos      Pos
	Deps     []Value
	Inputs   []Value
	Outputs  []Value
	Commands []Command
	keys     map[string]Pos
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
