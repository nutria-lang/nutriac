//go:build !nutria_experimental_prepared_program || !nutria_experimental_resource_runtime

package compiler

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const ExperimentalResourceRuntimeAvailable = false

type runtimeResourceMeter struct{}
type resourceRuntimeState struct{}

func (*machine) resourceActive() bool                               { return false }
func (*machine) setResourceMeter(*runtimeResourceMeter)             {}
func (*machine) resourceGrowth(token.Pos, int, int)                 {}
func (*machine) resourceCoreValue(_ string, v any) any              { return v }
func (*machine) resourceNativeValue(_ string, v builtin) builtin    { return v }
func (*machine) resourceKnownCall(_ *frame, _ *ast.Expr, v any) any { return v }
func (*machine) resourceHostResponse(_ *hostType, _ any, _ hostBudget, _ token.Pos, _ string) bool {
	return false
}

func (*machine) resourceHostAttempt(token.Pos, string, string) {}

func (*machine) resourceModuleValue(_ *module, _ string, v builtin) builtin { return v }
