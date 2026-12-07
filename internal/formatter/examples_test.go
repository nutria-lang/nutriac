package formatter

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/compiler"
	"github.com/nutria-lang/nutriac/lexer"
	"github.com/nutria-lang/nutriac/token"
)

func TestExampleCorpus(t *testing.T) {
	original := filepath.Join("..", "..", "examples")
	formatted := t.TempDir()
	var mains []string
	expected := make(map[string]string)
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
				_, lexemes, err := lexer.ScanLayout(path, out)
				if err != nil {
					return err
				}
				for _, lexeme := range lexemes {
					if lexeme.Kind != lexer.Comment || !strings.HasPrefix(lexeme.Raw, "//") {
						continue
					}
					fields := strings.Fields(strings.TrimPrefix(lexeme.Raw, "//"))
					if len(fields) == 2 && fields[0] == "want-error" {
						expected[path] = fields[1]
					}
				}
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
			beforeErr := compiler.Run(source, &before)
			afterErr := compiler.Run(filepath.Join(formatted, path), &after)
			if code := expected[path]; code != "" {
				var first, second *token.Diagnostic
				if !errors.As(beforeErr, &first) || !errors.As(afterErr, &second) || first.Code != code ||
					second.Code != code || first.Message != second.Message || first.At.Line != second.At.Line {
					t.Fatalf("formatting did not retain expected %s: %v -> %v", code, beforeErr, afterErr)
				}
			} else if beforeErr != nil || afterErr != nil {
				t.Fatalf("unexpected diagnostic: %v -> %v", beforeErr, afterErr)
			}
			if !bytes.Equal(before.Bytes(), after.Bytes()) {
				t.Fatalf("formatting changed output: %q -> %q", before.Bytes(), after.Bytes())
			}
		})
	}
}
