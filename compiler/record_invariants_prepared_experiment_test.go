//go:build nutria_experimental_record_invariants && nutria_experimental_prepared_program

package compiler

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRecordInvariantPreparedBoundary(t *testing.T) {
	ctx := context.Background()
	base := "pkg main\n" + invariantFinding + "fun Internal(n: Int) Int { let f = Finding { firstLine: n, lastLine: 9 }; return f.firstLine }\nfun Direct(f: Finding) Int { return f.firstLine }\nfun Generic(xs: List) Int { return Len(xs) }\nfun Output(n: Int) List { return [Finding { firstLine: n, lastLine: 9 }] }\n"
	if _, err := CompileProgram(ctx, CompileOptions{Source: base, Entrypoints: []string{"Direct"}}); err == nil || !strings.Contains(err.Error(), "does not yet support invariants") {
		t.Fatalf("direct input %v", err)
	}
	p, err := CompileProgram(ctx, CompileOptions{Source: base, Entrypoints: []string{"Internal", "Generic", "Output"}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := int64(1); i <= 8; i++ {
		wg.Add(1)
		go func(i int64) {
			defer wg.Done()
			got, err := p.Run(ctx, ProgramRunOptions{Entry: "Internal", Inputs: []any{i}})
			if err != nil || got.Value != i {
				t.Errorf("%v %v", got, err)
			}
		}(i)
	}
	wg.Wait()
	_, err = p.Run(ctx, ProgramRunOptions{Entry: "Internal", Inputs: []any{int64(0)}})
	invariantDiagnostic(t, err, token.RecordInvariantViolation, "positive")
	forged := ProgramRecord{Type: "main.Finding", Fields: map[string]any{"firstLine": int64(0), "lastLine": int64(9)}}
	_, err = p.Run(ctx, ProgramRunOptions{Entry: "Generic", Inputs: []any{[]any{forged}}})
	if err == nil || !strings.Contains(err.Error(), "input boundary does not yet support invariants") {
		t.Fatalf("nested input %v", err)
	}
	_, err = p.Run(ctx, ProgramRunOptions{Entry: "Output", Inputs: []any{int64(1)}})
	if err == nil || !strings.Contains(err.Error(), "output boundary does not yet support invariants") {
		t.Fatalf("nested output %v", err)
	}
	found := false
	for _, tag := range programBuildIdentity().Features {
		if tag == "nutria_experimental_record_invariants" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing feature identity")
	}
}
