//go:build nutria_experimental_record_invariants

package formatter

import (
	"github.com/nutria-lang/nutriac/parser"
	"strings"
	"testing"
)

func TestRecordInvariantFormat(t *testing.T) {
	src := "pkg main\nrecord Finding {\nfirstLine:Int\nlastLine:Int\ninvariant positive:firstLine>0\ninvariant ordered:lastLine>=firstLine\n}\nfun Main(){}\n"
	got, err := Format("test.nutria", src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "    invariant positive: firstLine > 0") || !strings.Contains(got, "    invariant ordered: lastLine >= firstLine") {
		t.Fatal(got)
	}
	if _, err := parser.Parse("test.nutria", got); err != nil {
		t.Fatal(err)
	}
	next, err := Format("test.nutria", got)
	if err != nil || next != got {
		t.Fatalf("not idempotent %v", err)
	}
}
