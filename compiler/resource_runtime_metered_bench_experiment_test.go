//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime

package compiler

import (
	"context"
	"testing"
)

func BenchmarkResourceRuntimeMetered(b *testing.B) {
	ctx := context.Background()
	for _, tc := range runtimeBenchCases() {
		p, err := CompileProgram(ctx, CompileOptions{Source: tc.src, Entrypoints: []string{tc.entry}})
		if err != nil {
			b.Fatal(err)
		}
		opts := ProgramRunOptions{Entry: tc.entry, Inputs: tc.args}
		baseline, err := p.Run(ctx, opts)
		if err != nil {
			b.Fatal(err)
		}
		witness, err := p.RunWithResources(ctx, opts, ResourceLimits{})
		if err != nil || witness.Result.Stats != baseline.Stats {
			b.Fatal(err, witness, baseline)
		}
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ReportMetric(float64(witness.Usage.ListElements), "list-slots/op")
			b.ReportMetric(float64(witness.Usage.ExternalCalls), "external/op")
			for i := 0; i < b.N; i++ {
				if _, err := p.RunWithResources(ctx, opts, ResourceLimits{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
