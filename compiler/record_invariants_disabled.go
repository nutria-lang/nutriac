//go:build !nutria_experimental_record_invariants

package compiler

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const recordInvariantsEnabled = false

type recordInvariantState struct{}

func (*recordType) captureInvariants(ast.Record, map[string]*module, map[string]bool) {}
func (*machine) finalizeRecordInvariants(*module, []*ast.Program)                     {}
func (*machine) enforceRecordInvariants(*recordValue, *ast.Expr)                      {}
func (*machine) checkRecordInvariants(*function, *ast.Expr, *recordType)              {}
func (*recordType) invariantFailurePossible(*function, *ast.Expr, map[*ast.Expr]*enumValue) bool {
	return false
}
func (*recordType) hasInvariants() bool { return false }

func (*machine) visitInvariantFailures(*recordValue, token.Pos, func(recordInvariantFailure) bool) {}
