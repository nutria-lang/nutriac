//go:build !nutria_experimental_record_invariants

package compiler

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const recordInvariantsEnabled = false

type recordInvariantState struct{}

func (*recordType) captureInvariants(ast.Record, map[string]*module)                           {}
func (*machine) finalizeRecordInvariants(*module, []*ast.Program)                              {}
func (*machine) enforceRecordInvariants(*recordValue, *ast.Expr)                               {}
func (*machine) checkRecordInvariants(*function, *ast.Expr, *recordType, map[string]token.Pos) {}
func (*recordType) invariantFailurePossible(*function, *ast.Expr) bool                         { return false }
func (*recordType) hasInvariants() bool                                                        { return false }
