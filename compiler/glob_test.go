package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestGlobMatching(t *testing.T) {
	for _, tc := range []struct {
		pattern, path string
		want          bool
	}{
		{"docker/*.txt", "docker/a.txt", true},
		{"docker/*.txt", "docker/sub/a.txt", false},
		{"docker/**/*.txt", "docker/a.txt", true},
		{"docker/**/*.txt", "docker/sub/a.txt", true},
		{"docker/**/*.txt", "docker//a.txt", false},
		{"docker/**", "docker", false},
		{"docker/**", "docker/", false},
		{"docker/**", "docker/a/b", true},
		{"**/a.txt", "a.txt", true},
		{"**/a.txt", "sub/a.txt", true},
		{"**/**/a.txt", "sub/a.txt", true},
		{"**", "sub/a\nb.txt", true},
		{"docker/*.txt", "./docker/a.txt", false},
		{"docker/*.txt", "Docker/a.txt", false},
		{"docker/*.txt", "docker/../a.txt", false},
		{"docker/*.txt", "docker/.a.txt", true},
		{"docker/?", "docker/🙂", true},
		{"docker/?", "docker/a/b", false},
		{"a/[abc].txt", "a/b.txt", true},
		{"a/[!a-c].txt", "a/b.txt", false},
		{"a/[^a-c].txt", "a/é.txt", true},
		{"a/[.-0].txt", "a//.txt", false},
		{"a/[.-0].txt", "a/0.txt", true},
		{"a/[-ab].txt", "a/-.txt", true},
		{"a/[]].txt", "a/].txt", true},
		{"a/\\*.txt", "a/*.txt", true},
		{"a/*.txt", "a/back\\slash.txt", true},
		{".//a", ".//a", true},
		{"/a", "a", false},
		{"a//b", "a/b", false},
		{"a", "a\n", false},
	} {
		t.Run(tc.pattern+" "+tc.path, func(t *testing.T) {
			expr, _, why, _ := inspectGlob(tc.pattern)
			if why != "" {
				t.Fatal(why)
			}
			re, err := regexp.Compile(expr)
			if err != nil {
				t.Fatal(err)
			}
			if got := re.MatchString(tc.path); got != tc.want {
				t.Fatalf("match(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
			}
		})
	}
}

func TestGlobCheckAndRecoverablePatterns(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport (glob as g, core/result)\nfun Main() {\n    Println(result.Code(g.TryCompile(\"[\")))\n    Println(g.Match(result.Value(g.TryCompile(\"[abc]?\")), \"cé\"))\n    Println(g.Compile(\"docker/**/*.txt\"))\n}\n")
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "invalid_pattern\ntrue\n<compiled glob>\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
	if diagnostics := Check(path, nil).Diagnostics; len(diagnostics) != 0 {
		t.Fatalf("TryCompile should not produce a check error: %v", diagnostics)
	}
	edit := "pkg main\nimport glob as g\nfun Main() { g.Compile(\"abc**def\") }\n"
	d := Check(path, map[string]string{path: edit}).Diagnostics
	if len(d) != 1 || d[0].Code != token.InvalidGlob || !d[0].Range.Valid() || !strings.Contains(d[0].Message, "entire path segment") {
		t.Fatalf("unexpected diagnostics: %#v", d)
	}
	for _, p := range []string{"[", "[]", "[z-a]", "abc**def", "a/***/b", "a/\\", "a/[a/b]"} {
		if _, _, reason, limit := inspectGlob(p); reason == "" || limit {
			t.Errorf("expected recoverable malformed pattern %q", p)
		}
	}
	for _, expr := range []string{
		fmt.Sprintf("glob.TryCompile(%q)", strings.Repeat("x", globPatternLimit+1)),
		fmt.Sprintf("glob.TryCompile(%q)", strings.Repeat("a?", 1500)),
		"glob.Match(glob.Compile(\"**\"), text.Repeat(\"a\", 65537))",
		"glob.Match(\"*\", \"a\")",
	} {
		p := source(t, t.TempDir(), "main.nutria", "pkg main\nimport (glob, io/text)\nfun Main() { "+expr+" }\n")
		var diag *token.Diagnostic
		if err := Run(p, io.Discard); !errors.As(err, &diag) || diag.At.Line != 3 || diag.Code != token.InvalidGlob {
			t.Errorf("expected fatal glob diagnostic, got %v", err)
		}
	}
}

const globFilterSource = "pkg main\nimport (glob, io/text)\nfun Main() {\n    let rule = glob.Compile(\"docker/**/[abc]*.txt\")\n    for candidate := text.Lines(\"paths.txt\") {\n        if glob.Match(rule, candidate) { Println(candidate) }\n    }\n}\n"

// Build the expected output from the generation categories, not from the glob
// implementation. Comparing the entire output catches dropped or reordered paths.
func globFilterFixture(tb testing.TB) (string, string) {
	tb.Helper()
	dir := tb.TempDir()
	var input, expected strings.Builder
	for i := 0; i < 25000; i++ {
		var line string
		switch i % 5 {
		case 0:
			line = fmt.Sprintf("docker/a%d.txt\n", i)
		case 1:
			line = fmt.Sprintf("docker/nested/b%d café.txt\n", i)
		case 2:
			line = fmt.Sprintf("docker/nested/z%d.txt\n", i)
		case 3:
			line = fmt.Sprintf("src/nested/a%d.txt\n", i)
		case 4:
			line = fmt.Sprintf("docker/nested/c%d.md\n", i)
		}
		input.WriteString(line)
		if i%5 < 2 {
			expected.WriteString(line)
		}
	}
	path := filepath.Join(dir, "main.nutria")
	if err := os.WriteFile(path, []byte(globFilterSource), 0600); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "paths.txt"), []byte(input.String()), 0600); err != nil {
		tb.Fatal(err)
	}
	return path, expected.String()
}

func TestGlobFilter25000PathsUnderDefaultBudget(t *testing.T) {
	path, want := globFilterFixture(t)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != want {
		t.Fatalf("25k path filter: got %d bytes, want %d exact bytes; %v", out.Len(), len(want), err)
	}
}

func BenchmarkGlobFilter25000Paths(b *testing.B) {
	path, want := globFilterFixture(b)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != want {
		b.Fatalf("benchmark fixture mismatch: %v", err)
	}
	b.ReportAllocs()
	b.ReportMetric(25000, "paths/op")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Run(path, io.Discard); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(25000, "paths/op")
}
