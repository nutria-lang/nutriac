//go:build !nutria_package_wasi

package compiler

import "github.com/nutria-lang/nutriac/token"

// Empty, inlinable hooks preserve the ordinary loader without retaining any
// packaging machinery in the default build.
type packageSourceState struct{}

func (*machine) bundledInputs(string) ([]sourceFile, bool) { return nil, false }
func (m *machine) packageSource(path string, at token.Pos) string {
	return string(m.boundedRead(path, sourceLimit, at))
}
func (m *machine) packageImport(path string, at token.Pos) string {
	return m.inside(m.root, path, at)
}
func (m *machine) runtimeDataRoot() string { return m.root }

func (*machine) packagedCommand() bool { return false }
