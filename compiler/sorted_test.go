package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestListSortedUsesNamedCallbackAndStableShallowCopy(t *testing.T) {
	root := t.TempDir()
	source(t, root, "order/before.nutria", `pkg order
fun ByCount(a, b) { ret a["count"] > b["count"] }
fun ByCountThenWord(a, b) {
  if a["count"] != b["count"] { ret a["count"] > b["count"] }
  ret a["word"] < b["word"]
}
`)
	entry := source(t, root, "main.nutria", `pkg main
import (collections/list, order)
fun Main() {
  let rows = [{"word":"zebra","count":2}, {"word":"pear","count":3}, {"word":"apple","count":2}, {"word":"plum","count":1}]
  let alias = rows
  let callback = order.ByCount
  let stable = list.Sorted(rows, callback)
  let ranked = list.Sorted(rows, order.ByCountThenWord)
  for row := stable { Println(row["word"]) }
  for row := ranked { Println(row["word"]) }
  Println(rows[0]["word"], alias[1]["word"], Len(rows))
  stable[0]["count"] = 9
  list.Append(stable, null)
  list.Append(alias, null)
  Println(rows[1]["count"], Len(rows), Len(stable), Len(ranked))
}
`)
	var out bytes.Buffer
	want := "pear\nzebra\napple\nplum\npear\napple\nzebra\nplum\nzebra pear 4\n9 5 5 4\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestListSortedEmptyAndSingletonDoNotCallComparator(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", listImports+`fun Main() {
  let one = [8]
  let empty = list.Sorted([], NoCall)
  let single = list.Sorted(one, NoCall)
  list.Append(single, 1)
  Println(json.Dumps(empty), json.Dumps(single), json.Dumps(one))
}
fun NoCall(a, b) { Println("unexpected callback"); ret false }
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "[] [8,1] [8]\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestListSortedDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, body, helper, want string }{
		{"arity", `list.Sorted([])`, "", "list.Sorted expects a list and a comparator"},
		{"input type", `list.Sorted({})`, "", "list.Sorted expects a list and a comparator"},
		{"receiver type", `list.Sorted({}, Before)`, `fun Before(a,b) { ret false }`, "list.Sorted expects a list, got dictionary"},
		{"non-function", `list.Sorted([], true)`, "", "comparator must be a Nutria function with two parameters"},
		{"bad callback arity even empty", `list.Sorted([], Bad)`, `fun Bad(a) { ret true }`, "comparator must be a Nutria function with two parameters"},
		{"bad callback return", `list.Sorted([1, 2], Bad)`, `fun Bad(a, b) { ret 1 }`, "comparator Bad must return a boolean, got integer"},
		{"null callback return", `list.Sorted([1, 2], Bad)`, `fun Bad(a, b) { ret }`, "comparator Bad must return a boolean, got null"},
		{"append via alias", `let rows = []; let alias = rows; list.Append(rows, {"owner":alias}); list.Append(rows, {"owner":alias}); list.Sorted(rows, Bad)`, `fun Bad(a,b) { Add(a["owner"]); ret false }
fun Add(items) { list.Append(items, null) }`, "cannot append to the input list during sorting"},
		{"callback step budget", `list.Sorted([1, 2], Expensive)`, `fun Expensive(a,b) { for i := 1..1000000 {}; ret a < b }`, "execution step limit exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", listImports+"fun Main() { "+tc.body+"; Println(\"continued\") }\n"+tc.helper)
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %q and no output", out.String(), err, tc.want)
			}
		})
	}
}
