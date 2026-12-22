package buildfile

// Validate checks a parsed build file and returns every problem found,
// in file order. An empty result means the file is valid.
func Validate(f *File) []*Error {
	var errs []*Error
	seen := map[string]Pos{}
	for _, t := range f.Tasks {
		if first, dup := seen[t.Name]; dup {
			errs = append(errs, errorf(t.Pos, "task %q is defined more than once (first at line %d)", t.Name, first.Line))
			continue
		}
		seen[t.Name] = t.Pos
	}
	return errs
}

// Errors joins located errors into one error value.
type Errors []*Error

func (e Errors) Error() string {
	s := ""
	for i, err := range e {
		if i > 0 {
			s += "\n"
		}
		s += err.Error()
	}
	return s
}
