package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const resultImports = "pkg main\nimport (enc/json, core/result)\n"

func TestJSONBatchExample(t *testing.T) {
	var out bytes.Buffer
	err := Run(filepath.Join("..", "examples", "json_batch", "main.nutria"), &out)
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if err != nil || len(lines) != 4 ||
		lines[0] != "first.json ok {\"count\":1}" ||
		!hasMessage(lines[1], "malformed.json invalid_json ") ||
		!hasMessage(lines[2], "missing.json not_found ") ||
		lines[3] != "last.json ok null" {
		t.Fatalf("unexpected output %q, %v", out.String(), err)
	}
}

func hasMessage(line, prefix string) bool {
	return strings.HasPrefix(line, prefix) && len(line) > len(prefix)
}

func TestJSONRecoverableInputs(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"utf8.json": "\xff", "duplicate.json": "{\"a\":1,\"a\":2}", "extra.json": "null true",
		"range.json": "9223372036854775808", "dir/inside.json": "null",
	} {
		source(t, root, name, data)
	}
	path := source(t, root, "main.nutria", resultImports+`fun Main() {
  for p := ["utf8.json", "duplicate.json", "extra.json", "range.json", "dir", "missing/child.json"] {
    let r = json.TryLoad(p)
    Println(result.Ok(r), result.Code(r), Len(result.Error(r)) > 0)
  }
}`)
	var out bytes.Buffer
	err := Run(path, &out)
	want := strings.Repeat("false invalid_json true\n", 4) + "false io_error true\nfalse not_found true\n"
	if err != nil || out.String() != want {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestJSONFatalFailuresStayFatal(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"legacy Load", `json.Load("missing.json")`, "file not found"},
		{"legacy Loads", `json.Loads("null true")`, "unexpected content after the JSON value"},
		{"wrong argument", `json.TryLoad(1)`, "json.TryLoad expects a string path"},
		{"arity", `json.TryLoad()`, "json.TryLoad expects one relative path"},
		{"parent path", `json.TryLoad("../secret.json")`, "must not contain"},
		{"size", `json.TryLoad("large.json")`, "file exceeds 1048576 byte limit"},
		{"nesting", `json.TryLoad("nested.json")`, "JSON nesting limit exceeded"},
		{"execution budget inside decode", `for i := 1..850000 {}; json.TryLoad("many.json")`, "execution step limit exceeded"},
		{"wrong result type", `result.Ok({"ok":true})`, "result.Ok expects a result"},
		{"value on a failure", `result.Value(json.TryLoad("missing.json"))`, "requires a successful result (not_found)"},
		{"code on a success", `result.Code(json.TryLoad("null.json"))`, "requires a failed result"},
		{"error on a success", `result.Error(json.TryLoad("null.json"))`, "requires a failed result"},
		{"result is not JSON data", `json.Dumps(json.TryLoad("null.json"))`, "cannot encode result as JSON"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			switch tc.name {
			case "size":
				source(t, root, "large.json", strings.Repeat(" ", sourceLimit+1))
			case "nesting":
				source(t, root, "nested.json", strings.Repeat("[", 130)+"null"+strings.Repeat("]", 130))
			case "execution budget inside decode":
				source(t, root, "many.json", "["+strings.Repeat("0,", 151000)+"0]")
			default:
				source(t, root, "null.json", "null")
			}
			entry := source(t, root, "main.nutria", resultImports+"fun Main() { "+tc.body+"; Println(\"continued\") }")
			var out bytes.Buffer
			err := Run(entry, &out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want fatal %q", out.String(), err, tc.want)
			}
		})
	}
}

func TestTryLoadVerifiesSymlinkBoundariesBeforeReportingMissing(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	inside := source(t, root, "inside.json", "null")
	links := map[string]string{"local.json": inside, "outside": other, "dangling": filepath.Join(other, "not-present")}
	for name, dest := range links {
		if err := os.Symlink(dest, filepath.Join(root, name)); err != nil {
			t.Skip(err)
		}
	}
	for _, tc := range []struct{ path, diagnostic string }{
		{"local.json", ""}, {"outside/missing.json", "escapes the program directory"},
		{"dangling", "cannot verify symbolic link"},
	} {
		entry := source(t, root, "main.nutria", resultImports+"fun Main() { Println(result.Ok(json.TryLoad(\""+tc.path+"\"))) }")
		var out bytes.Buffer
		err := Run(entry, &out)
		if tc.diagnostic == "" {
			if err != nil || out.String() != "true\n" {
				t.Fatalf("got %q, %v", out.String(), err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.diagnostic) || out.Len() != 0 {
			t.Fatalf("got %q, %v; want fatal %q", out.String(), err, tc.diagnostic)
		}
	}
}
