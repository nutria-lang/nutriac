package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTextFilterPredicates(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import io/text
fun Main() {
    Println(text.HasAnySuffix("é.yml", [".json", ".yml"]))
    Println(text.HasAnySuffix("é.YML", [".json", ".yml"]))
    Println(text.HasAnySuffix("é", [""]))
    Println(text.HasAnySuffix("", []))
    Println(text.IsBlank(""))
    Println(text.IsBlank("\t\u00a0\u2003\r\n"))
    Println(text.IsBlank("\u200b"))
    Println(text.IsBlank(" café "))
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	if want := "true\nfalse\ntrue\nfalse\ntrue\ntrue\nfalse\nfalse\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
	for _, expr := range []string{
		`text.HasAnySuffix("a", ["a", 3])`, `text.HasAnySuffix("a", "a")`,
		`text.IsBlank(7)`, `text.IsBlank("a", "b")`,
		`text.HasAnySuffix("", [` + strings.Repeat(`"",`, 64) + `""])`,
	} {
		t.Run(expr, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    "+expr+"\n}\n")
			var diag *token.Diagnostic
			if err := Run(path, io.Discard); !errors.As(err, &diag) || diag.Code != token.InvalidTextMatch || diag.At.Line != 4 {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestTextFilterStreams25000Paths(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import io/text
fun Main() {
    let suffixes = [".json", ".yml", ".yaml", ".cfg"]
    for path := text.StdinLines() {
        if text.IsBlank(path) { continue }
        if text.HasSuffix(path, ".txt") {
            Println(path)
        } elseif text.HasAnySuffix(path, suffixes) {
            Println(path)
        }
        if text.Contains(path, "README") {
            Println(path)
        }
    }
}
`)
	input := strings.Repeat("projects/alpha/src/components/nonmatching_source_item.ts\n", 25000) + "\u2003\nprojects/alpha/config.yml\nprojects/beta/README\n"
	var out bytes.Buffer
	if err := RunWithOptions(path, &out, RunOptions{Input: strings.NewReader(input)}); err != nil {
		t.Fatal(err)
	}
	if want := "projects/alpha/config.yml\nprojects/beta/README\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
