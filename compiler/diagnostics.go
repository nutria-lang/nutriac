package compiler

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func diagnosticLine(src string, line int) string {
	if line < 1 {
		return ""
	}
	src = strings.TrimPrefix(src, "\uFEFF")
	src = strings.ReplaceAll(strings.ReplaceAll(src, "\r\n", "\n"), "\r", "\n")
	for i := 1; i < line; i++ {
		_, rest, ok := strings.Cut(src, "\n")
		if !ok {
			return ""
		}
		src = rest
	}
	text, _, _ := strings.Cut(src, "\n")
	return text
}

func nameHint(wrong string, visible map[string]token.Pos, fn *function) string {
	if n := utf8.RuneCountInString(wrong); n < 3 || n > 48 {
		return ""
	}
	var best string
	ambiguous := false
	check := func(name string) {
		if name == best || len(name) > 192 || !oneEdit([]rune(wrong), []rune(name)) {
			return
		}
		if best != "" {
			ambiguous = true
		} else {
			best = name
		}
	}
	for name := range visible {
		check(name)
	}
	for name := range fn.imports {
		check(name)
	}
	for name := range fn.pkg.funcs {
		check(name)
	}
	for name := range core {
		check(name)
	}
	if ambiguous || best == "" {
		return ""
	}
	return fmt.Sprintf("Did you mean %q?", best)
}

func oneEdit(a, b []rune) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) < len(b) {
		for j := i; j < len(a); j++ {
			if a[j] != b[j+1] {
				return false
			}
		}
		return true
	}
	if i == len(a) {
		return false
	}
	j := i + 1
	if j < len(a) && a[j] != b[j] {
		if a[i] != b[j] || a[j] != b[i] {
			return false
		}
		j++
	}
	for ; j < len(a); j++ {
		if a[j] != b[j] {
			return false
		}
	}
	return true
}
