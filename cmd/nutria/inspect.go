package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/nutria-lang/nutriac/compiler"
)

// parseReport handles the options shared by commands that print one report.
// It returns done if there is nothing left to run.
func parseReport(name, operand, help string, minArgs int, args []string, stdout, stderr io.Writer, entryOnly, resources *bool) (arg, format string, code int, done bool) {
	p := flag.NewFlagSet(name, flag.ContinueOnError)
	p.SetOutput(io.Discard) // Help text is maintained in help.go.
	p.StringVar(&format, "format", "text", "")
	if entryOnly != nil {
		p.BoolVar(entryOnly, "entry-only", false, "")
	}
	if resources != nil && compiler.ExperimentalResourcesAvailable {
		p.BoolVar(resources, "resources", false, "")
	}
	err := p.Parse(args)
	if err == flag.ErrHelp {
		return "", "", showHelp(stdout, stderr, "auto", help), true
	}
	// An optional operand that is present but empty is likely an unset variable.
	emptyOperand := p.NArg() > minArgs && p.Arg(0) == ""
	if err != nil || emptyOperand || p.NArg() < minArgs || p.NArg() > 1 || (format != "text" && format != "json") {
		usageHint(stderr, "nutria "+name+" [OPTIONS] "+operand, "nutria "+name)
		return "", "", 2, true
	}
	return p.Arg(0), format, 0, false
}

func runInspect(args []string, stdout, stderr io.Writer) int {
	var entryOnly, resources bool
	path, format, code, done := parseReport("inspect", "<file.nutria>", inspectHelp, 1, args, stdout, stderr, &entryOnly, &resources)
	if done {
		return code
	}
	inspect := compiler.InspectEffects
	if entryOnly {
		inspect = compiler.InspectEntryEffects
	}
	report, checked := runResourceInspect(path, entryOnly, resources, inspect)
	if len(checked.Diagnostics) > 0 {
		for _, d := range checked.Diagnostics {
			writeDiagnostic(stderr, d, format, false)
		}
		return 1
	}
	if format == "json" {
		enc := json.NewEncoder(stdout)
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(stderr, "unable to write effect report")
			return 1
		}
		return 0
	}
	// Track text-output errors for the opt-in resource report without
	// changing ordinary inspect behavior or its release footprint.
	var resourceWriteFailed *bool
	if compiler.ExperimentalResourcesAvailable && resources {
		stdout, resourceWriteFailed = trackResourceTextOutput(stdout)
	}
	printSummary := func(s compiler.EffectSummary) {
		labels := append([]string{}, s.Effects...)
		if s.Unknown {
			labels = append(labels, "unknown")
		}
		if s.Pure {
			labels = append(labels, "pure")
		}
		if s.MayFail {
			labels = append(labels, "may_fail")
		}
		fmt.Fprintf(stdout, "%s.%s (%s:%d)  %s\n", s.Package, s.Name, safeText(s.File, 240), s.Line, strings.Join(labels, ", "))
		printResourceSummary(stdout, s)
		if s.Failures != nil {
			printFailures := func(label string, channel compiler.FailureChannel) {
				var values []string
				for i, f := range channel.Findings {
					if i == 8 {
						values = append(values, fmt.Sprintf("+%d more", len(channel.Findings)-i))
						break
					}
					value := f.Category
					if f.Code != "" {
						value += ":" + f.Code
					}
					values = append(values, value)
				}
				if !channel.Complete {
					values = append(values, "incomplete")
				}
				if channel.Truncated {
					values = append(values, "truncated")
				}
				if len(values) > 0 {
					fmt.Fprintf(stdout, "  %s encounters: %s\n", label, strings.Join(values, ", "))
				}
			}
			printFailures("recoverable", s.Failures.Recoverable)
			printFailures("fatal", s.Failures.Fatal)
		}
	}
	fmt.Fprintln(stdout, "Entry point (transitive effects):")
	if report.ExecutionConstraints != nil {
		fmt.Fprintf(stdout, "Universal execution constraints: %s\n", strings.Join(report.ExecutionConstraints.Categories, ", "))
	}
	printSummary(report.Entry)
	if !entryOnly {
		fmt.Fprintln(stdout, "\nFunctions and methods:")
		for _, s := range report.Functions {
			printSummary(s)
		}
	}
	if compiler.ExperimentalResourcesAvailable && resourceWriteFailed != nil && *resourceWriteFailed {
		fmt.Fprintln(stderr, "unable to write effect report")
		return 1
	}
	return 0
}
