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
	value, err := p.parseValue()
	if err != nil {
		return err
	}
	if p.cur.kind != tokRBrace {
		if err := p.endStatement(); err != nil {
			return err
		}
	}
	t.Env = append(t.Env, EnvBinding{Name: name, Value: value})
	return nil
}
