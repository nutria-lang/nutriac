//go:build !nutria_experimental_resources

package main

import (
	"io"

	"github.com/nutria-lang/nutriac/compiler"
)

const resourceInspectHelp = ""

func runResourceInspect(path string, entryOnly, resources bool, inspect func(string) (compiler.EffectReport, compiler.CheckResult)) (compiler.EffectReport, compiler.CheckResult) {
	return inspect(path)
}
func printResourceSummary(io.Writer, compiler.EffectSummary) {}

func trackResourceTextOutput(out io.Writer) (io.Writer, *bool) { return out, nil }
