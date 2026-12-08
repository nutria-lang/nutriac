package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoopControls(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
  let x = 99
  for outer := ["a", "b"] {
    for row := 1..4 {
      if row == 1 { continue }
      if row == 3 { break }
      Println(outer, row)
    }
    Println(outer, "done")
  }
  Println(x)
  let i = 0
  for i < 4 {
    i = i + 1
    if i % 2 == 0 { continue }
    Println(i)
  }
  for false { Println("unreachable") }
  for true { break }
  for item := {"left", "right", "last"} {
    if item == "left" { continue }
    Println(item)
    break
  }
  Println(First(), ConditionalReturn())
}

fun First() {
  for i := 3..1 {
    if i == 3 { continue }
    ret i
  }
  ret 0
}

fun ConditionalReturn() {
  for true { ret 7 }
}
`)
	var out bytes.Buffer
	err := Run(path, &out)
	want := "a 2\na done\nb 2\nb done\n99\n1\n3\nright\n2 7\n"
	if err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestDictionaryLoopControlRestoresIterationState(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
  let d = {"a": 0, "b": 0}
  for key := d {
    for inner := d { break }
    d[key] = d[key] + 1
    if key == "a" { continue }
    break
  }
  d["after"] = 2
  Visit(d)
  d["afterReturn"] = 3
  Println(d["a"], d["b"], d["after"], d["afterReturn"])
}

fun Visit(d) {
  for key := d { ret key }
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "1 1 2 3\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestLoopControlDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, body, suffix, want string }{
		{"invalid break before execution", `Println("not reached"); if false { break }`, "", "break must be inside a loop"},
		{"invalid continue before execution", `Println("not reached"); if false { continue }`, "", "continue must be inside a loop"},
		{"helper cannot exit caller loop", `for true { Helper(); break }`, `fun Helper() { break }`, "break must be inside a loop"},
		{"loop context ends at closing brace", `for true { break }; continue`, "", "continue must be inside a loop"},
		{"condition requires boolean", `for 1 { break }`, "", "expected boolean, got integer"},
		{"limit with repeated continue", `for true { continue }`, "", "execution step limit exceeded"},
		{"limit with empty body", `for true {}`, "", "execution step limit exceeded"},
		{"unlabeled control only", `for true { break outer }`, "", "expected a newline or semicolon"},
		{"bare loop excluded", `for {}`, "", "expected {"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() { "+tc.body+" }\n"+tc.suffix)
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want fatal %q before any output", out.String(), err, tc.want)
			}
		})
	}
}

func TestReusedIterationScopesPreserveLocalsAndCaptures(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
    let outside = 50
    for i := 1..3 {
        let local = i * 10
        let snapshot = fun() { ret local + i + outside }
        local += 9
        i += 100
        if local == 19 { continue }
        for j, letter := "ab" {
            let inner = j
            if letter == "a" { continue }
            Println(inner, letter, local, i, snapshot())
            break
        }
        if local == 39 { break }
    }
    Println(outside, First()["value"])
}

fun First() {
    for _ := [] { Println("not reached") }
    for key := {"a": 1, "b": 2} {
        let value = {"value": key}
        ret value
    }
    ret {"value": "unused"}
}
`)
	var out bytes.Buffer
	want := "1 b 29 102 72\n1 b 39 103 83\n50 a\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}
