//go:build nutria_experimental_record_invariants

package ast

import "github.com/nutria-lang/nutriac/token"

type Record struct {
	Name       token.Token
	Fields     []Field
	Invariants []RecordInvariant
}

type RecordInvariant struct {
	Name      token.Token
	Predicate *Expr
}
