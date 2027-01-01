//go:build nutria_experimental_prepared_program

package compiler

import (
	"context"
	"testing"
)

func BenchmarkFailureDiscoveryPreparedCompile(b *testing.B) {
	opts := CompileOptions{Source: replaySource, Entrypoints: []string{"Choose", "Direct", "Mixed"}, HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{"review.read"}}}}}}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CompileProgram(ctx, opts); err != nil {
			b.Fatal(err)
		}
	}
}
