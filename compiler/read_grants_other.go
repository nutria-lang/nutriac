//go:build !darwin && !linux && (!wasip1 || !nutria_package_wasi)

package compiler

import (
	"io"

	"github.com/nutria-lang/nutriac/token"
)

func (m *machine) openGrantedInput(at token.Pos, _ string, _ []string, _ int64) io.ReadCloser {
	readDenied(at, "granted native file reads are supported only on Linux and macOS")
	return nil
}
