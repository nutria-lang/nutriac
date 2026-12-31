package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkNativeDescriptorDoc(b *testing.B) {
	queries := []string{"text.TryLoad", "math.Min", "text.Split", "io/text", "math", "json.TryLoad", "json", "result", ""}
	if parallelExperimentEnabled {
		queries = append(queries, "list.Map")
	}
	for _, query := range queries {
		name := query
		if name == "" {
			name = "overview"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				doc, err := Document(query)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := json.Marshal(doc); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkNativeContractCheck(b *testing.B) {
	path := filepath.Join(b.TempDir(), "main.nutria")
	src := "pkg main\nimport enc/json\nimport core/result\nfun Main() {\n" +
		strings.Repeat("let _ = result.Ok(result.Success(1)); let _ = json.Dumps({\"x\":1})\n", 500) +
		"}\n"
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		b.Fatal(err)
	}
	if ds := Check(path, nil).Diagnostics; len(ds) != 0 {
		b.Fatal(ds)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ds := Check(path, nil).Diagnostics; len(ds) != 0 {
			b.Fatal(ds)
		}
	}
}
