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
	p, err := CompileProgram(ctx, CompileOptions{Source: base, Entrypoints: []string{"Internal", "Generic", "Output", "Direct"}})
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
	if err == nil || !strings.Contains(err.Error(), "Finding.positive") {
		t.Fatalf("nested input %v", err)
	}
	_, err = p.Run(ctx, ProgramRunOptions{Entry: "Direct", Inputs: []any{forged}})
	if err == nil || !strings.Contains(err.Error(), "Finding.positive") {
		t.Fatalf("direct input %v", err)
	}
	valid := ProgramRecord{Type: "main.Finding", Fields: map[string]any{"firstLine": int64(1), "lastLine": int64(9)}}
	got, err := p.Run(ctx, ProgramRunOptions{Entry: "Direct", Inputs: []any{valid}})
	if err != nil || got.Value != int64(1) || got.Stats.BoundarySteps+got.Stats.GuestSteps != got.Stats.Steps {
		t.Fatalf("valid input %+v %v", got, err)
	}
	got, err = p.Run(ctx, ProgramRunOptions{Entry: "Output", Inputs: []any{int64(1)}})
	if err != nil || got.Value.([]any)[0].(ProgramRecord).Fields["firstLine"] != int64(1) {
		t.Fatalf("nested output %+v %v", got, err)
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

func TestRecordInvariantReviewPreparedEnumWitness(t *testing.T) {
	p, err := CompileProgram(context.Background(), CompileOptions{Source: invariantEnumWitnessSource, Entrypoints: []string{"Make"}})
	if err != nil {
		t.Fatal(err)
	}
	f := findFailure(t, p.Descriptor().Entrypoints[0].Effects.Failures.Fatal, token.RecordInvariantViolation)
	_, err = p.Run(context.Background(), ProgramRunOptions{Entry: "Make", Inputs: []any{ProgramEnum{Type: "main.Phase", Variant: "Done"}}})
	diag := invariantDiagnostic(t, err, token.RecordInvariantViolation, "Job.ready")
	if int(f.Origin.Line) != diag.At.Line || f.Origin.Line != 6 {
		t.Fatalf("wrong origin %+v, runtime %+v", f, diag)
	}
}

func TestRecordInvariantPreparedSpreadWitnessOrder(t *testing.T) {
	const src = "pkg main\nrecord R { x: Int, y: Int, invariant positive: x > 0 }\nfun Make(n: Int) Int {\n let _ = R {\n ...R { x: n, y: 1 },\n y: 2\n }\n return 1\n}\n"
	p, err := CompileProgram(context.Background(), CompileOptions{Source: src, Entrypoints: []string{"Make"}})
	if err != nil {
		t.Fatal(err)
	}
	f := findFailure(t, p.Descriptor().Entrypoints[0].Effects.Failures.Fatal, token.RecordInvariantViolation)
	_, err = p.Run(context.Background(), ProgramRunOptions{Entry: "Make", Inputs: []any{int64(0)}})
	d := invariantDiagnostic(t, err, token.RecordInvariantViolation, "R.positive")
	if f.Origin.Line != 5 || f.Origin.Line != d.At.Line || f.Origin.Column != d.At.Column {
		t.Fatalf("wrong origin %+v, runtime %+v", f, d)
	}
}

func TestRecordInvariantPreparedUnrelatedSpreadProof(t *testing.T) {
	const src = "pkg main\nrecord R { x: Int, y: Int, invariant positive: x > 0 }\nfun Change(r: R, n: Int) R { return R { ...r, y: n } }\nfun Make(n: Int) Int { return Change(R { x: 1, y: 1 }, n).y }\n"
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: src, Entrypoints: []string{"Make"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range p.Descriptor().Entrypoints[0].Effects.Failures.Fatal.Findings {
		if f.Code == token.RecordInvariantViolation {
			t.Fatalf("spurious prepared invariant failure %+v", f)
		}
	}
	for _, n := range []int64{-1, 0, 2} {
		got, err := p.Run(ctx, ProgramRunOptions{Entry: "Make", Inputs: []any{n}})
		if err != nil || got.Value != n {
			t.Fatalf("%d: %v %v", n, got, err)
		}
	}
}
