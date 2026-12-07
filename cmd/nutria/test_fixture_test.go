package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWantedDiagnosticRequiresAnInlineComment(t *testing.T) {
	code, line, err := wantedDiagnostic("main.nutria", []byte("pkg main\nfun Main() {\n  Println(\"// want-error N9999\")\n  Println(1) // want-error N3001\n}\n"))
	if err != nil || code != "N3001" || line != 4 {
		t.Fatalf("code=%q line=%d err=%v", code, line, err)
	}
	if _, _, err := wantedDiagnostic("main.nutria", []byte("pkg main\n// want-error N3001\n")); err == nil {
		t.Fatal("accepted marker without a source token on the same line")
	}
}

func TestFixtureCopyIsFreshAndDoesNotFollowLinks(t *testing.T) {
	root := t.TempDir()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data.txt"), []byte("initial"), 0600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		err := withTestFiles(root, []string{"data.txt"}, func(dir string) error {
			data, err := readTestFile(dir, "data.txt")
			if err != nil || string(data) != "initial" {
				t.Fatalf("body=%q err=%v", data, err)
			}
			return os.WriteFile(filepath.Join(dir, "data.txt"), []byte("changed"), 0600)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("data.txt", filepath.Join(root, "linked.txt")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := readTestFile(root, "linked.txt"); err == nil || !strings.Contains(err.Error(), "symbolic links") {
		t.Fatalf("expected symlink refusal, got %v", err)
	}
}
