package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nutria-lang/nutriac/compiler"
	"github.com/nutria-lang/nutriac/token"
)

func runREPL(stdin io.Reader, stdout, stderr io.Writer, format, color string) int {
	term := func(v any) bool {
		f, ok := v.(*os.File)
		if !ok {
			return false
		}
		st, err := f.Stat()
		return err == nil && st.Mode()&os.ModeCharDevice != 0
	}
	return runREPLFrom(".", stdin, stdout, stderr, format, useColor(stderr, color), term(stdin) && term(stdout))
}

func runREPLFrom(root string, stdin io.Reader, stdout, stderr io.Writer, format string, color, prompt bool) int {
	report := func(err error) { writeDiagnostic(stderr, err, format, color) }
	session, err := compiler.NewREPL(root, stdout)
	if err != nil {
		report(err)
		return 1
	}
	r := bufio.NewReaderSize(stdin, compiler.REPLInputLimit+2) // room for CRLF
	for {
		if prompt {
			if _, err = io.WriteString(stdout, "nutria> "); err != nil {
				report(err)
				return 1
			}
		}
		line, readErr := r.ReadSlice('\n')
		if readErr == bufio.ErrBufferFull {
			for readErr == bufio.ErrBufferFull {
				_, readErr = r.ReadSlice('\n')
			}
			report(&token.Diagnostic{At: token.Pos{File: "<repl>", Line: 1, Column: 1}, Message: "REPL input exceeds 64 KiB"})
		} else if readErr == nil || readErr == io.EOF {
			if len(line) > 0 {
				text := strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
				if strings.TrimSpace(text) == ":quit" {
					return 0
				}
				if err = session.Eval(text); err != nil {
					report(err)
					if errors.Is(err, compiler.ErrREPLStateLimit) {
						return 1
					}
				}
			}
		}
		if readErr == io.EOF {
			if prompt {
				fmt.Fprintln(stdout)
			}
			return 0
		}
		if readErr != nil {
			report(readErr)
			return 1
		}
	}
}
