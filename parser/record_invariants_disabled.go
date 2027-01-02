//go:build !nutria_experimental_record_invariants

package parser

import "github.com/nutria-lang/nutriac/ast"

const recordInvariantSyntax = false

func (*parser) invariantRecordDecl(out ast.Record) ast.Record { return out }
