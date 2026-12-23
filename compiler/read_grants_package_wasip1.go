//go:build wasip1 && nutria_package_wasi

package compiler

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/nutria-lang/nutriac/token"
)

// WASI enforces preopens independently. Walk single components with no-follow
// descriptors to preserve exact-name grants instead of treating the preopen
// as a Nutria grant. A trusted launcher must select a stable data root.
func (m *machine) openGrantedInput(at token.Pos, name string, parts []string, limit int64) io.ReadCloser {
	if m.bundle == nil {
		readDenied(at, "granted WASI reads require a packaged command")
	}
	const dirFlags = syscall.O_RDONLY | syscall.O_DIRECTORY | syscall.O_NOFOLLOW
	parent, err := syscall.Open(m.runtimeDataRoot(), dirFlags, 0)
	if err != nil {
		readDenied(at, "cannot open the WASI data root for granted reads")
	}
	defer func() { _ = syscall.Close(parent) }()
	for _, part := range parts[:len(parts)-1] {
		child, err := syscall.Openat(parent, part, dirFlags, 0)
		if err != nil {
			if errors.Is(err, syscall.ELOOP) || errors.Is(err, syscall.ENOTDIR) {
				readDenied(at, "symbolic links and non-directory parent components are not allowed in granted path %q", name)
			}
			failFile("cannot access", name, err)
		}
		_ = syscall.Close(parent)
		parent = child
	}
	// Reject ordinary special files before open as well as validating the FD.
	// The host must not concurrently swap in blocking device/FIFO entries.
	base := parts[len(parts)-1]
	info, err := os.Lstat(filepath.Join(m.runtimeDataRoot(), filepath.FromSlash(name)))
	if err != nil {
		failFile("cannot access", name, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		readDenied(at, "symbolic links are not allowed in granted path %q", name)
	}
	if !info.Mode().IsRegular() {
		failInput("io_error", "expected a regular file: %q", name)
	}
	fd, err := syscall.Openat(parent, base, syscall.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			readDenied(at, "symbolic links are not allowed in granted path %q", name)
		}
		failFile("cannot open", name, err)
	}
	f := os.NewFile(uintptr(fd), base)
	owned := true
	defer func() {
		if owned {
			_ = f.Close()
		}
	}()
	info, err = f.Stat()
	if err != nil {
		failFile("cannot inspect", name, err)
	}
	if !info.Mode().IsRegular() {
		failInput("io_error", "expected a regular file: %q", name)
	}
	if limit > 0 && info.Size() > limit {
		m.fail(at, "file exceeds %d byte limit: %s", limit, base)
	}
	owned = false
	return f
}
