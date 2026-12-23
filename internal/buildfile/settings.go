package buildfile

func (p *parser) parseSetting(f *File) error {
	setting, err := p.parseSettingAssignment()
	if err != nil {
		return err
	}
	if err := p.endSettingStatement(); err != nil {
		return err
	}
	f.Settings = append(f.Settings, setting)
	return nil
}

func (p *parser) parseSettingAssignment() (Setting, error) {
	if err := p.advance(); err != nil {
		return Setting{}, err
	}
	name, err := p.parseName("setting")
	if err != nil {
		return Setting{}, err
	}
	if err := p.expectSettingEquals(); err != nil {
		return Setting{}, err
	}
	value, err := p.parseValue()
	if err != nil {
		return Setting{}, err
	}
	return Setting{Name: name, Value: value}, nil
}

func (p *parser) parseName(kind string) (Value, error) {
	if p.cur.kind != tokIdent {
		return Value{}, errorf(p.cur.pos, "expected a %s name", kind)
	}
	name := Value{Text: p.cur.text, Pos: p.cur.pos}
	return name, p.advance()
}

func (p *parser) parseEnv(t *Task) error {
	if err := p.advance(); err != nil {
		return err
	}
	name, err := p.parseName("environment variable")
	if err != nil {
		return err
	}
	if err := p.expectSettingEquals(); err != nil {
		return err
	}
	binding := EnvBinding{Name: name}
	if p.cur.kind == tokIdent && p.cur.text == "setting" {
		if err := p.advance(); err != nil {
			return err
		}
		ref, err := p.parseName("setting")
		if err != nil {
			return err
		}
		binding.Setting = &ref
		if p.cur.kind == tokIdent && p.cur.text == "default" {
			if err := p.advance(); err != nil {
				return err
			}
			value, err := p.parseValue()
			if err != nil {
				return err
			}
			binding.Value = value
		}
	} else {
		value, err := p.parseValue()
		if err != nil {
			return err
		}
		binding.Value = value
	}
	if p.cur.kind != tokRBrace {
		if err := p.endSettingStatement(); err != nil {
			return err
		}
	}
	t.Env = append(t.Env, binding)
	return nil
}

// Configuration syntax errors don't repeat the adjacent token: it can
// be the intended setting value separated by a missing delimiter.
func (p *parser) expectSettingEquals() error {
	if p.cur.kind != tokEquals {
		return errorf(p.cur.pos, "expected '=' before the value")
	}
	return p.advance()
}

func (p *parser) endSettingStatement() error {
	if p.cur.kind == tokNewline || p.cur.kind == tokEOF {
		return nil
	}
	return errorf(p.cur.pos, "expected end of line after the value")
}
