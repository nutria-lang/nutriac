package compiler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

// The same 25,000 paths, split into two workloads to separate repeated
// lookups from insertions. Warm evaluator; includes reading the fixture,
// excludes parsing/startup, and doesn't print or build a second output list.
func BenchmarkSetDedupPaths(b *testing.B) {
	const total = 25000
	for _, unique := range []int{1000, total} {
		b.Run(fmt.Sprintf("%dUnique", unique), func(b *testing.B) {
			want := make([]string, unique)
			for i := range want {
				want[i] = fmt.Sprintf("src/group-%03d/file-%05d.nutria", i%100, i)
			}
			var fixture strings.Builder
			for i := 0; i < total; i++ {
				fixture.WriteString(want[i%unique])
				fixture.WriteByte('\n')
			}
			for _, impl := range []struct{ name, pkg, init, body string }{
				{"Set", "set", "set.New()", "set.Add(seen, path)"},
				{"DictCheckFirst", "dict", "{}", "if !dict.Get(seen, path, false) { seen[path] = true }"},
				{"DictUpsert", "", "{}", "seen[path] = true"},
			} {
				b.Run(impl.name, func(b *testing.B) {
					root := b.TempDir()
					entry := filepath.Join(root, "main.nutria")
					imports := "io/text"
					if impl.pkg != "" {
						imports += ", collections/" + impl.pkg
					}
					program := fmt.Sprintf(`pkg main
import (%s)
fun Main() {
    let seen = %s
    for path := text.Lines("paths.txt") { %s }
    ret seen
}
`, imports, impl.init, impl.body)
					if err := os.WriteFile(entry, []byte(program), 0600); err != nil {
						b.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(root, "paths.txt"), []byte(fixture.String()), 0600); err != nil {
						b.Fatal(err)
					}
					var m machine
					fn := m.prepare(entry, io.Discard, false)
					run := func() *ordered {
						m.steps = 0
						return m.call(fn, fn.decl.Name.At, nil).(*ordered)
					}
					verify := func(got *ordered) {
						b.Helper()
						if len(got.keys) != unique || len(got.items) != unique {
							b.Fatalf("got %d ordered keys, %d members; want %d", len(got.keys), len(got.items), unique)
						}
						for i, key := range got.keys {
							if key != want[i] {
								b.Fatalf("key %d: got %v, want %s", i, key, want[i])
							}
						}
					}
					verify(run())
					b.ReportAllocs()
					b.ResetTimer()
					var got *ordered
					for i := 0; i < b.N; i++ {
						got = run()
					}
					b.StopTimer()
					b.ReportMetric(float64(m.steps), "steps/op")
					verify(got)
				})
			}
		})
	}
}

func BenchmarkSetExistingMember(b *testing.B) {
	s := newOrdered(true)
	s.put("src/main.nutria", nil)
	m := &machine{}
	at := token.Pos{}
	mod := setModule()
	for _, name := range []string{"Add", "Contains"} {
		b.Run(name, func(b *testing.B) {
			op := mod.native[name]
			args := []any{s, "src/main.nutria"}
			want := name == "Contains"
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.steps = 0
				if op(m, at, args) != want {
					b.Fatal("unexpected membership result")
				}
			}
		})
	}
}
