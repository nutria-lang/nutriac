//go:build nutria_experimental_prepared_program

package compiler

import (
	"context"
	_ "embed"
	"strings"
	"testing"
)

//go:embed testdata/benchmarks/v1/review_policy/main.nutria
var resourceRuntimePolicySource string

type runtimeBenchCase struct {
	name, src, entry string
	args             []any
}

func runtimeBenchCases() []runtimeBenchCase {
	xs := make([]any, 64)
	for i := range xs {
		xs[i] = int64(i)
	}
	return []runtimeBenchCase{
		{"scalar", `pkg main
fun Step(n: Int) Int {return n+1}`, "Step", []any{int64(7)}},
		{"collection64", `pkg main
import collections/list
fun Dup(xs: List) List {let out=[];for v:=xs {list.Append(out,v);list.Append(out,v)};return out}`, "Dup", []any{xs}},
		{"flatJSON64", `pkg main
import enc/json
fun Decode(s: String) List {return json.Loads(s)}`, "Decode", []any{"[" + strings.Repeat("1,", 63) + "1]"}},
		{"recursive", `pkg main
fun Fib(n: Int) Int {if n<2 {return n};return Fib(n-1)+Fib(n-2)}`, "Fib", []any{int64(10)}},
		{"policyBatch64", resourceRuntimePolicySource, "CostBatch", []any{int64(64)}},
	}
}
func BenchmarkResourceRuntimeOrdinary(b *testing.B) {
	ctx := context.Background()
	for _, tc := range runtimeBenchCases() {
		p, err := CompileProgram(ctx, CompileOptions{Source: tc.src, Entrypoints: []string{tc.entry}})
		if err != nil {
			b.Fatal(err)
		}
		opts := ProgramRunOptions{Entry: tc.entry, Inputs: tc.args}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err := p.Run(ctx, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
