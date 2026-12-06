package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestDefinitionProtocolUsesCurrentBuffers(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "my report")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "main.nutria")
	target := filepath.Join(dir, "report.nutria")
	mainURI, targetURI := pathURI(entry), pathURI(target)
	savedMain := "pkg main\nfun Main() { Println(1 / 0) }\n"
	main := "pkg main\nimport \"my report\" as r\nfun Main() { Println(\"😀\", r.Make()); Println(1 / 0) }\n"
	saved := "pkg report\nfun Make() { ret 0 }\n"
	moved := "pkg report\r\n\r\n\r\nfun Make(n: Int, label, _: List) { ret 0 }\r\n"
	for path, src := range map[string]string{entry: savedMain, target: saved} {
		if err := os.WriteFile(path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pos := position{2, utf16Length(`fun Main() { Println("😀", r.`) + 2}
	var in, out bytes.Buffer
	send := func(id any, method string, params any) {
		t.Helper()
		req := map[string]any{"method": method, "params": params}
		if id != nil {
			req["id"] = id
		}
		if err := write(&in, req); err != nil {
			t.Fatal(err)
		}
	}
	ask := func(id any, uri string, p position) {
		send(id, "textDocument/definition", map[string]any{"textDocument": document{URI: uri}, "position": p})
	}
	hover := func(id string) {
		send(id, "textDocument/hover", map[string]any{"textDocument": document{URI: mainURI}, "position": pos})
	}
	edit := func(v int, src string) {
		send(nil, "textDocument/didChange", map[string]any{"textDocument": document{URI: targetURI, Version: v},
			"contentChanges": []map[string]string{{"text": src}}})
	}
	send("init", "initialize", map[string]any{"rootUri": pathURI(root)})
	send(nil, "textDocument/didOpen", map[string]any{"textDocument": document{URI: mainURI, Text: main, Version: 1}})
	send(nil, "textDocument/didOpen", map[string]any{"textDocument": document{URI: targetURI, Text: saved, Version: 1}})
	ask(1, mainURI, pos)
	hover("saved")
	edit(2, moved)
	ask(2, mainURI, pos)
	hover("unsaved")
	ask(3, mainURI, position{2, 1000})
	ask(4, pathURI(filepath.Join(t.TempDir(), "main.nutria")), pos)
	edit(3, "pkg report\nfun Make(")
	ask(5, mainURI, pos)
	hover("invalid")
	edit(4, moved)
	ask(6, mainURI, pos)
	send(7, "shutdown", nil)
	send(nil, "exit", nil)
	if err := Serve(&in, &out); err != nil {
		t.Fatal(err)
	}

	reader := bufio.NewReader(&out)
	responses := map[string]json.RawMessage{}
	for reader.Buffered() > 0 || out.Len() > 0 {
		var length int
		header, err := reader.ReadString('\n')
		if err != nil || !strings.HasPrefix(header, "Content-Length: ") {
			t.Fatalf("protocol header %q, %v", header, err)
		}
		length, err = parseLength(header)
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
		var m struct {
			ID     json.RawMessage
			Result json.RawMessage
		}
		if err := json.Unmarshal(payload, &m); err != nil {
			t.Fatal(err)
		}
		responses[string(m.ID)] = m.Result
	}
	if !bytes.Contains(responses[`"init"`], []byte(`"definitionProvider":true`)) {
		t.Fatalf("definition capability missing: %s", responses[`"init"`])
	}
	for id, line := range map[string]int{"1": 1, "2": 3, "6": 3} {
		var got location
		want := location{targetURI, span{position{line, 4}, position{line, 8}}}
		if err := json.Unmarshal(responses[id], &got); err != nil || got != want {
			t.Errorf("response %s: %+v, want %+v, err %v", id, got, want, err)
		}
	}
	for _, id := range []string{"3", "4", "5"} {
		if string(responses[id]) != "null" {
			t.Errorf("response %s should not jump: %s", id, responses[id])
		}
	}
	if !bytes.Contains(responses[`"init"`], []byte(`"hoverProvider":true`)) {
		t.Fatalf("hover capability missing: %s", responses[`"init"`])
	}
	for id, signature := range map[string]string{
		`"saved"`: "fun Make()", `"unsaved"`: "fun Make(n: Int, label, _: List)",
	} {
		var got hoverInfo
		want := hoverInfo{markupContent{"plaintext", signature}, span{position{2, pos.Character - 2}, position{2, pos.Character + 2}}}
		if err := json.Unmarshal(responses[id], &got); err != nil || got != want {
			t.Errorf("hover %s: %+v, want %+v, err %v", id, got, want, err)
		}
	}
	if got := string(responses[`"invalid"`]); got != "null" {
		t.Errorf("hover used stale signature: %s", got)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != saved {
		t.Fatal("LSP changed the saved source")
	}
}

func parseLength(header string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(header, "Content-Length: ")))
}

func TestSourcePoint(t *testing.T) {
	const src = "\ufeffé😀z\r\nx"
	for p, want := range map[position]token.Point{
		{0, 1}: {Line: 1, Column: 1}, {0, 2}: {Line: 1, Column: 2},
		{0, 4}: {Line: 1, Column: 3}, {1, 0}: {Line: 2, Column: 1},
	} {
		if got, ok := sourcePoint(src, p); !ok || got != want {
			t.Errorf("%+v: %+v %t want %+v", p, got, ok, want)
		}
	}
	for _, p := range []position{{0, 0}, {0, 3}, {0, 6}, {2, 0}, {-1, 1}} {
		if _, ok := sourcePoint(src, p); ok {
			t.Errorf("accepted out-of-range or half-surrogate position %+v", p)
		}
	}
}
