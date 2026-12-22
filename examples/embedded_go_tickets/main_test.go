package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestTicketSDKWithFakeTransport(t *testing.T) {
	for _, tc := range []struct {
		label, source string
		grant         int64
		calls         int
		errorText     string
	}{
		{"granted", script, 42, 1, ""},
		{"denied", script, 0, 0, "did not grant"},
		{"different ticket", strings.Replace(script, "Lookup(42)", "Lookup(43)", 1), 42, 0, "did not grant"},
		{"incorrect argument type", strings.Replace(script, "Lookup(42)", `Lookup("42")`, 1), 42, 0, "requires an Int"},
		{"incorrect arity", strings.Replace(script, "Lookup(42)", "Lookup(42, 42)", 1), 42, 0, "expects 1 arguments"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			var out bytes.Buffer
			f := &fixture{}
			err := run(context.Background(), tc.source, &out, tc.grant, f)
			if tc.errorText == "" {
				if err != nil || out.String() != "42 Review the onboarding flow\n" {
					t.Fatalf("%q, %v", out.String(), err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.errorText) || out.Len() != 0 {
				t.Fatalf("unexpected error or output: %v %q", err, out.String())
			}
			if f.calls != tc.calls {
				t.Fatalf("got %d SDK requests; want %d", f.calls, tc.calls)
			}
		})
	}
}
