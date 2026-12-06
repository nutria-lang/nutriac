package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func source(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestExamples(t *testing.T) {
	cases := map[string]string{
		"hello":        "Hello, Nutria!\n",
		"if_else":      "You are an adult!\n",
		"loop_range":   "1 2 3 4 5 6 7 8 9 10\n",
		"sales_report": "{\"orders\":3,\"total_cents\":1999}\n",
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Run(filepath.Join("..", "examples", name, "main.nutria"), &out); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != want {
				t.Errorf("output %q, want %q", got, want)
			}
		})
	}
}
func TestSemantics(t *testing.T) {
	root := t.TempDir()
	path := source(t, root, "main.nutria", "pkg main\n"+
		"fun Main() {\n"+
		"  x = 10\n  total = 0\n  for x := 5..1..-2 { total = total + x }\n"+
		"  if false && missing { Println(\"unreachable\") }\n"+
		"  Println(x, total, Local())\n"+
		"  for i, item := [\"α\", \"β\"] { Println(i, item) }\n"+
		"  for k, v := {\"b\": 2, \"a\": 1} { Println(k, v) }\n"+
		"  for v := {\"x\", \"y\", \"x\"} { Print(v) }\n"+
		"  Println()\n  Println(\"漢字\"[1], Len(\"漢字\"), 1.5 + 2.5, -9223372036854775808)\n"+
		"}\nfun Local() { x = 1; ret x }\n")
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	want := "10 9 1\n0 α\n1 β\nb 2\na 1\nxy\n字 2 4 -9223372036854775808\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}
func TestDiagnostics(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"malformed", "pkg main\nfun Main( {\n", ":2:11: expected identifier"},
		{"newline", "pkg main\nfun Main() { x = 1 x = 2 }", "expected a newline or semicolon"},
		{"name", "pkg main\nfun Main() { Print(missing) }", ":2:20: undefined name missing"},
		{"boolean", "pkg main\nfun Main() { if 1 { Print(1) } }", "expected boolean"},
		{"bounds", "pkg main\nfun Main() { Print([1][1]) }", "out of bounds"},
		{"missing key", "pkg main\nfun Main() { Print({\"a\": 1}[\"b\"]) }", "missing dictionary key"},
		{"duplicate key", "pkg main\nfun Main() { Print({\"a\": 1, \"a\": 2}) }", "duplicate dictionary key"},
		{"mixed arithmetic", "pkg main\nfun Main() { Print(1 + 2.5) }", "integer and float"},
		{"zero step", "pkg main\nfun Main() { for i := 1..4..0 { Print(i) } }", "range step"},
		{"wrong step", "pkg main\nfun Main() { for i := 4..1..1 { Print(i) } }", "range step"},
		{"overflow", "pkg main\nfun Main() { Print(9223372036854775807 + 1) }", "integer overflow"},
		{"divide zero", "pkg main\nfun Main() { Print(3 / 0) }", "division by zero"},
		{"literal overflow", "pkg main\nfun Main() { Print(9223372036854775808) }", "integer literal is out of range"},
		{"function arity", "pkg main\nfun Main() { f() }\nfun f(x) { ret x }", "expects 1 arguments"},
		{"no entry", "pkg main\nfun other() {}", "exactly one Main"},
		{"bad entry", "pkg main\nfun Main(x) {}", "Main must take no arguments"},
		{"reserved", "pkg main\npub fun Main() {}", "expected fun, found pub"},
		{"unterminated string", "pkg main\nfun Main() { Print(\"test) }", "unterminated string"},
		{"unclosed comment", "pkg main\n/* comment", "unterminated block comment"},
		{"recursion", "pkg main\nfun Main() { Main() }", "call depth limit exceeded"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", tc.body)
			err := Run(path, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}
func TestPackageBoundaries(t *testing.T) {
	tests := []struct {
		name, main string
		files      map[string]string
		want       string
	}{
		{"cycle", "pkg main\nimport helper\nfun Main() {}", map[string]string{
			"helper/lib.nutria": "pkg helper\nimport other\nfun F() {}",
			"other/lib.nutria":  "pkg other\nimport helper\nfun F() {}"}, "import cycle"},
		{"private", "pkg main\nimport helper\nfun Main() { helper.private() }", map[string]string{
			"helper/lib.nutria": "pkg helper\nfun private() {}"}, "not exported"},
		{"duplicate entry", "pkg main\nfun Main() {}", map[string]string{"other.nutria": "pkg main\nfun Main() {}"}, "duplicate function Main"},
		{"mixed package", "pkg main\nfun Main() {}", map[string]string{"other.nutria": "pkg other\nfun F() {}"}, "inconsistent package names"},
		{"escape", "pkg main\nimport \"../elsewhere\" as x\nfun Main() {}", nil, "must not contain"},
		{"file-scoped alias", "pkg main\nimport helper\nfun Main() { F() }", map[string]string{
			"other.nutria": "pkg main\nfun F() { helper.F() }", "helper/lib.nutria": "pkg helper\nfun F() {}"}, "undefined name helper"},
		{"json duplicate", "pkg main\nimport enc/json\nfun Main() { json.Load(\"x.json\") }", map[string]string{"x.json": "{\"a\":1,\"a\":2}"}, "duplicate JSON object key"},
		{"json path", "pkg main\nimport enc/json\nfun Main() { json.Load(\"../x.json\") }", nil, "must not contain"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := source(t, root, "main.nutria", tc.main)
			for name, text := range tc.files {
				source(t, root, name, text)
			}
			err := Run(path, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}
func TestJSONLoadRejectsSymlinkOutsideRoot(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	target := source(t, other, "data.json", "{}")
	if err := os.Symlink(target, filepath.Join(root, "link.json")); err != nil {
		t.Skip(err)
	}
	path := source(t, root, "main.nutria", "pkg main\nimport enc/json\nfun Main() { json.Load(\"link.json\") }")
	if err := Run(path, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "escapes the program directory") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCanonicalPackageDoesNotConsumeNushellFiles(t *testing.T) {
	root := t.TempDir()
	path := source(t, root, "main.nutria", "pkg main\nfun Main() { Println(\"canonical\") }")
	source(t, root, "tool.nu", "def greet [] { echo hello }")
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "canonical\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}
func TestExplicitLegacyEntry(t *testing.T) {
	path := source(t, t.TempDir(), "main.nu", "pkg main\nfun Main() { Println(\"legacy\") }")
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "legacy\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}
