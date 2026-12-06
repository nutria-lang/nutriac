package ast

import "github.com/nutria-lang/nutriac/token"

type Program struct {
	Package   token.Token
	Imports   []Import
	Functions []Function
}
type Import struct {
	Path  string
	Alias token.Token
}
type Function struct {
	Name   token.Token
	Params []token.Token
	Body   []Stmt
}
type Stmt struct {
	Kind       string
	At         token.Pos
	Names      []token.Token
	Target     *Expr
	Value      *Expr
	Body, Else []Stmt
}
type Expr struct {
	Kind string
	At   token.Pos
	Text string
	Args []*Expr
}
