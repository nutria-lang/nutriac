package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestCallScratchPreservesArgumentOrderAndNestedCalls(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
import collections/list
fun Mark(log, label) {
    log["trace"] += label
    ret label
}

fun Pack(a, b, c, d) { ret a + b + c + d }
fun Wide(a, b, c, d, e) { ret a + b + c + d + e }
fun Descend(n, label) {
    if n == 0 { ret label }
    ret Descend(n - 1, label + ".")
}
fun Main() {
    let log = {"trace": ""}
    let result = Pack(Mark(log, "A"), Pack(Mark(log, "B"), Mark(log, "C"), Mark(log, "D"), Mark(log, "E")), Mark(log, "F"), "G")
    Println(result, log["trace"])
    Println(Wide("a", "b", "c", Pack("d", "e", "f", "g"), "h"))
    Println(Pack("<", Descend(40, "x"), ">", "!"))
    let field = "score"
    let less = fun(a, b) { ret Ascending(a[field], b[field]) }
    let sorted = list.Sorted([{"score": 2}, {"score": 1}], less)
    Println(sorted[0]["score"], sorted[1]["score"])
    Println("", "a\nβ")
}
fun Ascending(a, b) { ret a < b }
`)
	var out bytes.Buffer
	want := "ABCDEFG ABCDEF\nabcdefgh\n<x" + strings.Repeat(".", 40) + ">!\n1 2\n a\nβ\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestCallScratchClearsAfterArgumentFailure(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
    Println("retained?", Identity("nested"), 1 / 0)
}
fun Identity(x) { ret x }
`)
	var out bytes.Buffer
	var m machine
	fn := m.prepare(entry, &out, false)
	var err error
	func() {
		defer m.captureDiagnostic(&err)
		m.call(fn, fn.decl.Name.At, nil)
	}()
	if err == nil || !strings.Contains(err.Error(), "division by zero") || out.Len() != 0 {
		t.Fatalf("err = %v, output = %q", err, out.String())
	}
	if m.nesting != 0 || m.callScratch == nil {
		t.Fatalf("unexpected state after failure: nesting=%d, scratch initialized=%t", m.nesting, m.callScratch != nil)
	}
	for i, row := range m.callScratch {
		for j, v := range row {
			if v != nil {
				t.Fatalf("scratch [%d][%d] still retains %v", i, j, v)
			}
		}
	}
}
