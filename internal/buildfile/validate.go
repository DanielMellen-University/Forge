package buildfile

// Validate checks a parsed build file and returns every problem found,
// in file order. An empty result means the file is valid.
func Validate(f *File) []*Error {
	errs := validateSettings(f)
	errs = append(errs, validateProfiles(f)...)
	errs = append(errs, validateProfilePaths(f)...)
	seen := map[string]Pos{}
	for _, t := range f.Tasks {
		if first, dup := seen[t.Name]; dup {
			errs = append(errs, errorf(t.Pos, "task %q is defined more than once (first at line %d)", t.Name, first.Line))
			continue
		}
		seen[t.Name] = t.Pos
	}
	if f.Default != nil && f.Task(f.Default.Text) == nil {
		errs = append(errs, errorf(f.Default.Pos, "default task %q is not defined", f.Default.Text))
	}
	for _, t := range f.Tasks {
		deps := map[string]bool{}
		for _, d := range t.Deps {
			switch {
			case deps[d.Text]:
				errs = append(errs, errorf(d.Pos, "task %q lists dependency %q more than once", t.Name, d.Text))
			case f.Task(d.Text) == nil:
				errs = append(errs, errorf(d.Pos, "task %q depends on unknown task %q", t.Name, d.Text))
			}
			deps[d.Text] = true
		}
	}
	for _, t := range f.Tasks {
		for _, group := range []struct {
			key  string
			list []Value
		}{{"inputs", t.Inputs}, {"outputs", t.Outputs}} {
			for _, v := range group.list {
				why := checkPath(v.Text)
				if why == "" && group.key == "inputs" {
					why = checkInputPattern(v.Text)
				}
				if why != "" {
					errs = append(errs, errorf(v.Pos, "%s of task %q: %s: %q", group.key, t.Name, why, v.Text))
				}
			}
		}
	}
	owner := map[string]string{}
	for _, t := range f.Tasks {
		for _, v := range t.Outputs {
			if checkPath(v.Text) != "" {
				continue
			}
			key := CleanPath(v.Text)
			if prev, ok := owner[key]; ok {
				if prev == t.Name {
					errs = append(errs, errorf(v.Pos, "task %q lists output %q more than once", t.Name, v.Text))
				} else {
					errs = append(errs, errorf(v.Pos, "output %q of task %q is already an output of task %q", v.Text, t.Name, prev))
				}
				continue
			}
			owner[key] = t.Name
		}
	}
	for _, t := range f.Tasks {
		for _, c := range t.Commands {
			if c.Args[0].Text == "" {
				errs = append(errs, errorf(c.Args[0].Pos, "command in task %q has an empty program name", t.Name))
			}
		}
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
