//go:build nutria_package_wasi

package compiler

import (
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nutria-lang/nutriac/token"
)

// PackageSnapshot is an experimental, source-only artifact input. Paths are
// relative to the package root, never absolute build-machine paths.
type PackageSnapshot struct {
	Entry string            `json:"entry"`
	Files map[string]string `json:"files"`
}

type packageSourceState struct {
	bundle     *PackageSnapshot
	bundleDirs map[string][]sourceFile
	dataRoot   string
}

const virtualPackageRoot = "/__nutria_source"

// CapturePackage uses the real checker and its exact loaded source snapshot,
// not a filesystem walk or a second read of checked files.
func CapturePackage(filename string) (PackageSnapshot, error) {
	checked := Check(filename, nil)
	if len(checked.Diagnostics) != 0 {
		return PackageSnapshot{}, checked.Diagnostics[0]
	}
	root, err := filepath.Abs(filepath.Dir(filename))
	if err != nil {
		return PackageSnapshot{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return PackageSnapshot{}, err
	}
	bundle := PackageSnapshot{Entry: filepath.Base(filename), Files: make(map[string]string, len(checked.Sources))}
	for name, source := range checked.Sources {
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return PackageSnapshot{}, err
		}
		bundle.Files[filepath.ToSlash(rel)] = source
	}
	// Recheck against the immutable virtual graph. In-root symlink import
	// aliases are intentionally unsupported in this experiment: they must
	// not silently fall through to a host directory at runtime.
	if err := CheckPackaged(bundle); err != nil {
		return PackageSnapshot{}, err
	}
	return bundle, nil
}

func (m *machine) initPackage(bundle PackageSnapshot) error {
	if !validBundlePath(bundle.Entry) || filepath.Base(bundle.Entry) != bundle.Entry || !isSource(bundle.Entry) {
		return fmt.Errorf("invalid bundled entry")
	}
	if _, ok := bundle.Files[bundle.Entry]; !ok {
		return fmt.Errorf("bundled entry is missing")
	}
	state := packageSourceState{bundle: &PackageSnapshot{Entry: bundle.Entry, Files: make(map[string]string, len(bundle.Files))}, bundleDirs: make(map[string][]sourceFile)}
	total := 0
	for name, source := range bundle.Files {
		if !validBundlePath(name) || filepath.Ext(name) != filepath.Ext(bundle.Entry) || len(source) > sourceLimit || len(source) > 8*sourceLimit-total {
			return fmt.Errorf("invalid bundled source path or size")
		}
		total += len(source)
		state.bundle.Files[name] = source
		dir := filepath.Join(virtualPackageRoot, filepath.Dir(filepath.FromSlash(name)))
		state.bundleDirs[dir] = append(state.bundleDirs[dir], sourceFile{filepath.Base(name), true})
		if len(state.bundleDirs[dir]) > 128 || len(state.bundleDirs) > 64 {
			return fmt.Errorf("bundled package graph exceeds limits")
		}
	}
	for _, entries := range state.bundleDirs {
		sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	}
	m.packageSourceState = state
	m.root, m.extension = virtualPackageRoot, filepath.Ext(bundle.Entry)
	m.loaded, m.loading = make(map[string]*module), make(map[string]bool)
	m.sources = make(map[string]string, len(bundle.Files))
	return nil
}
func validBundlePath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\\:\x00")
}
func (m *machine) prepareBundle() *function {
	at := token.Pos{File: filepath.Join(m.root, m.bundle.Entry), Line: 1, Column: 1}
	return m.mainEntry(m.load(m.root, at), at)
}
func CheckPackaged(bundle PackageSnapshot) error {
	state := newCheckState(nil)
	m := machine{check: state, out: io.Discard}
	if err := m.initPackage(bundle); err != nil {
		return err
	}
	m.tryCheck(func() { m.prepareBundle() })
	result := finishCheckResult(&m, state)
	if len(result.Diagnostics) > 0 {
		return result.Diagnostics[0]
	}
	if len(result.Sources) != len(bundle.Files) {
		return fmt.Errorf("bundle contains unreachable source")
	}
	return nil
}
func (m *machine) bundledInputs(dir string) ([]sourceFile, bool) {
	if m.bundle == nil {
		return nil, false
	}
	return m.bundleDirs[dir], true
}
func (m *machine) packageSource(path string, at token.Pos) string {
	if m.bundle == nil {
		return string(m.boundedRead(path, sourceLimit, at))
	}
	rel, err := filepath.Rel(m.root, path)
	if err != nil {
		m.fail(at, "invalid virtual source path")
	}
	code, ok := m.bundle.Files[filepath.ToSlash(rel)]
	if !ok {
		m.fail(at, "source is not in the bundle")
	}
	return code
}
func (m *machine) packageImport(path string, at token.Pos) string {
	if m.bundle == nil {
		return m.inside(m.root, path, at)
	}
	m.relativeParts(path, at)
	return filepath.Join(m.root, filepath.FromSlash(path))
}
func (m *machine) runtimeDataRoot() string {
	if m.bundle != nil {
		return m.dataRoot
	}
	return m.root
}

// PackageRunOptions exposes only the capabilities supported by this prototype.
type PackageRunOptions struct {
	Args      []string
	Input     io.Reader
	AllowRead []string
	DataRoot  string
	MaxSteps  int
}

func preparePackageRun(out io.Writer, options PackageRunOptions) (machine, error) {
	m := machine{out: out, input: options.Input, readGrants: make(map[string]struct{})}
	if m.out == nil {
		m.out = io.Discard
	}
	if err := ValidateReadGrants(options.AllowRead); err != nil {
		return m, err
	}
	for _, name := range options.AllowRead {
		m.readGrants[name] = struct{}{}
	}
	if err := checkScriptArgs(options.Args); err != nil {
		return m, err
	}
	m.scriptArgs = append([]string(nil), options.Args...)
	if options.MaxSteps != 0 {
		if options.MaxSteps < 1 || options.MaxSteps > MaxRunSteps {
			return m, fmt.Errorf("invalid step budget")
		}
		m.stepBudgetDelta = options.MaxSteps - DefaultRunSteps
	}
	return m, nil
}

// RunPackaged never consults the host filesystem for source loading. The
// data root is host-selected at launch and read grants default to empty.
func RunPackaged(bundle PackageSnapshot, out io.Writer, options PackageRunOptions) (steps int, err error) {
	m, err := preparePackageRun(out, options)
	if err != nil {
		return 0, err
	}
	if err = m.initPackage(bundle); err != nil {
		return 0, err
	}
	m.dataRoot = options.DataRoot
	if m.dataRoot == "" {
		m.dataRoot = "."
	}
	defer func() { steps = m.steps }()
	defer m.captureDiagnostic(&err)
	entry := m.prepareBundle()
	m.call(entry, entry.decl.Name.At, nil)
	return m.steps, nil
}

// MeasureNativePackage exercises the ordinary source loader with identical
// machine options, for differential benchmark evidence only.
func MeasureNativePackage(filename string, out io.Writer, options PackageRunOptions) (steps int, err error) {
	m, err := preparePackageRun(out, options)
	if err != nil {
		return 0, err
	}
	defer func() { steps = m.steps }()
	defer m.captureDiagnostic(&err)
	entry := m.prepare(filename, out, true)
	m.call(entry, entry.decl.Name.At, nil)
	return m.steps, nil
}

func (m *machine) packagedCommand() bool { return m.bundle != nil }
