package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestParameterContractsCheckEntryNotAssignment(t *testing.T) {
	root := t.TempDir()
	source(t, root, "helper/main.nutria", `pkg helper
fun Label(n: Int, _: String, f: Float, enabled: Bool, rows: List, lookup: Dict, tags: Set, other) {
  n = "label"
  ret [n, f, enabled, Len(rows), Len(lookup), Len(tags), other]
}
`)
	entry := source(t, root, "main.nutria", `pkg main
import (helper, enc/json, collections/list)
fun Main() {
  let input = 3
  let invoke = helper.Label
  Println(json.Dumps(invoke(input, "checked discard", 1.5, true, [1, null, "mixed"], {}, {"x"}, null)))
  Println(input)
  Println(list.Sorted([3, 1, 2], Before))
}
fun Before(a: Int, b: Int) { ret a < b }
`)
	var out bytes.Buffer
	want := "[\"label\",1.5,true,3,0,1,null]\n3\n[1, 2, 3]\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestParameterContractDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, main, decl, want string }{
		{"string is not Int", `Need("2")`, `fun Need(n: Int) { Println("not reached") }`, "Need: parameter n expects Int, got String"},
		{"float is not Int", `Need(2.0)`, `fun Need(n: Int) { Println("not reached") }`, "expects Int, got Float"},
		{"int is not Float", `Need(2)`, `fun Need(n: Float) { Println("not reached") }`, "expects Float, got Int"},
		{"null mismatch", `Need(null)`, `fun Need(n: List) { Println("not reached") }`, "expects List, got null"},
		{"Dict and Set are distinct", `Need({"a"})`, `fun Need(n: Dict) { Println("not reached") }`, "expects Dict, got Set"},
		{"discard is still checked", `Need(2)`, `fun Need(_: String) { Println("not reached") }`, "parameter _ expects String, got Int"},
		{"arity before contract", `Need()`, `fun Need(n: Int) { Println("not reached") }`, "Need expects 1 arguments, got 0"},
		{"unknown even when uncalled", `Println("not reached")`, `fun Need(n: Integer) {}`, "unknown parameter contract Integer"},
		{"unknown on discarded argument", `Println("not reached")`, `fun Need(_: Foo) {}`, "unknown parameter contract Foo"},
		{"case-sensitive", `Println("not reached")`, `fun Need(n: int) {}`, "unknown parameter contract int"},
		{"checked when used as callback", `list.Sorted(["b", "a"], Before)`, `fun Before(a: Int, b: Int) { Println("not reached"); ret true }`, "Before: parameter a expects Int, got String"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nimport collections/list\nfun Main() { "+tc.main+" }\n"+tc.decl)
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %q before the body produces output", out.String(), err, tc.want)
			}
		})
	}
}

func TestParameterMismatchPointsToCallSite(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() {\n  Need(\"2\")\n}\nfun Need(n: Int) {}\n")
	var out bytes.Buffer
	err := Run(entry, &out)
	if err == nil || !strings.Contains(err.Error(), ":3:7: Need: parameter n expects Int, got String") || out.Len() != 0 {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}
