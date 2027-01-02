//go:build !nutria_experimental_record_invariants

package ast

import "github.com/nutria-lang/nutriac/token"

// Preserve the ordinary AST API and exact field layout.
type Record struct {
	Name   token.Token
	Fields []Field
}
