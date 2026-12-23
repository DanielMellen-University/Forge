package buildfile

// parser builds a File from the token stream. It reports the first
// syntax error it finds.
type parser struct {
	lex *lexer
	cur token
}

func (p *parser) advance() error {
	tok, err := p.lex.next()
	if err != nil {
		return err
	}
	p.cur = tok
	return nil
}

// skipNewlines moves past blank lines and comment-only lines.
func (p *parser) skipNewlines() error {
	for p.cur.kind == tokNewline {
		if err := p.advance(); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) expect(k tokenKind) error {
	if p.cur.kind != k {
		return errorf(p.cur.pos, "expected %s, found %s", k, describe(p.cur))
	}
	return p.advance()
}

func describe(t token) string {
	switch t.kind {
	case tokIdent, tokString:
		return t.kind.String() + " " + quote(t.text)
	}
	return t.kind.String()
}

func quote(s string) string {
	return "\"" + s + "\""
}

// endStatement requires a newline or end of file after a statement.
func (p *parser) endStatement() error {
	if p.cur.kind == tokNewline || p.cur.kind == tokEOF {
		return nil
	}
	return errorf(p.cur.pos, "expected end of line, found %s", describe(p.cur))
}

// parseValue reads a string or an identifier used as a value.
func (p *parser) parseValue() (Value, error) {
	if p.cur.kind != tokString && p.cur.kind != tokIdent {
		return Value{}, errorf(p.cur.pos, "expected a string, found %s", describe(p.cur))
	}
	v := Value{Text: p.cur.text, Pos: p.cur.pos}
	return v, p.advance()
}

// parseList reads [a, "b", c]. Items may be separated by commas or
// newlines, and a trailing comma is allowed.
func (p *parser) parseList() ([]Value, error) {
	if err := p.expect(tokLBracket); err != nil {
		return nil, err
	}
	items := []Value{}
	for {
		if err := p.skipNewlines(); err != nil {
			return nil, err
		}
		if p.cur.kind == tokRBracket {
			return items, p.advance()
		}
		v, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		items = append(items, v)
		if err := p.skipNewlines(); err != nil {
			return nil, err
		}
		if p.cur.kind == tokComma {
			if err := p.advance(); err != nil {
				return nil, err
			}
			continue
		}
		if p.cur.kind != tokRBracket {
			return nil, errorf(p.cur.pos, "expected ',' or ']', found %s", describe(p.cur))
		}
	}
}

func parse(file, src string) (*File, error) {
	p := &parser{lex: newLexer(file, src)}
	if err := p.advance(); err != nil {
		return nil, err
	}
	f := &File{Path: file}
	for {
		if err := p.skipNewlines(); err != nil {
			return nil, err
		}
		if p.cur.kind == tokEOF {
			return f, nil
		}
		if p.cur.kind != tokIdent {
			return nil, errorf(p.cur.pos, "expected 'task', 'default', 'setting', or 'profile', found %s", describe(p.cur))
		}
		var err error
		switch p.cur.text {
		case "task":
			err = p.parseTask(f)
		case "default":
			err = p.parseDefault(f)
		case "setting":
			err = p.parseSetting(f)
		case "profile":
			err = p.parseProfile(f)
		default:
			err = errorf(p.cur.pos, "unknown statement %q, expected 'task', 'default', 'setting', or 'profile'", p.cur.text)
		}
		if err != nil {
			return nil, err
		}
	}
}

func (p *parser) parseDefault(f *File) error {
	pos := p.cur.pos
	if err := p.advance(); err != nil {
		return err
	}
	if p.cur.kind != tokIdent && p.cur.kind != tokString {
		return errorf(p.cur.pos, "expected a task name after 'default', found %s", describe(p.cur))
	}
	if f.Default != nil {
		return errorf(pos, "default is set more than once")
	}
	v := Value{Text: p.cur.text, Pos: p.cur.pos}
	f.Default = &v
	if err := p.advance(); err != nil {
		return err
	}
	return p.endStatement()
}

var taskKeys = map[string]bool{
	"deps":    true,
	"inputs":  true,
	"outputs": true,
	"command": true,
}

func (p *parser) parseTask(f *File) error {
	if err := p.advance(); err != nil {
		return err
	}
	if p.cur.kind != tokIdent {
		return errorf(p.cur.pos, "expected a task name, found %s", describe(p.cur))
	}
	t := &Task{Name: p.cur.text, Pos: p.cur.pos, keys: map[string]Pos{}}
	if err := p.advance(); err != nil {
		return err
	}
	if err := p.expect(tokLBrace); err != nil {
		return err
	}
	for {
		if err := p.skipNewlines(); err != nil {
			return err
		}
		if p.cur.kind == tokRBrace {
			if err := p.advance(); err != nil {
				return err
			}
			break
		}
		if p.cur.kind == tokEOF {
			return errorf(t.Pos, "task %q is missing its closing '}'", t.Name)
		}
		if err := p.parseTaskField(t); err != nil {
			return err
		}
	}
	if err := p.endStatement(); err != nil {
		return err
	}
	f.Tasks = append(f.Tasks, t)
	return nil
}

func (p *parser) parseTaskField(t *Task) error {
	if p.cur.kind != tokIdent {
		return errorf(p.cur.pos, "expected a task key, found %s", describe(p.cur))
	}
	key, pos := p.cur.text, p.cur.pos
	if key == "env" {
		return p.parseEnv(t)
	}
	if !taskKeys[key] {
		return errorf(pos, "unknown task key %q", key)
	}
	if _, dup := t.keys[key]; dup && key != "command" {
		return errorf(pos, "key %q is set more than once in task %q", key, t.Name)
	}
	t.keys[key] = pos
	if err := p.advance(); err != nil {
		return err
	}
	if err := p.expect(tokEquals); err != nil {
		return err
	}
	list, err := p.parseList()
	if err != nil {
		return err
	}
	switch key {
	case "deps":
		t.Deps = list
	case "inputs":
		t.Inputs = list
	case "outputs":
		t.Outputs = list
	case "command":
		if len(list) == 0 {
			return errorf(pos, "command in task %q has no arguments", t.Name)
		}
		t.Commands = append(t.Commands, Command{Args: list, Pos: pos})
	}
	// The closing brace may follow the last field on the same line.
	if p.cur.kind == tokRBrace {
		return nil
	}
	return p.endStatement()
}
