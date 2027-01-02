//go:build !nutria_experimental_record_invariants

package parser

import "testing"

func TestRecordInvariantSyntaxDisabled(t *testing.T) {
	if _, err := Parse("test.nutria", "pkg main\nrecord R { x: Int, invariant positive: x > 0 }\nfun Main(){}\n"); err == nil {
		t.Fatal("ordinary build accepted invariant syntax")
	}
	if _, err := Parse("test.nutria", "pkg main\nrecord R { invariant: Int }\nfun invariant(x){ return x }\nfun Main(){ Println(R{invariant: invariant(2)}) }\n"); err != nil {
		t.Fatal(err)
	}
}
