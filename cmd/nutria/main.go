package main

import (
	"fmt"
	"github.com/nutria-lang/nutriac/compiler"
	"os"
)

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		fmt.Fprintln(os.Stdout, "usage: nutria <file.nutria>")
		return
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: nutria <file.nutria>")
		os.Exit(2)
	}
	if err := compiler.Run(os.Args[1], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
