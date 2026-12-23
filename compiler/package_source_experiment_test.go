//go:build nutria_package_wasi && !wasip1

package compiler

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func sourceFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, value := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
func TestPackageSnapshotAndParity(t *testing.T) {
	root := sourceFixture(t, map[string]string{
		"main.nutria":          "pkg main\nimport helper\nfun Main() { Println(helper.Value()) }\n",
		"helper/h.nutria":      "pkg helper\nimport leaf\nfun Value() Int { return leaf.Value() + 2 }\n",
		"leaf/l.nutria":        "pkg leaf\nfun Value() Int { return 7 }\n",
		"unused/secret.nutria": "NOT PROGRAM SOURCE", "secret.json": "must not be bundled",
	})
	entry := filepath.Join(root, "main.nutria")
	bundle, err := CapturePackage(entry)
	if err != nil {
		t.Fatal(err)
	}
	if len(bundle.Files) != 3 || bundle.Files["leaf/l.nutria"] == "" || bundle.Files["secret.json"] != "" {
		t.Fatalf("wrong graph %#v", bundle.Files)
	}
	var native, packaged bytes.Buffer
	before, err := MeasureNativePackage(entry, &native, PackageRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(filepath.Join(root, "helper")); err != nil {
		t.Fatal(err)
	}
	after, err := RunPackaged(bundle, &packaged, PackageRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if before != after || native.String() != packaged.String() || packaged.String() != "9\n" {
		t.Fatalf("mismatch %d/%d %q/%q", before, after, native.String(), packaged.String())
	}
}
func TestPackagePreflightRejectsInvalidAndUnreachable(t *testing.T) {
	for _, tc := range []struct{ name, src string }{{"undefined", "pkg main\nfun Main() { Println(zz) }"}, {"missing import", "pkg main\nimport absent\nfun Main() {}"}, {"missing main", "pkg main\nfun F() {}"}} {
		t.Run(tc.name, func(t *testing.T) {
			root := sourceFixture(t, map[string]string{"main.nutria": tc.src})
			if _, err := CapturePackage(filepath.Join(root, "main.nutria")); err == nil {
				t.Fatal("invalid source accepted")
			}
		})
	}
	bundle := PackageSnapshot{Entry: "main.nutria", Files: map[string]string{"main.nutria": "pkg main\nfun Main() {}", "unused/u.nutria": "pkg unused\nfun F() {}"}}
	if err := CheckPackaged(bundle); err == nil {
		t.Fatal("unreachable bundle source accepted")
	}
	delete(bundle.Files, "unused/u.nutria")
	bundle.Files["../outside.nutria"] = "pkg outside"
	if err := CheckPackaged(bundle); err == nil {
		t.Fatal("unsafe path accepted")
	}
}
func TestPackageDataRootAndGrants(t *testing.T) {
	root := sourceFixture(t, map[string]string{"main.nutria": "pkg main\nimport enc/json\nfun Main() { Println(json.Dumps(json.Load(\"input.json\"))) }", "input.json": "{\"data\":7}"})
	entry := filepath.Join(root, "main.nutria")
	bundle, err := CapturePackage(entry)
	if err != nil {
		t.Fatal(err)
	}
	data := sourceFixture(t, map[string]string{"input.json": "{\"data\":7}", "secret.json": "secret"})
	var want, got bytes.Buffer
	before, err := MeasureNativePackage(entry, &want, PackageRunOptions{AllowRead: []string{"input.json"}})
	if err != nil {
		t.Fatal(err)
	}
	after, err := RunPackaged(bundle, &got, PackageRunOptions{DataRoot: data, AllowRead: []string{"input.json"}})
	if err != nil || before != after || want.String() != got.String() {
		t.Fatalf("parity %d/%d %v %q/%q", before, after, err, want.String(), got.String())
	}
	got.Reset()
	_, err = RunPackaged(bundle, &got, PackageRunOptions{DataRoot: data})
	var diag *token.Diagnostic
	if !errors.As(err, &diag) || diag.Code != token.FileReadDenied || got.Len() != 0 {
		t.Fatalf("expected denial, got %v", err)
	}
	if _, err = RunPackaged(bundle, &got, PackageRunOptions{DataRoot: data, AllowRead: []string{"../input.json"}}); err == nil {
		t.Fatal("unsafe grant accepted")
	}
}
func TestPackageExactBudget(t *testing.T) {
	root := sourceFixture(t, map[string]string{"main.nutria": "pkg main\nfun Main() { let sum = 0\n for i := 1..10 { sum += i }\n Println(sum) }"})
	entry := filepath.Join(root, "main.nutria")
	bundle, err := CapturePackage(entry)
	if err != nil {
		t.Fatal(err)
	}
	var want, got bytes.Buffer
	steps, err := MeasureNativePackage(entry, &want, PackageRunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if used, err := RunPackaged(bundle, &got, PackageRunOptions{MaxSteps: steps}); err != nil || used != steps || got.String() != want.String() {
		t.Fatalf("exact budget: %d %v %q", used, err, got.String())
	}
	got.Reset()
	want.Reset()
	n1, e1 := MeasureNativePackage(entry, &want, PackageRunOptions{MaxSteps: steps - 1})
	n2, e2 := RunPackaged(bundle, &got, PackageRunOptions{MaxSteps: steps - 1})
	if e1 == nil || e2 == nil || n1 != n2 || !strings.Contains(e2.Error(), "step limit") {
		t.Fatalf("under budget %d/%d %v/%v", n1, n2, e1, e2)
	}
}

func TestPackagePinnedWorkloads(t *testing.T) {
	cases := []struct {
		name, entry, dataDir, input string
		grants                      []string
		want                        string
	}{
		{"sales", "../examples/sales_report/main.nutria", "../examples/sales_report", "orders.json", []string{"orders.json", "settings.json"}, "{\"orders\":3,\"total_cents\":1999}\n"},
		{"current receipt", "../experiments/package-wasi/worker/main.nutria", "../experiments/package-wasi/data", "current.json", []string{"current.json"}, "ready:human_review\n"},
		{"stale receipt", "../experiments/package-wasi/worker/main.nutria", "../experiments/package-wasi/data", "stale.json", []string{"stale.json"}, "hold:stale_test_evidence\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bundle, err := CapturePackage(tc.entry)
			if err != nil {
				t.Fatal(err)
			}
			contents := make(map[string]string)
			for path, source := range bundle.Files {
				contents[path] = source
			}
			raw, err := os.ReadFile(filepath.Join(tc.dataDir, tc.input))
			if err != nil {
				t.Fatal(err)
			}
			contents[tc.input] = string(raw)
			root := sourceFixture(t, contents)
			var native, packed bytes.Buffer
			opts := PackageRunOptions{Args: []string{tc.input}, DataRoot: root, AllowRead: tc.grants}
			n1, err := MeasureNativePackage(filepath.Join(root, bundle.Entry), &native, opts)
			if err != nil {
				t.Fatal(err)
			}
			n2, err := RunPackaged(bundle, &packed, opts)
			if err != nil {
				t.Fatal(err)
			}
			if native.String() != packed.String() || native.String() != tc.want || n1 != n2 {
				t.Fatalf("parity %d/%d %q/%q", n1, n2, native.String(), packed.String())
			}
			t.Logf("steps=%d", n1)
		})
	}
}
