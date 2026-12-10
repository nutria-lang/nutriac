package compiler

import (
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestEnvironmentSnapshotReadsOnlyGrantedNamesOnce(t *testing.T) {
	host := map[string]string{"MODE": "initial", "EMPTY": "", "SECRET": "unrelated-value"}
	calls := map[string]int{}
	values, err := snapshotEnvironment([]string{"MODE", "EMPTY", "UNSET", "MODE"}, func(name string) (string, bool) {
		calls[name]++
		value, ok := host[name]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	host["MODE"] = "later"
	host["UNSET"] = "new"
	m := machine{env: values}
	for name, want := range map[string]string{"MODE": "initial", "EMPTY": ""} {
		r := m.lookupEnvironment(token.Pos{}, []any{name}).(inputResult)
		if r.failure != nil || r.value != want {
			t.Fatalf("%s: %#v", name, r)
		}
	}
	r := m.lookupEnvironment(token.Pos{}, []any{"UNSET"}).(inputResult)
	if r.failure == nil || r.failure.code != "not_found" {
		t.Fatalf("expected an unset result: %#v", r)
	}
	if len(calls) != 3 || calls["MODE"] != 1 || calls["EMPTY"] != 1 || calls["UNSET"] != 1 || calls["SECRET"] != 0 {
		t.Fatalf("host reads: %v", calls)
	}
}

func TestEnvironmentSnapshotGuards(t *testing.T) {
	for _, names := range [][]string{{"GOOD", "BAD=accidental-secret"}, {""}, {"*"}, {"9BAD"}, {strings.Repeat("A", 129)}, make([]string, 65)} {
		if _, err := snapshotEnvironment(names, func(string) (string, bool) {
			t.Fatal("invalid grant must be rejected before host access")
			return "", false
		}); err == nil || strings.Contains(err.Error(), "accidental-secret") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	for _, value := range []string{"secret-marker\xff", "secret-marker" + strings.Repeat("x", maxEnvValueBytes)} {
		if v, err := snapshotEnvironment([]string{"NAME"}, func(string) (string, bool) { return value, true }); v != nil || err == nil || strings.Contains(err.Error(), "secret-marker") {
			t.Fatalf("unexpected snapshot: err=%v, captured=%t", err, v != nil)
		}
	}
	if err := RunWithOptions("not-run.nutria", io.Discard, RunOptions{TestFixture: true, AllowEnv: []string{"MODE"}}); err == nil || !strings.Contains(err.Error(), "native script runs") {
		t.Fatalf("test fixture accepted a grant: %v", err)
	}
}
