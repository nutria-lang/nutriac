package token

import "fmt"

type Kind string

type Pos struct {
	File         string
	Line, Column int
}

func (p Pos) String() string { return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column) }

type Diagnostic struct {
	At      Pos
	Message string
}

func (d *Diagnostic) Error() string { return d.At.String() + ": " + d.Message }

type Token struct {
	Kind Kind
	Text string
	At   Pos
}

const (
	EOF        Kind = "end of file"
	NL         Kind = "newline"
	Identifier Kind = "identifier"
	Integer    Kind = "integer"
	Float      Kind = "float"
	String     Kind = "string"
)
