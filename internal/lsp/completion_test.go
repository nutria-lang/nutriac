package lsp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompletionProtocol(t *testing.T) {
	root := t.TempDir()
	depPath := filepath.Join(root, "reports", "report.nutria")
	mainPath := filepath.Join(root, "main.nutria")
	if err := os.Mkdir(filepath.Dir(depPath), 0700); err != nil {
		t.Fatal(err)
	}
	const saved = "pkg reports\nfun Old() {}\n"
	const mainSaved = "pkg main\nfun Main() {}\n"
	for p, s := range map[string]string{depPath: saved, mainPath: mainSaved} {
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var in, out bytes.Buffer
	send := func(id, method string, params any) {
		t.Helper()
		msg := map[string]any{"method": method, "params": params}
		if id != "" {
			msg["id"] = id
		}
		if err := write(&in, msg); err != nil {
			t.Fatal(err)
		}
	}
	open := func(path, text string) {
		send("", "textDocument/didOpen", map[string]any{"textDocument": document{URI: pathURI(path), Text: text, Version: 1}})
	}
	edit := func(path, text string, version int) {
		send("", "textDocument/didChange", map[string]any{"textDocument": document{URI: pathURI(path), Version: version},
			"contentChanges": []map[string]string{{"text": text}}})
	}
	ask := func(id string, character int) {
		send(id, "textDocument/completion", map[string]any{"textDocument": document{URI: pathURI(mainPath)},
			"position": position{2, character}})
	}
	capabilities := json.RawMessage(`{"textDocument":{"completion":{"completionItem":{"snippetSupport":true}}}}`)
	send("init", "initialize", map[string]any{"rootUri": pathURI(root), "capabilities": capabilities})
	const lead = "fun Main() { Println(\"😀\", reports."
	const header = "\ufeffpkg main\r\nimport reports\r\n"
	start := utf16Length(lead)
	open(mainPath, header+lead+") }\r\n")
	open(depPath, saved)
	ask("saved", start)
	edit(depPath, "pkg reports\nfun Total(amount: Int) {}\nfun Tiny() {}\n", 2)
	ask("dirty", start)
	edit(mainPath, header+lead+"ToZed(1)) }\r\n", 2)
	ask("replace", start+2)
	ask("halfSurrogate", utf16Length("fun Main() { Println(\"")+1)
	edit(depPath, "pkg reports\nfun Total(", 3)
	ask("invalid", start+2)
	send("shutdown", "shutdown", nil)
	send("", "exit", nil)
	if err := Serve(&in, &out); err != nil {
		t.Fatal(err)
	}
	res := formattingResponses(t, &out)
	if !bytes.Contains(res["init"].Result, []byte(`"completionProvider":{"triggerCharacters":["."]}`)) {
		t.Fatalf("missing dot trigger: %s", res["init"].Result)
	}
	get := func(id string) []completionItem {
		t.Helper()
		var list completionList
		if err := json.Unmarshal(res[id].Result, &list); err != nil || list.IsIncomplete {
			t.Fatalf("%s completion list: %+v, %v", id, list, err)
		}
		return list.Items
	}
	emptyRange := span{position{2, start}, position{2, start}}
	if items := get("saved"); len(items) != 1 || items[0].TextEdit != (textEdit{emptyRange, "Old()"}) || items[0].InsertTextFormat != 0 {
		t.Fatalf("saved: %+v", items)
	}
	if items := get("dirty"); len(items) != 2 || items[1] != (completionItem{"Total", 3, "fun Total(amount: Int)", 2, textEdit{emptyRange, "Total($0)"}}) {
		t.Fatalf("dirty: %+v", items)
	}
	replaceRange := span{position{2, start}, position{2, start + len("ToZed")}}
	if items := get("replace"); len(items) != 1 || items[0].TextEdit != (textEdit{replaceRange, "Total"}) || items[0].InsertTextFormat != 0 {
		t.Fatalf("replace: %+v", items)
	}
	for _, id := range []string{"invalid", "halfSurrogate"} {
		if items := get(id); len(items) != 0 {
			t.Errorf("%s: %+v", id, items)
		}
	}
	for p, s := range map[string]string{depPath: saved, mainPath: mainSaved} {
		if got, err := os.ReadFile(p); err != nil || strings.Compare(string(got), s) != 0 {
			t.Errorf("completion changed disk: %q %v", got, err)
		}
	}
}
