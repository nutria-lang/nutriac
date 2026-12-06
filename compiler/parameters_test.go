package compiler

import (
	"bytes"
	"testing"
)

func TestParameterSlotsOwnBindingsAcrossCalls(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
  let d = {"count": 0}
  let number = 3
  Println(Slots(number, 999, 5, 7, d, 888, 9, 11))
  Println(Slots(number, 999, 5, 7, d, 888, 9, 11))
  Println(number, d["count"], Recurse(3, 0))
}
fun Slots(a, _, c, d, shared, _, g, h) {
  if true {
    a = a + 1
    h = h + 2
  }
  shared["count"] = shared["count"] + 1
  for n := 1..2 { g = g + n }
  ret a + c + d + g + h
}
fun Recurse(n, total) {
  if n == 0 { ret total }
  let previous = n
  n = n - 1
  ret Recurse(n, total + previous) + n
}
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "41\n41\n3 2 9\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}
