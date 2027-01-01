package compiler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Identical harness can run against pre-discovery versions. Work is source-
// only: no runtime input acquisition, model call, or provider invocation.
func BenchmarkFailureDiscoveryCatalog(b *testing.B) {
	benchmarkFailureDiscoveryCatalog(b, InspectEffects)
}
func BenchmarkFailureDiscoveryEntry(b *testing.B) {
	benchmarkFailureDiscoveryCatalog(b, InspectEntryEffects)
}
func benchmarkFailureDiscoveryCatalog(b *testing.B, inspect func(string) (EffectReport, CheckResult)) {
	for _, count := range []int{20, 200} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var src strings.Builder
			src.WriteString("pkg main\nimport (strconv,io/text,core/result)\nfun Main(){ F0() }\n")
			for i := 0; i < count; i++ {
				fmt.Fprintf(&src, "fun F%d(){ let _=strconv.TryParseInt(\"bad\"); let _=text.TryLoad(\"fixture\"); let _=result.Failure(\"review_rejected\",\"\");", i)
				if i+1 < count {
					fmt.Fprintf(&src, "F%d()", i+1)
				}
				src.WriteString("}\n")
			}
			path := filepath.Join(b.TempDir(), "main.nutria")
			if err := os.WriteFile(path, []byte(src.String()), 0600); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				report, checked := inspect(path)
				if len(checked.Diagnostics) > 0 {
					b.Fatal(checked.Diagnostics)
				}
				out, err := json.Marshal(report)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportMetric(float64(len(out)), "json-B/op")
			}
		})
	}
}
