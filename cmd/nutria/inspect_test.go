package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/compiler"
)

type forbiddenInspectInput struct{}

func (forbiddenInspectInput) Read([]byte) (int, error) { panic("inspection consumed stdin") }

func TestInspectEffectsCLI(t *testing.T) {
	path := writeFixture(t, `pkg main
import (io/text, datetime, net/http)
fun Main() {
    Println("do not execute")
    let _ = text.TryCreate("untouched.txt", "no")
    let _ = text.TryLoad("absent.txt")
    let _ = text.ReadLine()
    let _ = http.TryGetJSON("https://invalid.example/")
    let now = datetime.Now()
}
`)
	for _, format := range []string{"text", "json"} {
		var out, errOut bytes.Buffer
		rc := runCLIWithInput([]string{"inspect", "--format=" + format, path}, forbiddenInspectInput{}, &out, &errOut)
		if rc != 0 || errOut.Len() != 0 || strings.Contains(out.String(), "do not execute") || !strings.Contains(out.String(), "stdout.write") || strings.Contains(out.String(), "console.write") {
			t.Fatalf("rc=%d stdout=%s stderr=%s", rc, out.String(), errOut.String())
		}
		if format == "json" {
			var r compiler.EffectReport
			if e := json.Unmarshal(out.Bytes(), &r); e != nil || r.SchemaVersion != 2 || len(r.Entry.Effects) != 6 {
				t.Fatalf("report=%+v err=%v", r, e)
			}
		} else if !strings.Contains(out.String(), "fs.create") || !strings.Contains(out.String(), "stdin.read") {
			t.Fatal(out.String())
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "untouched.txt")); !os.IsNotExist(err) {
		t.Fatalf("unexpected write: %v", err)
	}
}

func TestInspectEffectsCLIInvalid(t *testing.T) {
	path := writeFixture(t, "pkg main\nfun Main(){ missing() }")
	var out, errOut bytes.Buffer
	if rc := runCLI([]string{"inspect", "--format=json", path}, &out, &errOut); rc != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "N2001") {
		t.Fatalf("rc=%d out=%s err=%s", rc, out.String(), errOut.String())
	}
}

func TestInspectCLIUsage(t *testing.T) {
	path := writeFixture(t, "pkg main\nfun Main() {}")
	for _, args := range [][]string{{"inspect"}, {"inspect", "effects", path}, {"inspect", "--allow-read=secret", path}, {"inspect", "--format=xml", path}} {
		var out, errOut bytes.Buffer
		if rc := runCLI(args, &out, &errOut); rc != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "usage: nutria inspect [") {
			t.Fatalf("%v: rc=%d out=%q err=%q", args, rc, out.String(), errOut.String())
		}
	}
	var out, errOut bytes.Buffer
	if rc := runCLI([]string{"inspect", "--help"}, &out, &errOut); rc != 0 || errOut.Len() != 0 || !strings.Contains(out.String(), "nutria inspect [OPTIONS]") {
		t.Fatalf("help: rc=%d out=%q err=%q", rc, out.String(), errOut.String())
	}
}

func TestInspectEntryOnlyCLI(t *testing.T) {
	path := writeFixture(t, `pkg main
fun Main(){ Other() }
fun Other(){ Println("never execute") }
fun Unused(){ Println("unused") }
`)
	var a, b, e bytes.Buffer
	if rc := runCLIWithInput([]string{"inspect", "--format=json", path}, forbiddenInspectInput{}, &a, &e); rc != 0 {
		t.Fatal(rc, e.String())
	}
	if rc := runCLIWithInput([]string{"inspect", "--entry-only", "--format=json", path}, forbiddenInspectInput{}, &b, &e); rc != 0 {
		t.Fatal(rc, e.String())
	}
	var full, entry compiler.EffectReport
	if json.Unmarshal(a.Bytes(), &full) != nil || json.Unmarshal(b.Bytes(), &entry) != nil {
		t.Fatal(a.String(), b.String())
	}
	f, _ := json.Marshal(full.Entry)
	g, _ := json.Marshal(entry.Entry)
	if !bytes.Equal(f, g) || len(entry.Functions) != 0 || !entry.EntryOnly || full.EntryOnly || len(b.Bytes()) >= len(a.Bytes()) {
		t.Fatal(a.String(), b.String())
	}
	b.Reset()
	if rc := runCLI([]string{"inspect", "--entry-only", path}, &b, &e); rc != 0 || strings.Contains(b.String(), "Functions and methods:") || !strings.Contains(b.String(), "stdout.write") {
		t.Fatal(rc, b.String(), e.String())
	}
	b.Reset()
	if rc := runCLI([]string{"doc", "--entry-only"}, &b, &e); rc != 2 {
		t.Fatal(rc, b.String(), e.String())
	}
}
