//go:build !nutria_experimental_resources

package compiler

import "github.com/nutria-lang/nutriac/ast"

const ExperimentalResourcesAvailable = false

type resourceEffectState struct{}
type resourceSummaryField struct{}

func (*effectAnalysis) enableResources(bool)                                   {}
func (*effectAnalysis) recordResourceCall(*ast.Expr, effectValue, effectValue) {}
func (*effectAnalysis) finishResources(bool, ...*function)                     {}
func (*effectAnalysis) resourceSummary(*effectNode, *EffectSummary)            {}
func (*EffectSummary) cloneResources()                                         {}
func (*effectAnalysis) resourceCaptureEnabled() bool                           { return false }
