package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTrimSpaceAndJoin(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
import (io/text, enc/json)
fun Main() {
    Println(json.Dumps(text.TrimSpace("\t\u00a0retry  later\u2003\r\n")))
    Println(json.Dumps(text.TrimSpace("\u200b")))
    Println(json.Dumps(text.TrimSpace("\t\n ")))
    Println(json.Dumps(text.TrimSpace("")))
    Println(text.Join(["Nut", "ria"], ""))
    Println(json.Dumps(text.Join([], "|")))
    Println(text.Join(["only"], "unused"))
    Println(text.Join(text.Split("a||b|", "|"), "|"))
    Println(text.Join(["café", "tea"], "🌱"))
    Println(Len(text.Join([text.Repeat("a", 524288), text.Repeat("b", 524287)], "|")))
}
`)
	var output bytes.Buffer
	if err := Run(path, &output); err != nil {
		t.Fatal(err)
	}
	const want = "\"retry  later\"\n\"\u200b\"\n\"\"\n\"\"\nNutria\n\"\"\nonly\na||b|\ncafé🌱tea\n1048576\n"
	if output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
}

func TestTrimSpaceAndJoinDiagnostics(t *testing.T) {
	for _, tc := range []struct{ call, code, want string }{
		{`text.TrimSpace()`, token.InvalidTrimSpace, "expected one String"},
		{`text.TrimSpace(false)`, token.InvalidTrimSpace, "got boolean"},
		{`text.Join(["a"])`, token.InvalidJoin, "expected a List and a String separator"},
		{`text.Join("no list", "|")`, token.InvalidJoin, "expected a List"},
		{`text.Join([], 1)`, token.InvalidJoin, "expected a List and a String separator"},
		{`text.Join(["WARN", 42], "|")`, token.InvalidJoin, "index 1 must be a String"},
		{`text.Join([null], "")`, token.InvalidJoin, "index 0 must be a String"},
		{`text.Join([text.Repeat("a", 524288), text.Repeat("b", 524288)], "|")`, token.InvalidJoin, "output exceeds 1 MiB"},
		{`text.Join(["", "", ""], text.Repeat("x", 524289))`, token.InvalidJoin, "output exceeds 1 MiB"},
	} {
		t.Run(tc.call, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    "+tc.call+"\n}\n")
			var diag *token.Diagnostic
			if err := Run(path, io.Discard); !errors.As(err, &diag) || diag.Code != tc.code ||
				diag.At.Line != 4 || !strings.Contains(diag.Message, tc.want) {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}
