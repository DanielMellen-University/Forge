package buildfile

func (p *parser) parseSetting(f *File) error {
	if err := p.advance(); err != nil {
		return err
	}
	name, err := p.parseName("setting")
	if err != nil {
		return err
	}
	if err := p.expect(tokEquals); err != nil {
		return err
	}
	value, err := p.parseValue()
	if err != nil {
		return err
	}
	if err := p.endStatement(); err != nil {
		return err
	}
	f.Settings = append(f.Settings, Setting{Name: name, Value: value})
	return nil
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
	if err := p.expect(tokEquals); err != nil {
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
		if err := p.endStatement(); err != nil {
			return err
		}
	}
	t.Env = append(t.Env, binding)
	return nil
}
