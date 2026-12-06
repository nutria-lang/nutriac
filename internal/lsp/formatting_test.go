package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/internal/formatter"
)

func TestFormattingProtocolUsesLatestOpenBuffer(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.nutria")
	uri := pathURI(path)
	const saved = "pkg main\nfun Main() { Println(0) }\n"
	raw := "\ufeffpkg main\r\nimport \"no such package\" as absent\r\nfun Main(){Println(unknown,1/0,\"😀\")}"
	want := "\ufeffpkg main\r\nimport \"no such package\" as absent\r\nfun Main() { Println(unknown, 1 / 0, \"😀\") }"
	if err := os.WriteFile(path, []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	var in, out bytes.Buffer
	send := func(id, method string, params any) {
		t.Helper()
		req := map[string]any{"method": method, "params": params}
		if id != "" {
			req["id"] = id
		}
		if err := write(&in, req); err != nil {
			t.Fatal(err)
		}
	}
	params := map[string]any{"textDocument": document{URI: uri},
		"options": map[string]any{"tabSize": 2, "insertSpaces": false, "insertFinalNewline": true}}
	ask := func(id string) {
		send(id, "textDocument/formatting", params)
	}
	edit := func(version int, text string) {
		send("", "textDocument/didChange", map[string]any{"textDocument": document{URI: uri, Version: version},
			"contentChanges": []map[string]string{{"text": text}}})
	}
	send("init", "initialize", map[string]any{"rootUri": pathURI(root)})
	ask("unopened")
	send("", "textDocument/didOpen", map[string]any{"textDocument": document{URI: uri, Text: saved, Version: 1}})
	edit(2, raw)
	ask("dirty")
	edit(3, "pkg main\nfun Main(){Println(1\n}")
	edit(2, raw) // A stale edit must not hide the current syntax error.
	ask("invalid")
	edit(4, want)
	ask("unchanged")
	send("range", "textDocument/rangeFormatting", params)
	send("", "textDocument/didClose", params)
	ask("closed")
	send("quit", "shutdown", nil)
	send("", "exit", nil)
	if err := Serve(&in, &out); err != nil {
		t.Fatal(err)
	}

	msgs := formattingResponses(t, &out)
	if cap := msgs["init"].Result; !bytes.Contains(cap, []byte(`"documentFormattingProvider":true`)) ||
		bytes.Contains(cap, []byte(`"documentRangeFormattingProvider"`)) {
		t.Fatalf("unexpected formatting capabilities: %s", cap)
	}
	var edits []textEdit
	if err := json.Unmarshal(msgs["dirty"].Result, &edits); err != nil || len(edits) != 1 {
		t.Fatalf("dirty buffer edits: %+v (%v), %s", edits, err, msgs["dirty"].Result)
	}
	// The last line has a supplementary-plane character. Its UTF-16 width is two.
	const lastLineUnits = 37
	if edits[0] != (textEdit{Range: span{End: position{2, lastLineUnits}}, NewText: want}) {
		t.Errorf("unexpected edit: %+v", edits[0])
	}
	if got := string(msgs["unchanged"].Result); got != "[]" {
		t.Errorf("already formatted: got %s, want no edits", got)
	}
	for id, code := range map[string]int{"unopened": -32803, "closed": -32803, "invalid": -32803, "range": -32601} {
		m := msgs[id]
		if m.Error.Code != code || len(m.Result) != 0 {
			t.Errorf("%s: got %+v, want code %d and no edits", id, m, code)
		}
	}
	if got := msgs["invalid"].Error.Message; !strings.Contains(got, "line 2") || !strings.Contains(got, "expected ')'") {
		t.Errorf("missing precise syntax error: %q", got)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != saved {
		t.Fatalf("formatter changed disk: %q, %v", got, err)
	}
}

type formattingResponse struct {
	ID     string
	Result json.RawMessage
	Error  struct {
		Code    int
		Message string
	}
}

func formattingResponses(t *testing.T, out *bytes.Buffer) map[string]formattingResponse {
	t.Helper()
	reader := bufio.NewReader(out)
	responses := map[string]formattingResponse{}
	for reader.Buffered() > 0 || out.Len() > 0 {
		header, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(header, "Content-Length: ") {
			t.Fatalf("protocol header %q, %v", header, err)
		}
		length, err := parseLength(header)
		if err != nil {
			t.Fatal(err)
		}
		if line, _ := reader.ReadString('\n'); line != "\r\n" {
			t.Fatalf("protocol separator: %q", line)
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(reader, payload); err != nil {
			t.Fatal(err)
		}
		var m formattingResponse
		if err := json.Unmarshal(payload, &m); err != nil {
			t.Fatal(err)
		}
		responses[m.ID] = m
	}
	return responses
}

func TestFormattingBounds(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "main.nutria")
	params, err := json.Marshal(map[string]any{"textDocument": document{URI: pathURI(path)}})
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []document{
		{overLimit: true},
		{Text: strings.Repeat(" ", formatter.MaxSourceBytes+1)},
	} {
		var out bytes.Buffer
		s := server{out: &out, ready: true, roots: []string{root}, docs: map[string]document{path: doc}}
		if err := s.formatting(request{ID: json.RawMessage(`"a"`), Params: params}); err != nil {
			t.Fatal(err)
		}
		m := formattingResponses(t, &out)["a"]
		if m.Error.Code != -32803 || !strings.Contains(m.Error.Message, "limit") || len(m.Result) != 0 {
			t.Errorf("expected a size error with no edits: %+v", m)
		}
	}
}

func TestDocumentEnd(t *testing.T) {
	for src, want := range map[string]position{
		"": {}, "😀": {0, 2}, "\ufeffx": {0, 2}, "one\r\ntwo\r😀x": {2, 3}, "one\n\n": {2, 0},
	} {
		if got := documentEnd(src); got != want {
			t.Errorf("documentEnd(%q) = %+v, want %+v", src, got, want)
		}
	}
}
