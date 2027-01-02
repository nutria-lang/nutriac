//go:build !nutria_experimental_resources

package compiler

import "github.com/nutria-lang/nutriac/ast"

const ExperimentalResourcesAvailable = false

type resourceEffectState struct{}

// EffectSummary retains the established public Go layout in regular builds.
type EffectSummary struct {
	Package  string          `json:"package"`
	Name     string          `json:"name"`
	File     string          `json:"file"`
	Line     int             `json:"line"`
	Effects  []string        `json:"effects"`
	Unknown  bool            `json:"unknown"`
	MayFail  bool            `json:"may_fail"`
	Pure     bool            `json:"pure"`
	Failures *FailureSummary `json:"failures,omitempty"`
}

func (*effectAnalysis) scanResourceRoots(int, bool, ...*function) bool { return false }
func (*effectAnalysis) resourceScanStart(*effectNode)                  {}

func (*effectAnalysis) enableResources(bool)                                   {}
func (*effectAnalysis) recordResourceCall(*ast.Expr, effectValue, effectValue) {}
func (*effectAnalysis) finishResources(bool, ...*function)                     {}
func (*effectAnalysis) resourceSummary(*effectNode, *EffectSummary)            {}
func (*EffectSummary) cloneResources()                                         {}
func (*effectAnalysis) resourceCaptureEnabled(*effectNode) bool                { return false }
