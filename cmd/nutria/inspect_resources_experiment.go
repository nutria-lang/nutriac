//go:build nutria_experimental_resources

package main

import (
	"encoding/json"
	"fmt"
	"github.com/nutria-lang/nutriac/compiler"
	"io"
)

const resourceInspectHelp = "  --resources              Include experimental static resource bounds\n"

func runResourceInspect(path string, entryOnly, resources bool, inspect func(string) (compiler.EffectReport, compiler.CheckResult)) (compiler.EffectReport, compiler.CheckResult) {
	if resources {
		return compiler.InspectResourceEffects(path, entryOnly)
	}
	return inspect(path)
}
func printResourceSummary(out io.Writer, s compiler.EffectSummary) {
	if s.Resources != nil {
		for _, p := range []struct {
			name string
			b    compiler.ResourceBound
		}{
			{"List elements", s.Resources.ListElements}, {"Dict entries", s.Resources.DictEntries}, {"Set members", s.Resources.SetMembers}, {"External calls", s.Resources.ExternalCalls},
		} {
			raw, _ := json.Marshal(p.b)
			fmt.Fprintf(out, "  %s: %s\n", p.name, raw)
		}
		for _, op := range s.Resources.Operations {
			raw, _ := json.Marshal(op.Bound)
			fmt.Fprintf(out, "    %s: %s\n", safeText(op.Operation, 128), raw)
		}
		if !s.Resources.OperationsComplete {
			fmt.Fprintln(out, "    additional operation identities unknown")
		}
	}
}
