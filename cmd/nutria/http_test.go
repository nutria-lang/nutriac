//go:build !js && !wasip1

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkCLIRouting(t *testing.T) {
	entry := filepath.Join(t.TempDir(), "main.nutria")
	if err := os.WriteFile(entry, []byte("pkg main\nimport net/http\nfun Main() { http.TryGetJSON(\"https://api.example.com\") }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		args    []string
		status  int
		message string
	}{
		{"no permission", []string{"--diagnostic-format=json", entry}, 1, `"code":"N3004"`},
		{"script argument is not permission", []string{entry, "--allow-net=all"}, 1, "network access to api.example.com is not allowed"},
		{"different host", []string{"--allow-net=other.example.com", entry}, 1, "network access to api.example.com is not allowed"},
		{"wildcard rejected", []string{"--allow-net=*.example.com", entry}, 1, "--allow-net expects an exact hostname"},
		{"check stays offline", []string{"--check", entry}, 0, ""},
		{"repl grant unavailable", []string{"--repl", "--allow-net=all"}, 2, "usage:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			if code := runCLI(tc.args, &out, &stderr); code != tc.status || !strings.Contains(stderr.String(), tc.message) || out.Len() != 0 {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
			}
		})
	}
}
