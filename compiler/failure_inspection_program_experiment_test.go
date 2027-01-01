//go:build nutria_experimental_prepared_program

package compiler

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/nutria-lang/nutriac/token"
)

func TestProgramFailureInspectionHostAndOwnership(t *testing.T) {
	p := replayProgram(t, "review.read")
	d := p.Descriptor()
	var choose *ProgramEntrypoint
	for i := range d.Entrypoints {
		if d.Entrypoints[i].Name == "Choose" {
			choose = &d.Entrypoints[i]
		}
	}
	if choose == nil || choose.Effects.Failures == nil {
		t.Fatal(d)
	}
	f := choose.Effects.Failures
	if f.Recoverable.Complete || f.Fatal.Complete || choose.Effects.Unknown {
		t.Fatal(f)
	}
	denied := findFailure(t, f.Fatal, token.EmbeddedDenied)
	if denied.Origin.Operation != replayKey || len(denied.Calls) == 0 {
		t.Fatal(denied)
	}
	findFailure(t, f.Fatal, token.EmbeddedRuntime)
	before := p.Descriptor()
	f.Fatal.Findings[0].Category = "modified"
	for i := range f.Fatal.Findings {
		if len(f.Fatal.Findings[i].Calls) > 0 {
			f.Fatal.Findings[i].Calls[0].Operation = "modified"
		}
	}
	d.ExecutionConstraints.Categories[0] = "modified"
	if !reflect.DeepEqual(before, p.Descriptor()) {
		t.Fatal("descriptor aliases mutable failure metadata")
	}
	// Missing grants still fail terminally when the actual call is reached.
	run := replayOpts(replayAllow, replayRead).Run
	run.HostGrants = nil
	var diag *token.Diagnostic
	if _, err := p.Run(context.Background(), run); !errors.As(err, &diag) || diag.Code != token.EmbeddedDenied {
		t.Fatal(err)
	}
	checkReplayParity(t, p, replayOpts(replayAllow, replayRead))
}

func TestProgramFailureInspectionMixedNativeChannels(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
import io/text
fun Read() Result { return text.TryLoad("data.txt") }
`, Entrypoints: []string{"Read"}})
	if err != nil {
		t.Fatal(err)
	}
	s := p.Descriptor().Entrypoints[0].Effects.Failures
	if !s.Recoverable.Complete || s.Fatal.Complete {
		t.Fatal(s)
	}
	f := findFailure(t, s.Recoverable, "not_found")
	denial := findFailure(t, s.Fatal, token.EmbeddedDenied)
	if f.Origin != denial.Origin {
		t.Fatal(f, denial)
	}
	sawLimit := false
	for _, f := range s.Fatal.Findings {
		if f.Category == "resource_limit" && f.Origin.Operation == "text.TryLoad" {
			sawLimit = true
		}
	}
	if !sawLimit {
		t.Fatal(s)
	}
	o := ProgramRunOptions{Entry: "Read", ReadFS: fstest.MapFS{}}
	v, err := p.Run(ctx, o)
	r, ok := v.Value.(ProgramResultValue)
	if err != nil || !ok || r.OK || r.Code != "not_found" {
		t.Fatal(v, err)
	}
	o.ReadFS = nil
	var diag *token.Diagnostic
	if _, err = p.Run(ctx, o); !errors.As(err, &diag) || diag.Code != token.EmbeddedDenied {
		t.Fatal(err)
	}
	o.ReadFS = fstest.MapFS{"data.txt": &fstest.MapFile{Data: make([]byte, sourceLimit+1)}}
	if _, err = p.Run(ctx, o); !errors.As(err, &diag) || diag.Code != token.EmbeddedRuntime {
		t.Fatal(err)
	}
}
