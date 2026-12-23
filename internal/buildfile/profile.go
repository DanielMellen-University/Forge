package buildfile

func (p *parser) parseProfile(f *File) error {
	if err := p.advance(); err != nil {
		return err
	}
	name, err := p.parseName("profile")
	if err != nil {
		return err
	}
	if p.cur.kind != tokLBrace {
		return errorf(p.cur.pos, "expected '{' after profile name")
	}
	if err := p.advance(); err != nil {
		return err
	}
	profile := Profile{Name: name}
	for {
		if err := p.skipNewlines(); err != nil {
			return err
		}
		if p.cur.kind == tokRBrace {
			if err := p.advance(); err != nil {
				return err
			}
			if err := p.endStatement(); err != nil {
				return err
			}
			f.Profiles = append(f.Profiles, profile)
			return nil
		}
		if p.cur.kind == tokEOF {
			return errorf(name.Pos, "profile is missing its closing '}'")
		}
		if p.cur.kind != tokIdent || p.cur.text != "default" {
			return errorf(p.cur.pos, "expected a profile default statement")
		}
		if err := p.parseProfileDefault(&profile); err != nil {
			return err
		}
		if p.cur.kind != tokRBrace {
			if err := p.endSettingStatement(); err != nil {
				return err
			}
		}
	}
}

func (p *parser) parseProfileDefault(profile *Profile) error {
	pos := p.cur.pos
	if profile.Default != nil {
		return errorf(pos, "profile default is set more than once")
	}
	if err := p.advance(); err != nil {
		return err
	}
	if p.cur.kind != tokIdent && p.cur.kind != tokString {
		return errorf(p.cur.pos, "expected a task name after profile 'default'")
	}
	profile.Default = &Value{Text: p.cur.text, Pos: p.cur.pos}
	return p.advance()
}
