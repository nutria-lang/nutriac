package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvironmentCLI(t *testing.T) {
	t.Setenv("NUTRIA_FIXTURE_MODE", "warn")
	t.Setenv("NUTRIA_FIXTURE_EMPTY", "")
	t.Setenv("NUTRIA_FIXTURE_ABSENT", "")
	if err := os.Unsetenv("NUTRIA_FIXTURE_ABSENT"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NUTRIA_FIXTURE_SECRET", "not-granted-marker")
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.nutria")
	if err := os.WriteFile(entry, []byte(`pkg main
import (os/env, os/cli)

fun show(name) {
    match env.Lookup(name) {
        ok(value) { Println("set:" + value) }
        err(code, _) { Println(code) }
    }
}

fun Main() {
    for name := cli.Args() { show(name) }
}

test "host environment denied" { show("NUTRIA_FIXTURE_MODE") }
`), 0600); err != nil {
		t.Fatal(err)
	}
	grants := []string{"--allow-env=NUTRIA_FIXTURE_MODE", "--allow-env=NUTRIA_FIXTURE_EMPTY", "--allow-env=NUTRIA_FIXTURE_ABSENT"}
	for _, tc := range []struct {
		name               string
		argv               []string
		exit               int
		output, diagnostic string
	}{
		{"snapshot", append(grants, entry, "NUTRIA_FIXTURE_MODE", "NUTRIA_FIXTURE_EMPTY", "NUTRIA_FIXTURE_ABSENT"), 0, "set:warn\nset:\nnot_found\n", ""},
		{"not granted", []string{entry, "NUTRIA_FIXTURE_SECRET"}, 1, "", "main.nutria:5:"},
		{"invalid name", []string{entry, "bad=value"}, 1, "", "portable String variable name"},
		{"grant is not a value", []string{"--allow-env=KEY=not-granted-marker", entry}, 2, "", "portable variable name"},
		{"no wildcard", []string{"--allow-env=*", entry}, 2, "", "portable variable name"},
		{"after entry is script argument", []string{entry, "--allow-env=NUTRIA_FIXTURE_MODE"}, 1, "", "portable String variable name"},
		{"check", []string{"--check", "--allow-env=NUTRIA_FIXTURE_MODE", entry}, 2, "", "native script runs"},
		{"repl flag", []string{"--repl", "--allow-env=NUTRIA_FIXTURE_MODE"}, 2, "", "native script runs"},
		{"test fixture", []string{"--test-fixture", "--allow-env=NUTRIA_FIXTURE_MODE", entry}, 2, "", "native script runs"},
		{"test cannot read host", []string{"test", entry}, 1, "", "N3015"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, err bytes.Buffer
			status := runCLIWithInput(tc.argv, strings.NewReader(""), &out, &err)
			if status != tc.exit || (tc.name != "test cannot read host" && out.String() != tc.output) ||
				!strings.Contains(out.String()+err.String(), tc.diagnostic) ||
				strings.Contains(out.String()+err.String(), "not-granted-marker") {
				t.Fatalf("exit=%d stdout=%q stderr=%q", status, out.String(), err.String())
			}
			if tc.exit == 1 && !strings.Contains(out.String()+err.String(), "N3015") {
				t.Fatalf("missing env diagnostic: stdout=%q stderr=%q", out.String(), err.String())
			}
		})
	}
	var out, err bytes.Buffer
	_ = runCLIWithInput([]string{"--repl"}, strings.NewReader("import os/env\nenv.Lookup(\"NUTRIA_FIXTURE_MODE\")\n:quit\n"), &out, &err)
	if !strings.Contains(out.String()+err.String(), "N3015") || strings.Contains(out.String()+err.String(), "set:warn") {
		t.Fatalf("REPL access not denied: stdout=%q stderr=%q", out.String(), err.String())
	}
}
