package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func jsonItemsScript(t *testing.T, path string) string {
	t.Helper()
	return source(t, t.TempDir(), "main.nutria", `pkg main
import enc/json
fun Main() {
    for result := json.TryStdinItems("`+path+`") {
        match result {
            ok(item) { Println(json.Dumps(item)) }
            err(code, message) { Println(code) }
        }
    }
}
`)
}

func TestJSONStdinItems(t *testing.T) {
	for _, tc := range []struct{ name, path, input, want string }{
		{"root", "[]", `[1,"é🙂",null]`, "1\n\"é🙂\"\nnull\n"},
		{"nested", "runs[].results[]", `{"runs":[{"results":[1,2],"skip":{"results":[3]}},{"anotherKey":true},{"results":[4]}]}`, "1\n2\n4\n"},
		{"no matches", "runs[].results[]", `{"runs":[{"metadata":[]},{"results":[]}]}`, ""},
		{"wrong shape", "runs[].results[]", `{"runs":[{"results":{}}]}`, "invalid_json_shape\n"},
		{"partial", "[]", `[1,2,`, "1\n2\ninvalid_json\n"},
		{"trailing data", "[]", `[1] false`, "1\ninvalid_json\n"},
		{"duplicate skipped", "runs[].results[]", `{"skipped":{"a":1,"a":2},"runs":[]}`, "invalid_json\n"},
		{"duplicate selected", "[]", `[{"a":1,"a":2}]`, "invalid_json\n"},
		{"invalid utf8", "[]", "[\"\xff\"]", "invalid_utf8\n"},
		{"incomplete utf8", "[]", "[\"\xc3", "invalid_utf8\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			input := &singleByteJSONReader{r: strings.NewReader(tc.input)}
			if err := RunWithOptions(jsonItemsScript(t, tc.path), &out, RunOptions{Input: input}); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("got %q; want %q", got, tc.want)
			}
		})
	}
}

type singleByteJSONReader struct{ r io.Reader }

func (r *singleByteJSONReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.r.Read(p)
}

func TestJSONStdinItemLimits(t *testing.T) {
	path := jsonItemsScript(t, "[]")
	for _, tc := range []struct{ input, want string }{
		{"[" + strings.Repeat(" ", jsonStreamByteLimit) + "]", "stdin exceeds 8 MiB"},
		{"[\"" + strings.Repeat("x", sourceLimit+1) + "\"]", "selected item exceeds 1 MiB"},
		{strings.Repeat("[", 131) + strings.Repeat("]", 131), "JSON nesting limit exceeded"},
	} {
		err := RunWithOptions(path, io.Discard, RunOptions{Input: strings.NewReader(tc.input)})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("got %v; want %s", err, tc.want)
		}
	}
	var d *token.Diagnostic
	if err := Run(path, io.Discard); !errors.As(err, &d) || d.Code != token.InvalidStdin {
		t.Fatalf("expected native-only stdin diagnostic; got %v", err)
	}
}

func TestJSONStdinItemReaderExclusive(t *testing.T) {
	for _, body := range []string{
		"text.ReadLine()\n    for v := json.TryStdinItems(\"[]\") { Println(v) }",
		"for _ := json.TryStdinItems(\"[]\") { break }\n    text.ReadLine()",
		"let stream = json.TryStdinItems(\"[]\")\n    for _ := stream { break }\n    for _ := stream { break }",
		"for _ := json.TryStdinItems(\"[]\") { text.ReadLine() }",
	} {
		path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport (enc/json, io/text)\nfun Main() {\n    "+body+"\n}\n")
		var d *token.Diagnostic
		if err := RunWithOptions(path, io.Discard, RunOptions{Input: strings.NewReader("[1]\n[2]")}); !errors.As(err, &d) || d.Code != token.InvalidStdin {
			t.Fatalf("expected exclusive stdin diagnostic; got %v", err)
		}
	}
}

func TestJSONStdinSARIFAboveExistingStringLimit(t *testing.T) {
	var report strings.Builder
	report.WriteString("{\"runs\":[{\"results\":[")
	for i := 0; i < 6000; i++ {
		if i > 0 {
			report.WriteByte(',')
		}
		report.WriteString("{\"ruleId\":\"example\",\"message\":{\"text\":\"")
		report.WriteString(strings.Repeat("text ", 40))
		report.WriteString("\"}}")
	}
	report.WriteString("]},{\"results\":[{\"ruleId\":\"second\"}]}]}")
	if report.Len() <= sourceLimit {
		t.Fatal("generated fixture must exceed the JSON String input limit")
	}
	var out bytes.Buffer
	err := RunWithOptions("../docs/language/examples/sarif_summary/main.nutria", &out, RunOptions{Input: strings.NewReader(report.String())})
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"by_rule\":{\"example\":6000,\"second\":1},\"findings\":6001}\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
