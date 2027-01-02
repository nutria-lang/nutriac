//go:build !nutria_experimental_resources

package main

import (
	"github.com/nutria-lang/nutriac/compiler"
	"io"
)

const resourceInspectHelp = ""

func runResourceInspect(path string, entryOnly, resources bool, inspect func(string) (compiler.EffectReport, compiler.CheckResult)) (compiler.EffectReport, compiler.CheckResult) {
	return inspect(path)
}
func printResourceSummary(io.Writer, compiler.EffectSummary) {}
