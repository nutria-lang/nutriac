package compiler

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTextFormatScalarsAndPrecision(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import (io/text, strconv)

fun Main() {
    Println(text.Format("{}: {} findings", "HIGH", 12))
    Println(text.Format("{{{}}}", "value"))
    Println(text.Format("{} {} {} {}", null, true, -9223372036854775808, 9.0))
    Println(text.Format("{:.1f} {:.1f} {:.2f}", 1.25, 1.75, 2.675))
    Println(text.Format("{:.1f} {:.1f} {:.1f}", -1.25, -0.04, strconv.ParseFloat("-0")))
    Println(text.Format("{:.0f} {:.0f} {:.16f}", 2.5, 3.5, 0.5))
    Println(text.Format("{:.1f}", 9.84))
    Println(text.Format("no substitutions"))
    Println(Len(text.Format("{}", text.Repeat("x", 1048576))))
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	const want = "HIGH: 12 findings\n{value}\nnull true -9223372036854775808 9\n1.2 1.8 2.67\n-1.2 -0.0 -0.0\n2 4 0.5000000000000000\n9.8\nno substitutions\n1048576\n"
	if got := out.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestTextFormatPreservesLiteralAndLoadedWhitespace(t *testing.T) {
	root := t.TempDir()
	const template = "# Heading\n\n    code\nInline `tick`  \nValue: {}"
	const want = "# Heading\n\n    code\nInline `tick`  \nValue: {{raw}}\nsecond"
	const loadedWant = "# Heading\r\n\r\n    code\r\nInline `tick`  \r\nValue: {{raw}}\nsecond"
	if err := os.WriteFile(filepath.Join(root, "report.md"), []byte(strings.ReplaceAll(template, "\n", "\r\n")), 0600); err != nil {
		t.Fatal(err)
	}
	path := source(t, root, "main.nutria", `pkg main
import io/text
fun Main() {
    let value = "{{raw}}\nsecond"
    Print(text.Format("# Heading\n\n    code\nInline \x60tick\x60  \nValue: {}", value))
    Print("|")
    Print(text.Format(text.Load("report.md"), value))
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != want+"|"+loadedWant {
		t.Fatalf("got %q, want %q", got, want+"|"+loadedWant)
	}
}

func TestTextFormatLiteralDiagnosticStopsBeforeExecution(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import io/text as tx
fun Main() {
    Println("no output")
    tx.Format("é🙂\n}")
    tx.Format("{}: {} findings", "HIGH")
    tx.Format("{:.17f}", 0.0)
}
`)
	diags := Check(path, nil).Diagnostics
	if len(diags) != 3 {
		t.Fatalf("want 3 literal diagnostics, got %v", diags)
	}
	for i, want := range []string{"unmatched '}' at template byte 8", "needs 2 value(s), got 1", "precision must be 0 through 16"} {
		d := diags[i]
		if d.Code != token.InvalidTextFormat || d.At.Line != i+5 || d.At.Column != 15 || !d.Range.Valid() || !strings.Contains(d.Message, want) {
			t.Fatalf("unexpected diagnostic: %+v", d)
		}
	}
	var out bytes.Buffer
	var d *token.Diagnostic
	if err := Run(path, &out); !errors.As(err, &d) || d.Code != token.InvalidTextFormat || out.Len() != 0 {
		t.Fatalf("got diagnostic %v, output %q", err, out.String())
	}
}

func TestTextFormatDynamicAndTypeDiagnostics(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{`let malformed = "é🙂\n}"; text.Format(malformed)`, "unmatched '}' at template byte 8"},
		{`let missing = "{} {}"; text.Format(missing, 1)`, "needs 2 value(s), got 1"},
		{`let extra = "plain"; text.Format(extra, 1)`, "needs 0 value(s), got 1"},
		{`text.Format("{}", ["item"])`, "value 1 must be a scalar, got list"},
		{`text.Format("{:.1f}", 9)`, "value 1 for fixed precision must be a Float, got integer"},
		{`text.Format("{:.f}", 1.0)`, "expected '{}' or '{:.Nf}'"},
		{`text.Format("{0}", 1)`, "expected '{}' or '{:.Nf}'"},
		{`text.Format("{}!", text.Repeat("x",1048576))`, "output exceeds 1 MiB"},
		{`text.Format()`, "expected a String template"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    "+tc.body+"\n}\n")
			var d *token.Diagnostic
			if err := Run(path, io.Discard); !errors.As(err, &d) || d.Code != token.InvalidTextFormat || d.At.Line != 4 || !strings.Contains(d.Message, tc.want) {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestTextFormatUnrelatedPackage(t *testing.T) {
	root := t.TempDir()
	source(t, root, "helper/format.nutria", `pkg helper
fun Format(value) { ret value }
`)
	path := source(t, root, "main.nutria", `pkg main
import helper as text
fun Main() { Print(text.Format("{")) }
`)
	if d := Check(path, nil).Diagnostics; len(d) != 0 {
		t.Fatalf("unrelated Format was checked: %v", d)
	}
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "{" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

var formatBenchSink string

func BenchmarkTextFormat(b *testing.B) {
	for _, tc := range []struct {
		name, template string
		values         []any
	}{
		{"unchanged", "already rendered", nil},
		{"report-row", "{}: {:.1f}", []any{"HIGH", 9.84}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			m := machine{}
			for i := 0; i < b.N; i++ {
				m.steps = 0
				formatBenchSink = m.renderTextFormat(token.Pos{}, tc.template, tc.values)
			}
		})
	}
}
