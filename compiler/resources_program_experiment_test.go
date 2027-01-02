//go:build nutria_experimental_resources && nutria_experimental_prepared_program

package compiler

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestResourceInspectionPreparedOracle(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: resourcesDuplicate, Entrypoints: []string{"Duplicate"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	d := p.Descriptor()
	if !slices.Contains(d.Build.Features, "nutria_experimental_resources") {
		t.Fatal(d.Build)
	}
	b := d.Entrypoints[0].Effects.Resources.ListElements
	for n := 0; n <= 20; n++ {
		xs := make([]any, n)
		for i := range xs {
			xs[i] = int64(i)
		}
		got, err := p.Run(ctx, ProgramRunOptions{Entry: "Duplicate", Inputs: []any{xs}})
		if err != nil {
			t.Fatal(err)
		}
		out := got.Value.([]any)
		bound, ok := evalResourceOracle(b.Expression, []uint64{uint64(n)})
		if !ok || bound != uint64(len(out)) || len(out) != 2*n {
			t.Fatal(b, out)
		}
	}
	before, _ := json.Marshal(p.Descriptor())
	// All pointers, expression children and slices must be detached.
	if !mutateResourceTestLeaf(b.Expression) {
		t.Fatal("expected a mutable numeric expression leaf", b)
	}
	if upper := d.Entrypoints[0].Effects.Resources.DictEntries.Upper; upper != nil {
		*upper = 999
	} else {
		t.Fatal("expected a constant Dict bound")
	}
	after, _ := json.Marshal(p.Descriptor())
	if !bytes.Equal(before, after) {
		t.Fatal("descriptor aliased")
	}
	plain, err := CompileProgram(ctx, CompileOptions{Source: resourcesDuplicate, Entrypoints: []string{"Duplicate"}})
	if err != nil || plain.Descriptor().Entrypoints[0].Effects.Resources != nil {
		t.Fatal(err)
	}
	in := ProgramRunOptions{Entry: "Duplicate", Inputs: []any{[]any{int64(1), int64(2)}}}
	a, err := plain.Run(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	z, err := p.Run(ctx, in)
	if err != nil || !reflect.DeepEqual(a, z) {
		t.Fatal(a, z, err)
	}
}
func TestResourceInspectionPreparedHostAttempts(t *testing.T) {
	ctx := context.Background()
	src := `pkg main
import host/verify
fun Main() {
    let read = verify.Read
    for n := 0..<4 { let _ = read(n) }
}
`
	schema := []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"Int"}, Result: "List<Int>", Effects: []string{"review.read"}}}}}
	p, err := CompileProgram(ctx, CompileOptions{Source: src, HostModules: schema, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	s := p.Descriptor().Entrypoints[0].Effects.Resources
	wantResource(t, s.ExternalCalls, 4)
	wantUnknownResource(t, s.ListElements)
	if !s.OperationsComplete || len(s.Operations) != 1 || s.Operations[0].Operation != "host/verify.Read" {
		t.Fatal(s)
	}
	wantResource(t, s.Operations[0].Bound, 4)
	for _, allowed := range []bool{true, false} {
		calls, grants := 0, 0
		got, err := p.Run(ctx, ProgramRunOptions{HostCallLimit: 4,
			HostBindings: map[string]HostCallback{"host/verify.Read": func(context.Context, []any) HostResult { calls++; return HostResult{Value: []any{int64(1), int64(2)}} }},
			HostGrants:   map[string]HostGrant{"host/verify.Read": func(context.Context, []any) bool { grants++; return allowed }},
		})
		if allowed {
			if err != nil || calls != 4 || grants != 4 || got.Stats.HostCalls != 4 {
				t.Fatal(got, err, calls, grants)
			}
		} else {
			if err == nil || calls != 0 || grants != 1 || got.Stats.HostCalls != 1 {
				t.Fatal(got, err, calls, grants)
			}
		}
	}
}

//go:embed testdata/benchmarks/v1/review_policy/main.nutria
var resourcePolicyFixture string

func TestResourceInspectionPinnedPolicyOracle(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: resourcePolicyFixture, Entrypoints: []string{"CostCases", "CostBatch"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	var actualCount int
	got, err := p.Run(ctx, ProgramRunOptions{Entry: "CostCases"})
	if err != nil {
		t.Fatal(err)
	}
	rows := got.Value.([]any)
	actualCount = len(rows)
	for _, e := range p.Descriptor().Entrypoints {
		s := e.Effects.Resources
		wantResource(t, s.ListElements, uint64(actualCount))
		wantResource(t, s.DictEntries, 0)
		wantResource(t, s.SetMembers, 0)
		wantResource(t, s.ExternalCalls, 0)
	}
	batch, err := p.Run(ctx, ProgramRunOptions{Entry: "CostBatch", Inputs: []any{int64(actualCount)}})
	if err != nil || batch.Value != int64(actualCount) {
		t.Fatal(batch, err)
	}
}
func BenchmarkResourceInspectionPrepared(b *testing.B) {
	ctx := context.Background()
	for _, enabled := range []bool{false, true} {
		name := "effects"
		if enabled {
			name = "resources"
		}
		b.Run(name, func(b *testing.B) {
			opts := CompileOptions{Source: resourcePolicyFixture, Entrypoints: []string{"CostCases", "CostBatch"}, InspectResources: enabled}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p, err := CompileProgram(ctx, opts)
				if err != nil || p == nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestResourceInspectionAliasedCopyOracle(t *testing.T) {
	ctx := context.Background()
	src := `pkg main
import collections/list
fun GrowAndCopy(a: List,b: List,driver: List) Int {
    let copies = 0
    for e := driver {
        list.Append(a,e)
        let reversed = list.Reverse(b)
        copies = copies + Len(reversed)
    }
    return copies + Len(a) - 1
}
fun Distinct(driver: List) Int {
    let a = [0]
    let b = [0]
    let initial = Len(a)+Len(b)
    return initial + GrowAndCopy(a,b,driver)
}
fun Aliased(driver: List) Int {
    let a = [0]
    let b = [0]
    let initial = Len(a)+Len(b)
    return initial + GrowAndCopy(a,a,driver)
}
`
	p, err := CompileProgram(ctx, CompileOptions{Source: src, Entrypoints: []string{"Distinct", "Aliased"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	for n := 0; n <= 5; n++ {
		driver := make([]any, n)
		for i := range driver {
			driver[i] = int64(i)
		}
		for _, entry := range p.Descriptor().Entrypoints {
			want := 2 + 2*n
			if entry.Name == "Aliased" {
				want += n * (n + 1) / 2
			}
			got, err := p.Run(ctx, ProgramRunOptions{Entry: entry.Name, Inputs: []any{driver}})
			if err != nil || got.Value != int64(want) {
				t.Fatal(entry.Name, n, got, err, want)
			}
			s := entry.Effects.Resources
			if s.ListElements.Kind == "bounded" {
				upper, ok := evalResourceOracle(s.ListElements.Expression, []uint64{uint64(n)})
				if s.ListElements.Upper != nil {
					upper, ok = *s.ListElements.Upper, true
				}
				if !ok || upper < uint64(want) {
					t.Fatal("stale length underbound", entry.Name, n, want, s.ListElements)
				}
			} else {
				wantUnknownResource(t, s.ListElements)
			}
			wantResource(t, s.DictEntries, 0)
			wantResource(t, s.SetMembers, 0)
			wantResource(t, s.ExternalCalls, 0)
		}
	}
}
func TestResourceInspectionAdapterVersusEntryInput(t *testing.T) {
	ctx := context.Background()
	src := `pkg main
import host/verify
fun Input(xs: List) Int {return Len(xs)}
fun Read() Int {
    match verify.Read() {
        ok(xs) -> return Len(xs)
        err(_,_) -> return 0
    }
}
`
	schema := []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Result: "List<Int>", Effects: []string{"review.read"}}}}}
	p, err := CompileProgram(ctx, CompileOptions{Source: src, HostModules: schema, Entrypoints: []string{"Input", "Read"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	xs := []any{int64(1), int64(2), int64(3)}
	for _, entry := range p.Descriptor().Entrypoints {
		s := entry.Effects.Resources
		opts := ProgramRunOptions{Entry: entry.Name}
		if entry.Name == "Input" {
			opts.Inputs = []any{xs}
			wantResource(t, s.ListElements, 0)
			wantResource(t, s.ExternalCalls, 0)
		} else {
			opts.HostCallLimit = 1
			opts.HostBindings = map[string]HostCallback{"host/verify.Read": func(context.Context, []any) HostResult { return HostResult{Value: xs} }}
			opts.HostGrants = map[string]HostGrant{"host/verify.Read": func(context.Context, []any) bool { return true }}
			wantUnknownResource(t, s.ListElements)
			wantResource(t, s.ExternalCalls, 1)
		}
		got, err := p.Run(ctx, opts)
		if err != nil || got.Value != int64(3) {
			t.Fatal(entry.Name, got, err)
		}
		if entry.Name == "Read" && got.Stats.HostCalls != 1 {
			t.Fatal(got)
		}
	}
}

func TestResourceInspectionPreparedRootAdmission(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("large source stress fixture")
	}
	var src strings.Builder
	src.WriteString("pkg main\n")
	for i := 0; i < resourceNodeLimit; i++ {
		fmt.Fprintf(&src, "fun Unused%d(){}\n", i)
	}
	src.WriteString("fun Helper() List {return [1,2]}\nfun Entry() List {return Helper()}\n")
	p, err := CompileProgram(context.Background(), CompileOptions{Source: src.String(), Entrypoints: []string{"Entry"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	r := p.Descriptor().Entrypoints[0].Effects.Resources
	wantResource(t, r.ListElements, 2)
	wantResource(t, r.ExternalCalls, 0)
}

func TestResourceInspectionPreparedLegacyFailureOrder(t *testing.T) {
	for _, tc := range resourceFailureOrderFixtures() {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			base := CompileOptions{Source: tc.source}
			plain, err := CompileProgram(ctx, base)
			if err != nil {
				t.Fatal(err)
			}
			base.InspectResources = true
			with, err := CompileProgram(ctx, base)
			if err != nil {
				t.Fatal(err)
			}
			want := plain.Descriptor().Entrypoints[0].Effects
			got := with.Descriptor().Entrypoints[0].Effects
			resourceFailureCheck(t, tc, want.Failures)
			if got.Resources == nil {
				t.Fatal("missing resource metadata")
			}
			got.Resources = nil
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("prior descriptor changed, recoverable counts %d/%d", resourceRecoverableCount(got.Failures), resourceRecoverableCount(want.Failures))
			}
		})
	}
}

// Prefer a constant leaf but don't depend on commutative operand order.
// If the expression normalizes to only length leaves, mutate a slot instead.
func mutateResourceTestLeaf(e *ResourceExpression) bool {
	var leaves []*ResourceExpression
	var visit func(*ResourceExpression)
	visit = func(x *ResourceExpression) {
		if x == nil {
			return
		}
		if x.Op == "constant" && x.Value != nil || x.Op == "entry_length" && x.Parameter != nil {
			leaves = append(leaves, x)
		}
		for _, child := range x.Args {
			visit(child)
		}
	}
	visit(e)
	for _, leaf := range leaves {
		if leaf.Op == "constant" {
			*leaf.Value = 999
			return true
		}
	}
	for _, leaf := range leaves {
		if leaf.Op == "entry_length" {
			*leaf.Parameter = 999
			return true
		}
	}
	return false
}
func TestResourceInspectionDetachmentMutationOrder(t *testing.T) {
	for _, constantFirst := range []bool{false, true} {
		value := uint64(2)
		slot := 0
		c := &ResourceExpression{Op: "constant", Value: &value}
		l := &ResourceExpression{Op: "entry_length", Parameter: &slot}
		args := []*ResourceExpression{l, c}
		if constantFirst {
			args[0], args[1] = args[1], args[0]
		}
		e := &ResourceExpression{Op: "multiply", Args: args}
		if !mutateResourceTestLeaf(e) || value != 999 || slot != 0 {
			t.Fatal(value, slot)
		}
	}
	slot := 0
	if !mutateResourceTestLeaf(&ResourceExpression{Op: "entry_length", Parameter: &slot}) || slot != 999 || mutateResourceTestLeaf(nil) {
		t.Fatal(slot)
	}
}
