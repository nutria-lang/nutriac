//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime && nutria_experimental_resources

package compiler

import (
	"context"
	"testing"
)

func TestResourceRuntimeStaticUnknownAndUpperBounds(t *testing.T) {
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import collections/list
fun Unknown(n: Int) List {
    let xs=[]
    for n>0 {list.Append(xs,n);n=n-1}
    return xs
}
fun Upper(xs: List) List {
    let ys=[]
    for v:=xs {list.Append(ys,v);list.Append(ys,v)}
    return ys
}
`, Entrypoints: []string{"Unknown", "Upper"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range p.Descriptor().Entrypoints {
		var inputs []any
		switch entry.Name {
		case "Unknown":
			wantUnknownResource(t, entry.Effects.Resources.ListElements)
			inputs = []any{int64(3)}
		case "Upper":
			inputs = []any{[]any{int64(1), int64(2), int64(3)}}
			// A cap under the static upper bound is admitted if the
			// actual invocation consumes less. For this exact loop it
			// will reject only at the sixth attempted slot.
			r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Entry: entry.Name, Inputs: inputs}, ResourceLimits{ListElements: runtimeLimit(5)})
			requireRuntimeCode(t, err, "N3046")
			wantRuntimeUsage(t, r.Usage, 5, 0, 0, 0)
		default:
			t.Fatal(entry.Name)
		}
		r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Entry: entry.Name, Inputs: inputs}, ResourceLimits{ListElements: runtimeLimit(6)})
		if err != nil {
			t.Fatal(err)
		}
		if entry.Name == "Unknown" {
			wantRuntimeUsage(t, r.Usage, 3, 0, 0, 0)
		} else {
			wantRuntimeUsage(t, r.Usage, 6, 0, 0, 0)
			u, ok := evalResourceOracle(entry.Effects.Resources.ListElements.Expression, []uint64{3})
			if !ok || u < r.Usage.ListElements {
				t.Fatal(u, r)
			}
		}
	}
}

func TestResourceRuntimeConservativeUpperDoesNotReject(t *testing.T) {
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import collections/list
fun Maybe(need: Bool) List {
    let xs=[]
    if need { list.Append(xs,1); list.Append(xs,2) }
    return xs
}`, Entrypoints: []string{"Maybe"}, InspectResources: true})
	if err != nil {
		t.Fatal(err)
	}
	wantResource(t, p.Descriptor().Entrypoints[0].Effects.Resources.ListElements, 2)
	r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Entry: "Maybe", Inputs: []any{false}}, ResourceLimits{ListElements: runtimeLimit(0)})
	if err != nil {
		t.Fatal(r, err)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
}
