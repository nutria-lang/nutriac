package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/nutria-lang/nutriac/compiler"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	parser := flag.NewFlagSet("nutria", flag.ContinueOnError)
	parser.SetOutput(io.Discard)
	format := parser.String("diagnostic-format", "text", "text or json")
	color := parser.String("color", "auto", "auto, always, or never")
	usage := func(out io.Writer) {
		fmt.Fprintln(out, "usage: nutria [--diagnostic-format=text|json] [--color=auto|always|never] <file.nutria>")
	}
	if err := parser.Parse(args); err != nil {
		if err == flag.ErrHelp {
			usage(stdout)
			return 0
		}
		fmt.Fprintln(stderr, safeText(err.Error(), 240))
		usage(stderr)
		return 2
	}
	if parser.NArg() != 1 ||
		(*format != "text" && *format != "json") ||
		(*color != "auto" && *color != "always" && *color != "never") {
		usage(stderr)
		return 2
	}
	var err error
	if *format == "json" {
		err = compiler.Run(parser.Arg(0), stdout)
	} else {
		err = compiler.RunWithSource(parser.Arg(0), stdout)
	}
	if err == nil {
		return 0
	}
	writeDiagnostic(stderr, err, *format, useColor(stderr, *color))
	return 1
}
