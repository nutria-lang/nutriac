//go:build js && wasm

// Command nutria-playground adapts the compiler to the browser's read-only
// example filesystem. Build with GOOS=js GOARCH=wasm.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall/js"

	"github.com/nutria-lang/nutriac/compiler"
	"github.com/nutria-lang/nutriac/token"
)

const entry = "/lesson/main.nutria"

func main() {
	receive := js.Global().Get("receiveNutriaResult")
	if js.Global().Get("nutriaMode").String() == "test" {
		receive.Invoke(testExample())
		return
	}
	var out bytes.Buffer
	if err := compiler.RunWithSource(entry, &out); err != nil {
		r := bad(err)
		var diag *token.Diagnostic
		if errors.As(err, &diag) {
			r["code"], r["source"], r["hint"] = diag.Code, diag.SourceLine, diag.Hint
		}
		receive.Invoke(r)
		return
	}
	receive.Invoke(map[string]any{"ok": true, "output": out.String()})
}

func bad(err error) map[string]any {
	return map[string]any{"ok": false, "error": err.Error()}
}

func testExample() map[string]any {
	var manifest struct {
		Fixtures map[string][]string
		Fatal    []struct{ Name string }
	}
	data, err := os.ReadFile("/lesson/.nutria-tests.json")
	if err == nil {
		if err := json.Unmarshal(data, &manifest); err != nil {
			return bad(fmt.Errorf(".nutria-tests.json: %w", err))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return bad(err)
	}
	plan, err := compiler.DiscoverTests(entry)
	if err != nil {
		return bad(err)
	}
	known := make(map[string]bool)
	for _, name := range plan.Cases {
		known[name] = true
	}
	for name := range manifest.Fixtures {
		if !known[name] {
			return bad(fmt.Errorf("fixtures declared for unknown test %q", name))
		}
	}

	rows := make([]any, 0, len(plan.Cases)+len(manifest.Fatal))
	passed, failed := 0, 0
	for _, name := range plan.Cases {
		paths := make([]any, 0, len(plan.Sources)+len(manifest.Fixtures[name]))
		for _, local := range append(append([]string(nil), plan.Sources...), manifest.Fixtures[name]...) {
			if !filepath.IsLocal(local) || local == "." || filepath.Clean(local) != local || strings.ContainsAny(local, "\\:\x00") {
				return bad(fmt.Errorf("unsafe test file path %q", local))
			}
			paths = append(paths, "/lesson/"+local)
		}
		install := js.Global().Get("installIsolatedTestFiles")
		run := func(input *int64) error {
			if message := install.Invoke(paths).String(); message != "" {
				return errors.New(message)
			}
			return compiler.RunTestInput(entry, name, io.Discard, input)
		}
		status, message := "pass", ""
		if plan.Properties[name] {
			// Reject missing fixtures before claiming a generated counterexample.
			if missing := install.Invoke(paths).String(); missing != "" {
				err = errors.New(missing)
			} else {
				var failure *compiler.PropertyFailure
				failure, err = compiler.CheckIntProperty(compiler.DefaultPropertySeed, nil, func(input int64) error {
					return run(&input)
				})
				if failure != nil {
					err = fmt.Errorf("%w (counterexample: %s, seed: %s)", err, failure.Input, failure.Seed)
				}
			}
		} else {
			err = run(nil)
		}
		if err == nil {
			passed++
		} else {
			failed++
			status, message = "fail", err.Error()
			var diag *token.Diagnostic
			if errors.As(err, &diag) && diag.Code != "" {
				message = diag.Code + " · " + message
			}
		}
		rows = append(rows, map[string]any{"name": name, "status": status, "error": message})
	}
	for _, fixture := range manifest.Fatal {
		rows = append(rows, map[string]any{"name": fixture.Name, "status": "skip", "error": "Process fixtures require the native CLI."})
	}
	return map[string]any{"ok": failed == 0, "rows": rows, "passed": passed, "failed": failed, "skipped": len(manifest.Fatal)}
}
