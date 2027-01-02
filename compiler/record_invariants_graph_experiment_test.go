//go:build nutria_experimental_record_invariants && nutria_experimental_typed_json && nutria_experimental_prepared_program

package compiler

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestRecordInvariantReviewPreparedGraphCompatibility(t *testing.T) {
	ctx := context.Background()
	makeSource := func(rule bool) string {
		var src strings.Builder
		src.WriteString("pkg main\nrecord Leaf { values: List[Int], marker: Int")
		if rule {
			src.WriteString(", invariant positive: marker > 0")
		}
		src.WriteString(" }\n")
		prev := "Leaf"
		for i := 0; i < 12; i++ {
			name := fmt.Sprintf("Layer%d", i)
			fmt.Fprintf(&src, "record %s { left: %s, right: %s }\n", name, prev, prev)
			prev = name
		}
		fmt.Fprintf(&src, "fun Input(x: %s) Int { return 1 }\nfun Rich(xs: List[%s]) Int { return Len(xs) }\n", prev, prev)
		return src.String()
	}
	// Expansion has >4,096 schema nodes, but the actual nominal declaration
	// DAG is tiny. No invariant means no new rejection at the Go boundary.
	for _, entry := range []string{"Input", "Rich"} {
		_, err := CompileProgram(ctx, CompileOptions{Source: makeSource(false), Entrypoints: []string{entry}})
		if err != nil {
			t.Errorf("%s: invariant-free DAG regression: %v", entry, err)
		}
		_, err = CompileProgram(ctx, CompileOptions{Source: makeSource(true), Entrypoints: []string{entry}})
		if err == nil || !strings.Contains(err.Error(), "does not yet support invariants on main.Leaf") {
			t.Errorf("%s: buried invariant not identified: %v", entry, err)
		}
	}
}
