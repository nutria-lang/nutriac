# 0060: Process-local deterministic prepared-program replay

**Status:** Experimental prototype, issue [#122](https://github.com/nutria-lang/nutriac/issues/122).

## Context and decision

A reviewer or policy worker needs to reproduce a decision from the same
program, typed inputs and historical external responses without repeating a
model query, tool lookup or real-world action. [ADR 0051](0051-state-machine-verification-pilot.md)
provides the independent policy oracle; [ADR 0052](0052-immutable-compiled-programs.md)
provides immutable checked code with isolated execution. Neither retains
historical grants and adapter results by itself.

Under the existing experimental prepared-program tag, add separate Record and
Replay methods. No new syntax, interpreter-mode flag, regular CLI dependency,
or change to ordinary Run. The host opts in per invocation:

```go
recording, err := program.Record(ctx, nutria.RecordOptions{
    PolicyIdentity:     "review-policy-v1",
    RecordableAdapters: []string{"host/verify.Read"},
    Run: nutria.ProgramRunOptions{
        Entry:        "Check",
        Inputs:       []any{revision},
        HostBindings: bindings,
        HostGrants:   grants,
        MaxSteps:     10_000,
    },
})
if err != nil {
    // Invalid setup, incomplete capture or current cancellation.
    return err
}
verified, err := program.Replay(ctx, recording.Receipt)
if err != nil {
    // Mismatch, invalid receipt or current cancellation; no decision returned.
    return err
}
// verified.Diagnostic is the reproduced historical fatal failure, if any.
// A Nutria Result.Failure remains ordinary typed data in verified.Result.Value.
```

A completed recording binds the compiled descriptor identity, selected entry,
detached typed inputs and script arguments, normalized runtime limits, host
policy identity, recordable adapter allowlist and historical events. The
receipt is an opaque, process-local immutable object, not a persistence
format or cryptographic attestation. Only Info exposes metadata, and receipt
JSON serialization deliberately fails. A second compile with the same exact
descriptor in the same process may replay it. Matching reported build
metadata alone is **not** a portable proof of identical binaries, especially
when a Go module is replaced locally.

## Isolation and matching invariants

- Selected-entry preflight preserves native effect bits and transitive exact
  adapter names before merging public labels. Direct external operations,
  unknown effects and test assertions are rejected even in an untaken branch.
  An unrelated entry does not disqualify the chosen entry. Only deterministic
  guest mutation, stdout, script Args and deterministic failure are permitted
  native effects; any new effect bit must be reviewed before admission.
- Each adapter must be explicitly named as recordable for this invocation.
  The trusted host attests that both its predicate and callback are read-only
  or pure. v1 accepts declared effect labels ending in `.read` or `.pure`,
  rejects other labels, and retains independent per-run grants. Labels and
  attestation are **not** a sandbox or proof about arbitrary Go code.
- Runtime denies all direct live grants/clock/FS/HTTPS or caller stdout.
  Private per-run dispatch selects only reachable, allowed slots and
  declines unselected slots without invoking a live binding even if preflight
  is imperfect. Adapter-free programs allocate no additional host state. Recording uses ordinary grant and callback invocation, with
  exactly the existing type validation and step/host-call charging. Replay
  substitutes recorded grant/predicate and callback results through that same
  boundary, not a live grant, live adapter, or publisher.
- Every attempted adapter dispatch records exact qualified identity and
  call site. Bounded, schema-valid argument trees match strictly in order.
  Capture validated grant arguments before invoking the predicate, without
  re-converting them or sharing callback arguments. On a failure before the
  predicate, independently capture the bounded typed argument witness.
  If argument conversion itself is invalid, record its rejection marker:
  replay reruns conversion and requires the same deterministic terminal
  outcome. A missing slot (binding or grant) bills no host call; a present
  denied predicate bills one. Event count is not host-call count.
- Valid adapter responses are detached. For invalid return kinds or malformed
  Results, record a bounded failure category, not the invalid arbitrary Go
  object; replay re-enters the same validation seam and checks the actual
  diagnostic and billed stats. Sanitized provider panics are replayed as
  panics at the grant/callback boundary, without retaining panic payloads.
- Typed equality preserves enum and record identity, ordered Dict entries,
  nested values and Float bit patterns (including negative zero). Go record
  field map order is not semantic. Re-execute the guest, compare outcome,
  full diagnostic, captured stdout and exact ProgramStats, require every
  event consumed. Mismatch returns Go error with no result or stdout.
- Current cancellation is an error, not historical failure. A canceled,
  interrupted, oversized or unsupported capture cannot become a complete
  receipt. World-state changes are intentionally outside the primitive.
  Even read-only Go adapters may be expensive or expose secrets; record
  only with appropriate host policy. Do not automatically record, log,
  serialize or publish potentially sensitive payloads.

## Capture limits and cost

Capture uses independent cumulative bounded events, nodes and logical bytes:
defaults 128 / 32,768 / 2 MiB, hard maxima 256 / 65,536 / 4 MiB.
Depth is bounded by the prepared value depth (32). Reserve backing slots of every
ancestor’s outstanding siblings before allocating a nested container.
Go record fields are visited in sorted key order after aggregate key-byte
preflight, for deterministic error precedence and partial capture stats. Structural units and
owned strings, outputs and diagnostic fields count towards capture limits;
these are not exact physical heap usage. Validate argument capture before a
grant or callback executes, cap response capture before retaining it, abort
with incomplete receipt on overflow. Guest step and host-call billing is
unchanged. Host-provider resource consumption remains the trusted host's
responsibility. stdout is buffered privately and participates in both the
ordinary output budget and capture budget. A failed replay returns no
partial output; over-limit divergent replay output is classified as a
mismatch, not a new incomplete recording.

## Alternatives and evidence

Existing Run, explicit Result values and the effect inspector cover live
logic, not historical external inputs. A completely separate pure-state
transition would be sufficient for a policy with no adapters; use it where
possible. Broad workflow history, timers, idempotency, crash recovery and
migration belong to [#195](https://github.com/nutria-lang/nutriac/issues/195).
We defer write-capable recording and portable versioned receipts: retention,
verification, redaction and restart-safe identity require distinct decisions.
No claim of exactly-once writes or rollback.

See [measurements](../performance/prepared-program-replay.md) and
[replay tests](../../compiler/program_replay_experiment_test.go). The
acceptance gate includes selected-entry same-label native/adapter tests,
ordinary Run parity, grant/adapter panic and denial accounting, invalid
boundary returns, exact trace mismatch, cancellation between predicate and
callback, bounded capture and concurrent isolation, portability and eight
release binary comparisons. No graduation is authorized by the prototype.
