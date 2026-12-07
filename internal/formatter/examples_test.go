package formatter

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/nutria-lang/nutriac/compiler"
)

func TestExampleCorpus(t *testing.T) {
	original := filepath.Join("..", "..", "examples")
	formatted := t.TempDir()
	var mains []string
	err := fs.WalkDir(os.DirFS(original), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(formatted, path)
		if entry.IsDir() {
			return os.MkdirAll(dst, 0755)
		}
		data, err := os.ReadFile(filepath.Join(original, path))
		if err != nil {
			return err
		}
		if filepath.Ext(path) == ".nutria" {
			out, err := Format(path, string(data))
			if err != nil {
				return err
			}
			twice, err := Format(path, out)
			if err != nil || out != twice {
				t.Fatalf("%s: second format differs or failed: %v", path, err)
			}
			data = []byte(out)
			if filepath.Base(path) == "main.nutria" {
				mains = append(mains, path)
			}
		}
		return os.WriteFile(dst, data, 0600)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(mains) == 0 {
		t.Fatal("example corpus is empty")
	}
	for _, path := range mains {
		t.Run(path, func(t *testing.T) {
			var before, after bytes.Buffer
			// Use absolute paths because the runtime resolves a package from its
			// entry point; keep the original files and their adjacent input data.
			source, err := filepath.Abs(filepath.Join(original, path))
			if err != nil {
				t.Fatal(err)
			}
			if err := compiler.Run(source, &before); err != nil {
				t.Fatal(err)
			}
			if err := compiler.Run(filepath.Join(formatted, path), &after); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before.Bytes(), after.Bytes()) {
				t.Fatalf("formatting changed output: %q -> %q", before.Bytes(), after.Bytes())
			}
		})
	}
}
