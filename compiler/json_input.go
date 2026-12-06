package compiler

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func (m *machine) loadJSONResult(at token.Pos, args []any, name string) inputResult {
	if len(args) != 1 {
		m.fail(at, "%s expects one relative path", name)
	}
	path, ok := args[0].(string)
	if !ok {
		m.fail(at, "%s expects a string path", name)
	}
	parts := m.relativeParts(path, at)
	return captureInput(func() any {
		resolved := m.root
		for _, part := range parts {
			resolved = filepath.Join(resolved, part)
			info, err := os.Lstat(resolved)
			if err != nil {
				failFile("cannot access", path, err)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				next, err := filepath.EvalSymlinks(resolved)
				if err != nil {
					// A dangling/unresolvable symlink has no verified in-root
					// destination, unlike a missing ordinary path component.
					m.fail(at, "cannot verify symbolic link stays inside the program directory: %q", path)
				}
				m.requireInside(m.root, next, path, at)
				resolved = next
			}
		}
		data := m.readJSONFile(at, resolved, path)
		if !utf8.Valid(data) {
			failInput("invalid_json", "JSON must be valid UTF-8")
		}
		return m.decodeJSON(at, data)
	})
}

func failFile(operation, path string, err error) {
	if errors.Is(err, fs.ErrNotExist) {
		failInput("not_found", "file not found: %q", path)
	}
	if errors.Is(err, fs.ErrPermission) {
		failInput("io_error", "%s file %q: permission denied", operation, path)
	}
	failInput("io_error", "%s file %q", operation, path)
}

func (m *machine) readJSONFile(at token.Pos, resolved, path string) []byte {
	// Check before opening as well, so ordinary special files are not opened.
	info, err := os.Stat(resolved)
	if err != nil {
		failFile("cannot access", path, err)
	}
	if !info.Mode().IsRegular() {
		failInput("io_error", "expected a regular file: %q", path)
	}
	if info.Size() > sourceLimit {
		m.fail(at, "file exceeds %d byte limit: %s", sourceLimit, filepath.Base(path))
	}
	f, err := os.Open(resolved)
	if err != nil {
		failFile("cannot open", path, err)
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		failFile("cannot inspect", path, err)
	}
	if !info.Mode().IsRegular() {
		failInput("io_error", "expected a regular file: %q", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, sourceLimit+1))
	if err != nil {
		failFile("cannot read", path, err)
	}
	if len(data) > sourceLimit {
		m.fail(at, "file exceeds %d byte limit: %s", sourceLimit, filepath.Base(path))
	}
	return data
}
