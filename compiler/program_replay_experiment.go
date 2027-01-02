//go:build nutria_experimental_prepared_program

package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

var (
	ErrReplayMismatch     = errors.New("program replay mismatch")
	ErrReplayIncomplete   = errors.New("incomplete replay receipt")
	ErrReplayCaptureLimit = errors.New("replay capture budget exceeded")
	ErrReplayUnsupported  = errors.New("unsupported recording or replay configuration")
)

// RecordOptions is deliberately separate from Run. Explicitly listed adapter
// grant predicates and callbacks must be trusted and read-only/pure. No live
// filesystem, clock, HTTPS, create adapter or stdout writer may be supplied.
type RecordOptions struct {
	Run                ProgramRunOptions
	RecordableAdapters []string
	PolicyIdentity     string
	CaptureLimits      ReplayCaptureLimits
}

// ReplayOutcome contains historical deterministic failure as data. A nil Go
// error means the record was complete or the replay was verified, not that the
// historical guest computation succeeded.
type ReplayOutcome struct {
	Result     ProgramResult
	Diagnostic *token.Diagnostic
	Stdout     string
}
type ProgramRecording struct {
	Receipt *ExecutionReceipt
	Outcome ReplayOutcome
}

// ExecutionReceipt is opaque, process-local and immutable through the public
// API. It contains potentially sensitive payloads; no automatic persistence,
// logging, redaction, or authority. An incomplete receipt retains only metadata.
type ExecutionReceipt struct{ data *replayReceiptData }

type ReplayReceiptInfo struct {
	SchemaVersion                        int
	Complete                             bool
	ProgramSHA256, Entry, PolicyIdentity string
	MaxSteps, HostCallLimit              int
	CaptureLimits                        ReplayCaptureLimits
	Capture                              ReplayCaptureStats
}

func (r *ExecutionReceipt) Info() ReplayReceiptInfo {
	if r == nil || r.data == nil {
		return ReplayReceiptInfo{}
	}
	return r.data.info
}

// Reject accidental JSON persistence. Only Info is suitable for sharing.
func (r ExecutionReceipt) MarshalJSON() ([]byte, error) {
	return nil, fmt.Errorf("%w: replay receipts are process-local", ErrReplayUnsupported)
}
func (r *ExecutionReceipt) UnmarshalJSON([]byte) error {
	return fmt.Errorf("%w: replay receipts are process-local", ErrReplayUnsupported)
}

type replayReceiptData struct {
	info      ReplayReceiptInfo
	inputs    []any
	args      []string
	allowlist []string
	events    []replayEvent
	outcome   ReplayOutcome
}
type replayEvent struct {
	key       string
	at        token.Pos
	bound     bool
	argsValid bool
	args      []any
	grant     string // empty means not reached; allowed/denied/panic
	reply     string // empty means not reached; value/failure/bad-value/bad-result/panic
	value     any
	code      string
}

type programReplaySession struct {
	ctx       context.Context
	replaying bool
	allowed   map[string]bool
	budget    replayBudget
	events    []replayEvent
	cursor    int
	output    bytes.Buffer
	err       error
}

func replayEntry(name string) string {
	if name == "" {
		return "Main"
	}
	return name
}

// Type/authority declarations are not security proofs about Go code. Require
// explicit host attestation and a conservative read/pure effect vocabulary.
// The native bits below are captured before adapter effects are unioned.
func (p *Program) replayPreflight(entry string, adapters []string) (map[string]bool, error) {
	if p == nil || p.entries[entry] == nil || len(adapters) > 128 {
		return nil, fmt.Errorf("%w: invalid entry or adapter allowlist", ErrReplayUnsupported)
	}
	origin, ok := p.replayEffects[entry]
	const supported = effectArgs | effectStdout | effectSharedMutation | effectLocalMutation | effectFailure | effectNoParallel
	if !ok || origin.native&^supported != 0 {
		if !ok || origin.native&effectUnknown != 0 {
			return nil, fmt.Errorf("%w: entry %s has unknown effects", ErrReplayUnsupported, entry)
		}
		bits := origin.native &^ supported
		return nil, fmt.Errorf("%w: entry %s has unsupported direct effects %v (mask %#x)", ErrReplayUnsupported, entry, bits.labels(), bits)
	}
	if len(adapters) == 0 && len(origin.adapters) == 0 {
		return nil, nil
	}
	names := make(map[string]bool, len(adapters))
	for _, key := range adapters {
		if len(key) > 128 || names[key] {
			return nil, fmt.Errorf("%w: invalid or duplicate recordable adapter", ErrReplayUnsupported)
		}
		if _, ok := p.slots[key]; !ok {
			return nil, fmt.Errorf("%w: unknown recordable adapter %q", ErrReplayUnsupported, key)
		}
		names[key] = true
	}
	for _, mod := range p.schema {
		for _, f := range mod.Functions {
			key := mod.Path + "." + f.Name
			if !names[key] {
				continue
			}
			for _, effect := range f.Effects {
				if !strings.HasSuffix(effect, ".read") && !strings.HasSuffix(effect, ".pure") {
					return nil, fmt.Errorf("%w: adapter %s is not declared read-only/pure", ErrReplayUnsupported, key)
				}
			}
		}
	}
	for _, key := range origin.adapters {
		if !names[key] {
			return nil, fmt.Errorf("%w: reachable adapter %s is not explicitly recordable", ErrReplayUnsupported, key)
		}
	}
	// The complete requested allowlist is validated above; only the selected
	// entry's reachable subset needs runtime interposition.
	if len(origin.adapters) == 0 {
		return nil, nil
	}
	if len(origin.adapters) == len(names) {
		return names, nil
	}
	selected := make(map[string]bool, len(origin.adapters))
	for _, key := range origin.adapters {
		selected[key] = true
	}
	return selected, nil
}

func (p *Program) Record(ctx context.Context, opts RecordOptions) (recording ProgramRecording, err error) {
	if ctx == nil {
		return recording, fmt.Errorf("%w: context required", ErrReplayUnsupported)
	}
	if p == nil {
		return recording, fmt.Errorf("%w: compiled program required", ErrReplayUnsupported)
	}
	o := opts.Run
	entry := replayEntry(o.Entry)
	budget, err := newReplayBudget(opts.CaptureLimits)
	if err != nil {
		return recording, err
	}
	info := ReplayReceiptInfo{SchemaVersion: 1, ProgramSHA256: p.descriptor.ProgramSHA256,
		MaxSteps: o.MaxSteps, HostCallLimit: o.HostCallLimit, CaptureLimits: budget.limits}
	if info.MaxSteps == 0 {
		info.MaxSteps = DefaultRunSteps
	}
	if info.HostCallLimit == 0 {
		info.HostCallLimit = 16
	}
	s := programReplaySession{ctx: ctx, budget: budget}
	// Even cancellation before entry returns an explicitly incomplete receipt,
	// but no unbounded caller strings or live authority are retained.
	defer func() {
		if err != nil {
			info.Complete = false
			info.Capture = s.budget.stats
			recording = ProgramRecording{Receipt: &ExecutionReceipt{data: &replayReceiptData{info: info}}}
		}
	}()
	if err = ctx.Err(); err != nil {
		return recording, err
	}
	if len(entry) > 128 || len(opts.PolicyIdentity) > 256 || strings.TrimSpace(opts.PolicyIdentity) == "" || !utf8.ValidString(opts.PolicyIdentity) {
		info.Entry = ""
		return recording, fmt.Errorf("%w: invalid entry or policy identity", ErrReplayUnsupported)
	}
	// Reserve all metadata together before retaining either caller string.
	if err = s.budget.take(1, 128+len(entry)+len(info.ProgramSHA256)+len(opts.PolicyIdentity)); err != nil {
		return recording, err
	}
	info.Entry = strings.Clone(entry)
	info.PolicyIdentity = strings.Clone(opts.PolicyIdentity)
	if o.Stdout != nil || o.Clock != nil || o.ReadFS != nil || o.CreateFS != nil || len(o.HTTPSHosts) != 0 {
		return recording, fmt.Errorf("%w: recording owns output and accepts no direct I/O grants", ErrReplayUnsupported)
	}
	if o.MaxSteps < 0 || o.MaxSteps > MaxRunSteps || o.HostCallLimit < 0 || o.HostCallLimit > 128 {
		return recording, fmt.Errorf("%w: invalid runtime limits", ErrReplayUnsupported)
	}
	if err = checkScriptArgs(o.Args); err != nil {
		return recording, err
	}
	s.allowed, err = p.replayPreflight(entry, opts.RecordableAdapters)
	if err != nil {
		return recording, err
	}
	if len(o.Inputs) != len(p.entries[entry].decl.Params) {
		return recording, fmt.Errorf("%w: incorrect entry argument count", ErrReplayUnsupported)
	}
	if len(o.HostBindings) > 128 || len(o.HostGrants) > 128 {
		return recording, fmt.Errorf("%w: too many host bindings or grants", ErrReplayUnsupported)
	}
	if err = programValidateBindingKeys(o.HostBindings, p.slots, "binding"); err != nil {
		return recording, fmt.Errorf("%w: %v", ErrReplayUnsupported, err)
	}
	if err = programValidateBindingKeys(o.HostGrants, p.slots, "grant"); err != nil {
		return recording, fmt.Errorf("%w: %v", ErrReplayUnsupported, err)
	}
	inputs, err := s.budget.list(o.Inputs, 0)
	if err != nil {
		return recording, err
	}
	args, err := s.budget.strings(o.Args)
	if err != nil {
		return recording, err
	}
	adapters, err := s.budget.strings(opts.RecordableAdapters)
	if err != nil {
		return recording, err
	}
	slices.Sort(adapters)
	o.Entry, o.Inputs, o.Args, o.Stdout = entry, inputs, args, &s
	outcome, err := s.execute(p, o)
	if err != nil {
		return recording, err
	}
	// Keep a detached copy even if the caller mutates the returned outcome.
	v, err := s.budget.value(outcome.Result.Value, 0)
	if err != nil {
		return recording, err
	}
	d, err := s.budget.diagnostic(outcome.Diagnostic)
	if err != nil {
		return recording, err
	}
	owned := ReplayOutcome{Result: ProgramResult{Value: v, Stats: outcome.Result.Stats}, Diagnostic: d, Stdout: outcome.Stdout}
	if err = ctx.Err(); err != nil {
		return recording, err
	}
	info.Complete = true
	info.Capture = s.budget.stats
	data := &replayReceiptData{info: info, inputs: inputs, args: args, allowlist: adapters, events: s.events, outcome: owned}
	return ProgramRecording{Receipt: &ExecutionReceipt{data: data}, Outcome: outcome}, nil
}

// Replay executes the same linked program with sealed historical inputs. No
// live grants or callbacks are accepted, and no partial/unverified result or
// output is returned on divergence. Current cancellation is a Go error.
func (p *Program) Replay(ctx context.Context, receipt *ExecutionReceipt) (ReplayOutcome, error) {
	if ctx == nil {
		return ReplayOutcome{}, fmt.Errorf("%w: context required", ErrReplayUnsupported)
	}
	if err := ctx.Err(); err != nil {
		return ReplayOutcome{}, err
	}
	if receipt == nil || receipt.data == nil || !receipt.data.info.Complete {
		return ReplayOutcome{}, ErrReplayIncomplete
	}
	r := receipt.data
	if p == nil || r.info.SchemaVersion != 1 || r.info.ProgramSHA256 != p.descriptor.ProgramSHA256 {
		return ReplayOutcome{}, fmt.Errorf("%w: program or receipt identity", ErrReplayMismatch)
	}
	allowed, err := p.replayPreflight(r.info.Entry, r.allowlist)
	if err != nil {
		return ReplayOutcome{}, err
	}
	budget, err := newReplayBudget(r.info.CaptureLimits)
	if err != nil {
		return ReplayOutcome{}, err
	}
	s := programReplaySession{ctx: ctx, replaying: true, allowed: allowed, budget: budget, events: r.events}
	o := ProgramRunOptions{Entry: r.info.Entry, Inputs: r.inputs, Args: r.args, MaxSteps: r.info.MaxSteps, HostCallLimit: r.info.HostCallLimit, Stdout: &s}
	out, err := s.execute(p, o)
	if err != nil {
		return ReplayOutcome{}, err
	}
	if s.cursor != len(r.events) {
		return ReplayOutcome{}, fmt.Errorf("%w: unconsumed adapter events", ErrReplayMismatch)
	}
	if out.Result.Stats != r.outcome.Result.Stats || out.Stdout != r.outcome.Stdout ||
		!reflect.DeepEqual(out.Diagnostic, r.outcome.Diagnostic) || !replayValueEqual(out.Result.Value, r.outcome.Result.Value) {
		return ReplayOutcome{}, fmt.Errorf("%w: terminal outcome or accounting", ErrReplayMismatch)
	}
	if err = ctx.Err(); err != nil {
		return ReplayOutcome{}, err
	}
	return out, nil
}

func (s *programReplaySession) execute(p *Program, o ProgramRunOptions) (ReplayOutcome, error) {
	result, err := p.run(s.ctx, o, s, nil)
	if current := s.ctx.Err(); current != nil {
		return ReplayOutcome{}, current
	}
	if s.err != nil {
		return ReplayOutcome{}, s.err
	}
	var d *token.Diagnostic
	if err != nil && !errors.As(err, &d) {
		return ReplayOutcome{}, err
	}
	return ReplayOutcome{Result: result, Diagnostic: d, Stdout: s.output.String()}, nil
}
func (s *programReplaySession) Write(b []byte) (int, error) {
	if err := s.captureOutput(len(b)); err != nil {
		return 0, err
	}
	return s.output.Write(b)
}
func (s *programReplaySession) WriteString(v string) (int, error) {
	if err := s.captureOutput(len(v)); err != nil {
		return 0, err
	}
	return s.output.WriteString(v)
}
func (s *programReplaySession) captureOutput(size int) error {
	if err := s.budget.take(0, size); err != nil {
		if s.replaying {
			// A complete recording already fit its own limit. Divergent
			// output cannot become a successful replay or a new receipt.
			err = fmt.Errorf("%w: output exceeds historical capture limit", ErrReplayMismatch)
		}
		s.err = err
		return err
	}
	return nil
}
func (s *programReplaySession) abort(at token.Pos, err error) {
	if s.err == nil {
		s.err = err
	}
	panic(&token.Diagnostic{At: at, Code: token.EmbeddedRuntime, Message: "record/replay aborted"})
}

// All interception is installed only on this prepared invocation's private
// module registry; ordinary hostFunction.invoke remains the accounting and
// validation authority. Even missing bindings use the recorded dispatch seam.
const replayGuardPath = "\x00replay" // Cannot be a registered host module path.

func (s *programReplaySession) bind(p *Program, h *hostRun, limit int) *hostRun {
	if len(p.slots) == 0 {
		return h
	}
	if h == nil {
		if limit == 0 {
			limit = 16
		}
		h = &hostRun{modules: map[string]*module{}, callLimit: limit, output: newHostBudget()}
	}
	bindings := h.modules
	// If every slot is selected, interpose each in the existing registry.
	// Otherwise replace the registry: no unselected live slot survives,
	// and one deny fallback catches any unexpected path or missing module.
	if len(s.allowed) != len(p.slots) {
		h.modules = make(map[string]*module, len(s.allowed)+1)
		h.modules[replayGuardPath] = &module{native: map[string]builtin{"deny": func(_ *machine, at token.Pos, values []any) any {
			kind := ErrReplayUnsupported
			if s.replaying {
				kind = ErrReplayMismatch
			}
			s.abort(at, fmt.Errorf("%w: adapter %s outside selected recording scope", kind, values[0]))
			return nil
		}}}
	}
	for key := range s.allowed {
		slot := p.slots[key]
		var bound *hostFunction
		if live := bindings[slot.path]; live != nil {
			bound = live.hostCalls[slot.name]
		}
		pkg := h.modules[slot.path]
		if pkg == nil {
			pkg = &module{}
			h.modules[slot.path] = pkg
		}
		if pkg.native == nil {
			pkg.native = map[string]builtin{}
		}
		pkg.native[slot.name] = func(m *machine, at token.Pos, values []any) any {
			return s.invoke(m, at, slot.signature, bound, values)
		}
	}
	return h
}

func (s *programReplaySession) next(key string, at token.Pos) *replayEvent {
	if !s.allowed[key] {
		s.abort(at, fmt.Errorf("%w: unallowlisted adapter %s", ErrReplayUnsupported, key))
	}
	if s.replaying {
		if s.cursor >= len(s.events) {
			s.abort(at, fmt.Errorf("%w: unexpected adapter call %s", ErrReplayMismatch, key))
		}
		e := &s.events[s.cursor]
		s.cursor++
		if e.key != key || e.at != at {
			s.abort(at, fmt.Errorf("%w: adapter identity or call site at event %d", ErrReplayMismatch, s.cursor))
		}
		return e
	}
	if s.budget.stats.Events >= s.budget.limits.Events {
		s.abort(at, ErrReplayCaptureLimit)
	}
	if err := s.budget.take(1, 128+len(key)+len(at.File)); err != nil {
		s.abort(at, err)
	}
	s.budget.stats.Events++
	s.events = append(s.events, replayEvent{key: key, at: at})
	return &s.events[len(s.events)-1]
}
func replayTypedArgs(fn *hostFunction, values []any) ([]any, bool) {
	if len(values) != len(fn.params) {
		return nil, false
	}
	args := make([]any, len(values))
	b := newHostBudget()
	for i, t := range fn.params {
		v, ok := t.convert(values[i], false, &b, 0)
		if !ok {
			return nil, false
		}
		args[i] = v
	}
	return args, true
}

// Called with already validated, separate grant arguments when the ordinary
// invoke reaches its predicate. Capture must finish before invoking that
// predicate. For missing slots or a fatal pre-predicate rejection, recheck the
// bounded argument shape independently, since the normal path may not convert it.
func (s *programReplaySession) observeArgs(e *replayEvent, args []any, valid bool) error {
	if s.replaying {
		if valid != e.argsValid || valid && !replayListEqual(args, e.args) {
			return fmt.Errorf("%w: typed arguments at event %d", ErrReplayMismatch, s.cursor)
		}
		return nil
	}
	e.argsValid = valid
	if valid {
		var err error
		e.args, err = s.budget.list(args, 0)
		return err
	}
	return nil
}

func (s *programReplaySession) invoke(m *machine, at token.Pos, decl, bound *hostFunction, values []any) any {
	e := s.next(decl.key, at)
	if !s.replaying {
		e.bound = bound != nil
	}
	if !e.bound {
		args, valid := replayTypedArgs(decl, values)
		if err := s.observeArgs(e, args, valid); err != nil {
			s.abort(at, err)
		}
		if s.replaying && (e.grant != "" || e.reply != "") {
			s.abort(at, fmt.Errorf("%w: unavailable adapter has historical phases", ErrReplayMismatch))
		}
		failEmbedded(at, token.EmbeddedDenied, decl.key+": host grant denied")
	}
	observed := false
	defer func() {
		if !observed && s.ctx.Err() == nil && s.err == nil {
			args, valid := replayTypedArgs(decl, values)
			if err := s.observeArgs(e, args, valid); err != nil {
				s.err = err
			}
		}
	}()

	fn := *decl
	var grantSeen, replySeen string
	if s.replaying {
		defer func() {
			// This also detects a failure before reaching a recorded grant or
			// callback. Current cancellation is separate from historical mismatch.
			if s.ctx.Err() == nil && s.err == nil && (grantSeen != e.grant || replySeen != e.reply) {
				s.err = fmt.Errorf("%w: adapter phase at event %d", ErrReplayMismatch, s.cursor)
			}
		}()
		fn.grant = func(_ context.Context, a []any) bool {
			observed = true
			if err := s.observeArgs(e, a, true); err != nil {
				s.abort(at, err)
			}
			grantSeen = e.grant
			switch e.grant {
			case "allowed":
				return true
			case "denied":
				return false
			case "panic":
				panic("recorded provider panic")
			}
			s.abort(at, fmt.Errorf("%w: unexpected grant phase", ErrReplayMismatch))
			return false
		}
		fn.call = func(_ context.Context, _ []any) HostResult {
			replySeen = e.reply
			switch e.reply {
			case "value":
				return HostResult{Value: e.value}
			case "failure":
				return HostResult{Code: e.code}
			case "bad-result":
				return HostResult{Code: "invalid", Value: true}
			case "bad-value":
				return HostResult{} // nil is incompatible with every host result schema
			case "panic":
				panic("recorded provider panic")
			}
			s.abort(at, fmt.Errorf("%w: unexpected callback phase", ErrReplayMismatch))
			return HostResult{}
		}
	} else {
		fn.grant = func(ctx context.Context, a []any) bool {
			observed = true
			if err := s.observeArgs(e, a, true); err != nil {
				s.abort(at, err)
			}
			e.grant = "panic"
			ok := bound.grant(ctx, a)
			e.grant = "denied"
			if ok {
				e.grant = "allowed"
			}
			return ok
		}
		fn.call = func(ctx context.Context, a []any) HostResult {
			e.reply = "panic"
			r := bound.call(ctx, a)
			// Do not inspect or retain a malformed/unbounded result. Probe
			// the existing schema with an independent copy of the actual
			// cumulative output budget, then let invoke validate/account.
			if r.Code != "" {
				if r.Value != nil || !hostCode.MatchString(r.Code) {
					e.reply = "bad-result"
					return r
				}
				e.reply = "failure"
				var err error
				e.code, err = s.budget.text(r.Code)
				if err != nil {
					s.abort(at, err)
				}
				return HostResult{Code: e.code}
			}
			shadow := m.embedded.host.output
			if _, ok := fn.result.convert(r.Value, true, &shadow, 0); !ok {
				e.reply = "bad-value"
				return r
			}
			e.reply = "value"
			var err error
			e.value, err = s.budget.value(r.Value, 0)
			if err != nil {
				s.abort(at, err)
			}
			return HostResult{Value: e.value}
		}
	}
	return fn.invoke(m, at, values)
}
