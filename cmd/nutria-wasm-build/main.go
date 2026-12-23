//go:build nutria_package_wasi

// Experimental package builder, deliberately outside cmd/nutria.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/nutria-lang/nutriac/compiler"
)

//go:embed runner.go.txt
var runner []byte

func main() {
	if err := build(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func build() error {
	flags := flag.NewFlagSet("nutria-wasm-build", flag.ContinueOnError)
	output := flags.String("o", "", "output .wasm file (must not exist)")
	target := flags.String("target", "wasm32-wasip1", "experimental target")
	repo := flags.String("repo", ".", "Nutria experimental checkout")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 1 || !strings.HasSuffix(*output, ".wasm") || *target != "wasm32-wasip1" {
		return fmt.Errorf("usage: nutria-wasm-build [-repo checkout] [-target wasm32-wasip1] -o OUTPUT.wasm ENTRY.nutria|DIRECTORY")
	}
	if runtime.Version() != "go1.27.4" {
		return fmt.Errorf("prototype requires pinned Go 1.27.4")
	}
	entry := flags.Arg(0)
	if info, err := os.Stat(entry); err == nil && info.IsDir() {
		entry = filepath.Join(entry, "main.nutria")
	}
	bundle, err := compiler.CapturePackage(entry)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(bundle)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(*repo)
	if err != nil {
		return err
	}
	outfile, err := filepath.Abs(*output)
	if err != nil {
		return err
	}
	if _, err = os.Lstat(outfile); !os.IsNotExist(err) {
		return fmt.Errorf("output file must not already exist")
	}
	work, err := os.MkdirTemp("", "nutria-package-wasi-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	if err = os.WriteFile(filepath.Join(work, "main.go"), runner, 0600); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(work, "bundle.json"), payload, 0600); err != nil {
		return err
	}
	// Use the native CLI's exact policy decoder and diagnostic renderer.
	for _, name := range []string{"capabilities.go", "diagnostic.go"} {
		data, err := os.ReadFile(filepath.Join(root, "cmd/nutria", name))
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(work, name), data, 0600); err != nil {
			return err
		}
	}
	dest, err := os.CreateTemp(filepath.Dir(outfile), ".nutria-wasm-*")
	if err != nil {
		return err
	}
	temporary := dest.Name()
	defer os.Remove(temporary)
	if err = dest.Close(); err != nil {
		return err
	}
	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	cmd := exec.Command(goBin, "build", "-tags=nutria_package_wasi", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", temporary, filepath.Join(work, "main.go"), filepath.Join(work, "capabilities.go"), filepath.Join(work, "diagnostic.go"))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0", "GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off", "GOFLAGS=", "GOEXPERIMENT=", "GOPROXY=off")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("WASI build: %w", err)
	}
	// Publish atomically without overwriting an existing artifact.
	if err = os.Link(temporary, outfile); err != nil {
		return fmt.Errorf("publish artifact: %w", err)
	}
	return nil
}
