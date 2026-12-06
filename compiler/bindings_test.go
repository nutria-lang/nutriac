package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestExplicitBindings(t *testing.T) {
	root := t.TempDir()
	source(t, root, "later.nutria", `pkg main
fun Label() { ret "forward" }
`)
	entry := source(t, root, "main.nutria", `pkg main
import collections/dict
fun Main() {
  let n = 1
  if true {
    let scratch = 2
    n = n + scratch
  }
  if true {
    let scratch = 3
    n = n + scratch
  }
  for index, value := [7, 8] {
    let current = index
    value = value + current
    n = n + value
  }
  let d = {}
  d["total"] = n
  let _ = Label()
  _ = Label()
  for _, _ := [0] {}
  Println(dict.Get(d, "total", 0), Increment(n), Label())
}
fun Increment(p) { p = p + 1; ret p }
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "22 23 forward\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestBindingFailuresPrecedeOutput(t *testing.T) {
	for _, tc := range []struct{ name, body, suffix, want string }{
		{"undeclared write", "let total = 0; totla = total + 1", "", "assignment to undeclared local \"totla\""},
		{"dead write", "if false { totla = 1 }", "", "assignment to undeclared local"},
		{"dead read", "if false { Println(totla) }", "", "undefined name totla"},
		{"short circuit still checks names", "if false && missing {}", "", "undefined name missing"},
		{"forward local read", "let a = b; let b = 1", "", "undefined name b"},
		{"initializer doesn't see own name", "let a = a", "", "undefined name a"},
		{"scope ends at brace", "if true { let a = 1 }; Println(a)", "", "undefined name a"},
		{"sibling can't see local", "if false { let a = 1 } else { a = 2 }", "", "assignment to undeclared local \"a\""},
		{"loop scope ends", "for a := 1..2 {}; Println(a)", "", "undefined name a"},
		{"loop body scope ends", "for a := 1..2 { let b = a }; Println(b)", "", "undefined name b"},
		{"let shadow", "let a = 1; if false { let a = 2 }", "", "would shadow a visible local"},
		{"let duplicate", "let a = 1; let a = 2", "", "would shadow a visible local"},
		{"parameter shadow", "Helper(1)", "fun Helper(p) { if false { let p = 1 } }", "would shadow a visible local"},
		{"loop shadows parameter", "Helper(1)", "fun Helper(p) { for p := [0] {} }", "would shadow a visible local"},
		{"nested loop shadow", "for v := [0] { for v := [1] {} }", "", "would shadow a visible local"},
		{"duplicate loop binding", "for x, x := [0] {}", "", "would shadow a visible local"},
		{"loop name invisible in iterable", "for x := [x] {}", "", "undefined name x"},
		{"can't assign to function", "Helper = 3", "fun Helper() {}", "assignment to undeclared local"},
		{"can't assign to builtin", "Len = 3", "", "assignment to undeclared local"},
		{"discard can't be read", "let _ = 0; Println(_)", "", "discard cannot be read"},
		{"checker covers uncalled functions", "", "fun Helper() { Println(missing) }", "undefined name missing"},
		{"initializer required", "let x", "", "expected ="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() { Println(\"not reached\"); "+tc.body+" }\n"+tc.suffix)
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %q before any output", out.String(), err, tc.want)
			}
		})
	}
}
