package lexer

import (
	"errors"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRawMultilineString(t *testing.T) {
	for _, tc := range []struct{ name, src, value string }{
		{"indent and escapes", `    """
    C:\logs\new
    {"note": "é🙂"}
      Indented
    """`, "C:\\logs\\new\n{\"note\": \"é🙂\"}\n  Indented"},
		{"empty", "    \"\"\"\n    \"\"\"", ""},
		{"blank at both boundaries", "    \"\"\"\n\n    middle\n    \n    \"\"\"", "\nmiddle\n"},
		{"short blank", "    \"\"\"\n    first\n  \n    last\n    \"\"\"", "first\n\nlast"},
		{"trailing whitespace", "    \"\"\"\n    End  \n     \t\n    \"\"\"", "End  \n \t"},
		{"tabs and spaces matched exactly", " \"\"\"\n\t  one\n\t second\n\t \"\"\"", " one\nsecond"},
		{"inline triple quotes", "    \"\"\"\n    Use \"\"\" in docs.\n    \"\"\"", "Use \"\"\" in docs."},
		{"line endings", "    \"\"\" \r\n    first\r    second\n    \"\"\"", "first\nsecond"},
		{"empty margin", "    \"\"\"\n  first\nsecond\n\"\"\"", "  first\nsecond"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tokens, pieces, err := ScanLayout("main.nutria", tc.src)
			if err != nil || len(tokens) != 2 || len(pieces) != 1 || tokens[0].Kind != token.String || tokens[0].Text != tc.value {
				t.Fatalf("tokens %#v, pieces %#v, err %v; want %q", tokens, pieces, err, tc.value)
			}
			canonical := strings.TrimLeft(strings.ReplaceAll(strings.ReplaceAll(tc.src, "\r\n", "\n"), "\r", "\n"), " \t")
			if pieces[0].Raw != canonical {
				t.Fatalf("raw %q vs %q", pieces[0].Raw, canonical)
			}
		})
	}
}

func TestRawMultilineStringDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		src, msg  string
		line, col int
	}{
		{`"""`, "opening", 1, 1},
		{`"""contents"""`, "opening", 1, 1},
		{"\"\"\"\nno closing delimiter", "unterminated", 1, 1},
		{"\"\"\"\n  too shallow\n    \"\"\"", "indentation", 2, 3},
		{"\"\"\"\n  spaces\n\t\"\"\"", "indentation", 2, 1},
	} {
		t.Run(tc.msg+tc.src, func(t *testing.T) {
			var d *token.Diagnostic
			_, err := Scan("main.nutria", tc.src)
			if !errors.As(err, &d) || d.Code != token.InvalidMultilineString || d.At.Line != tc.line || d.At.Column != tc.col || !d.Range.Valid() || !strings.Contains(d.Message, tc.msg) {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}

func TestRawMultilineStringClosingSuffix(t *testing.T) {
	tokens, err := Scan("main.nutria", "Text(\"\"\"\n  α\n  \"\"\", 2)\n")
	if err != nil {
		t.Fatal(err)
	}
	tok := tokens[2]
	if tok.Kind != token.String || tok.Text != "α" || tok.At.Line != 1 || tok.At.Column != 6 || tok.End.Line != 3 || tok.End.Column != 6 || tokens[3].Kind != "," || tokens[6].Kind != token.NL {
		t.Fatalf("unexpected multiline tokens: %+v", tokens)
	}
}
