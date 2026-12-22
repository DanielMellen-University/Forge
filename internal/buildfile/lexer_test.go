package buildfile

import "testing"

func lexAll(t *testing.T, src string) []token {
	t.Helper()
	l := newLexer("t.build", src)
	var toks []token
	for {
		tok, err := l.next()
		if err != nil {
			t.Fatalf("lex error: %v", err)
		}
		toks = append(toks, tok)
		if tok.kind == tokEOF {
			return toks
		}
	}
}

func TestLexTokens(t *testing.T) {
	toks := lexAll(t, "# a comment\ntask gen-all.x { inputs = [\"a b\", \"c\"] }\n")
	want := []tokenKind{tokNewline, tokIdent, tokIdent, tokLBrace, tokIdent, tokEquals, tokLBracket,
		tokString, tokComma, tokString, tokRBracket, tokRBrace, tokNewline, tokEOF}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens, want %d: %v", len(toks), len(want), toks)
	}
	for i, k := range want {
		if toks[i].kind != k {
			t.Errorf("token %d: got %s, want %s", i, toks[i].kind, k)
		}
	}
	if toks[2].text != "gen-all.x" {
		t.Errorf("identifier: got %q", toks[1].text)
	}
	if toks[7].text != "a b" {
		t.Errorf("string: got %q", toks[6].text)
	}
}

func TestLexPositions(t *testing.T) {
	toks := lexAll(t, "\n  default\n\tbuild\n")
	if toks[1].pos.Line != 2 || toks[1].pos.Col != 3 {
		t.Errorf("default at %s, want line 2 col 3", toks[0].pos)
	}
	if toks[3].pos.Line != 3 || toks[3].pos.Col != 2 {
		t.Errorf("build at %s, want line 3 col 2", toks[2].pos)
	}
}

func TestLexStringEscapes(t *testing.T) {
	toks := lexAll(t, "\"a\\\"b\\\\c\\nd\\te\"")
	want := "a\"b\\c\nd\te"
	if toks[0].text != want {
		t.Fatalf("got %q, want %q", toks[0].text, want)
	}
}

func TestLexByteOrderMark(t *testing.T) {
	toks := lexAll(t, "\ufeffdefault build")
	if toks[0].kind != tokIdent || toks[0].text != "default" {
		t.Fatalf("got %s %q", toks[0].kind, toks[0].text)
	}
}

func TestLexErrors(t *testing.T) {
	cases := []struct {
		src  string
		want string
	}{
		{"task x {\n  cmd = @\n}\n", "t.build:2:9: unexpected character '@'"},
		{"x = \"open\n", "t.build:1:5: unterminated string"},
		{"x = \"a\\qb\"\n", "t.build:1:7: unknown escape \\q"},
	}
	for _, c := range cases {
		l := newLexer("t.build", c.src)
		var err error
		for err == nil {
			var tok token
			tok, err = l.next()
			if tok.kind == tokEOF {
				break
			}
		}
		if err == nil {
			t.Errorf("%q: no error, want %q", c.src, c.want)
			continue
		}
		if err.Error() != c.want {
			t.Errorf("%q: got %q, want %q", c.src, err.Error(), c.want)
		}
	}
}
