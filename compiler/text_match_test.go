package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTextPredicates(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import io/text
fun Main() {
    Println(text.HasPrefix("WARN|timeout", "WARN|"))
    Println(text.HasPrefix("INFO|WARN", "WARN"))
    Println(text.HasSuffix("report.json", ".json"))
    Println(text.HasSuffix("report.json", ".JSON"))
    Println(text.Contains("café🙂", "fé🙂"))
    Println(text.Contains("café", "cafe\u0301"))
    Println(text.Contains("abc", "a.c"))
    Println(text.HasPrefix("", ""))
    Println(text.HasSuffix("x", ""))
    Println(text.Contains("", ""))
    Println(text.HasPrefix("", "a"))
    Println(text.HasSuffix("a", "aa"))
    Println(text.Contains("ab", "abc"))
    Println(text.Contains("same", "same"))
}
`)
	var stdout bytes.Buffer
	if err := Run(path, &stdout); err != nil {
		t.Fatal(err)
	}
	const want = "true\nfalse\ntrue\nfalse\ntrue\nfalse\nfalse\ntrue\ntrue\ntrue\nfalse\nfalse\nfalse\ntrue\n"
	if stdout.String() != want {
		t.Fatalf("got %q, want %q", stdout.String(), want)
	}
}

func TestTextPredicateDiagnostics(t *testing.T) {
	for _, name := range []string{"HasPrefix", "HasSuffix", "Contains"} {
		for _, args := range []string{`"only one"`, `1, "x"`, `"x", false`, `"x", "y", "z"`} {
			t.Run(name+"("+args+")", func(t *testing.T) {
				path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    text."+name+"("+args+")\n}\n")
				var diag *token.Diagnostic
				if err := Run(path, io.Discard); !errors.As(err, &diag) || diag.Code != token.InvalidTextMatch || diag.At.Line != 4 ||
					!strings.HasPrefix(diag.Message, "text."+name+": expected two Strings") {
					t.Fatalf("unexpected diagnostic: %v", err)
				}
			})
		}
	}
}
