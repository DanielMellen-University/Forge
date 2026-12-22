// Package buildfile parses and checks forge build files.
package buildfile

import "fmt"

// Pos is a location in a build file. Line and Col start at 1, and Col
// counts runes.
type Pos struct {
	File string
	Line int
	Col  int
}

// String returns the location as file:line:col.
func (p Pos) String() string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Error is a build file error with the location that caused it.
type Error struct {
	Pos Pos
	Msg string
}

func (e *Error) Error() string {
	return e.Pos.String() + ": " + e.Msg
}

func errorf(pos Pos, format string, args ...any) *Error {
	return &Error{Pos: pos, Msg: fmt.Sprintf(format, args...)}
}
