package buildfile

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type lexer struct {
	file string
	src  string
	off  int
	line int
	col  int
}

func newLexer(file, src string) *lexer {
	src = strings.TrimPrefix(src, "\ufeff")
	return &lexer{file: file, src: src, line: 1, col: 1}
}

func (l *lexer) pos() Pos {
	return Pos{File: l.file, Line: l.line, Col: l.col}
}

func (l *lexer) peek() (rune, bool) {
	if l.off >= len(l.src) {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(l.src[l.off:])
	return r, true
}

func (l *lexer) advance() rune {
	r, size := utf8.DecodeRuneInString(l.src[l.off:])
	l.off += size
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

func isIdentStart(r rune) bool {
	return r == '_' || unicode.IsLetter(r)
}

func isIdentPart(r rune) bool {
	return isIdentStart(r) || unicode.IsDigit(r) || r == '-' || r == '.'
}

// next returns the next token. Newlines are tokens because a statement
// ends at the end of its line.
func (l *lexer) next() (token, error) {
	for {
		r, ok := l.peek()
		if !ok {
			break
		}
		if r == ' ' || r == '\t' || r == '\r' {
			l.advance()
			continue
		}
		if r == '#' {
			for {
				r, ok := l.peek()
				if !ok || r == '\n' {
					break
				}
				l.advance()
			}
			continue
		}
		break
	}

	pos := l.pos()
	r, ok := l.peek()
	if !ok {
		return token{kind: tokEOF, pos: pos}, nil
	}

	single := func(k tokenKind) (token, error) {
		l.advance()
		return token{kind: k, text: string(r), pos: pos}, nil
	}
	switch r {
	case '\n':
		return single(tokNewline)
	case '{':
		return single(tokLBrace)
	case '}':
		return single(tokRBrace)
	case '[':
		return single(tokLBracket)
	case ']':
		return single(tokRBracket)
	case '=':
		return single(tokEquals)
	case ',':
		return single(tokComma)
	case '"':
		return l.scanString(pos)
	}
	if isIdentStart(r) {
		start := l.off
		for {
			r, ok := l.peek()
			if !ok || !isIdentPart(r) {
				break
			}
			l.advance()
		}
		return token{kind: tokIdent, text: l.src[start:l.off], pos: pos}, nil
	}
	return token{}, errorf(pos, "unexpected character %q", r)
}

func (l *lexer) scanString(pos Pos) (token, error) {
	l.advance() // opening quote
	var b strings.Builder
	for {
		r, ok := l.peek()
		if !ok || r == '\n' {
			return token{}, errorf(pos, "unterminated string")
		}
		l.advance()
		switch r {
		case '"':
			return token{kind: tokString, text: b.String(), pos: pos}, nil
		case '\\':
			epos := Pos{File: l.file, Line: l.line, Col: l.col - 1}
			e, ok := l.peek()
			if !ok || e == '\n' {
				return token{}, errorf(pos, "unterminated string")
			}
			l.advance()
			switch e {
			case '"', '\\':
				b.WriteRune(e)
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				return token{}, errorf(epos, "unknown escape \\%c", e)
			}
		default:
			b.WriteRune(r)
		}
	}
}
