# ADR-0064: Opt-in prepared-program runtime resource contracts

**Status:** Experimental prototype for [#121](https://github.com/nutria-lang/nutriac/issues/121), following [ADR 0063](0063-static-resource-discovery.md) and [PR #210](https://github.com/nutria-lang/nutriac/pull/210). Not a graduation or release decision.

## Context and design gate

An agent can inspect resource needs before choosing a tool, but a static
upper bound cannot enforce an actual invocation. It may greatly
overestimate, or be unknown for a valid bounded execution. Existing
step, host-call, cancellation, and capability checks remain authoritative;
none directly expresses the cumulative creation of guest collection slots
or the distribution of guest external attempts. Script-side checks alone
cannot cover implicit construction, native operations, or host responses.

Starlark's host execution-step budget and Wasmtime's fuel mechanism
([Starlark Go](https://pkg.go.dev/go.starlark.net/starlark),
[Wasmtime configuration](https://docs.wasmtime.dev/api/wasmtime/struct.Config.html))
illustrate host-owned limits without treating a logical counter as
physical memory or CPU consumption. This is a narrower operation-specific
experiment, not a new general fuel system.

The smallest useful version is prepared-program invocation accounting,
with no syntax changes, no new checker rule, capability grants, or
ordinary Run API change. The existing checker and inspector reason about
the same language; unknown estimates are independent of runtime
enforcement. Steps remain independent of growth/attempts. Resource limit
failures have dedicated diagnostics and a typed admitted-usage snapshot.
Whole-program correctness, exact-fit and one-over boundaries, independent
execution oracles, adversarial host tests, and matched benchmarks are the
required evidence. Graduation requires no ordinary-execution overhead
and backend parity, not merely success of a prototype.

## Decision

- Independent opt-in build tag `nutria_experimental_resource_runtime`
  with `nutria_experimental_prepared_program`. Static inspection remains
  independent under `nutria_experimental_resources`. The experimental
  runtime tag is included in program build identity. CLI enforcement,
  preflight admission based on estimates, replay receipts, billed-step
  modeling, and additional output-byte caps follow separately.
- Add `Program.RunWithResources(ctx, ProgramRunOptions, ResourceLimits)`
  returning `(ResourceRunResult, error)`. Preserve existing public
  struct layouts and Run behavior. Limits are copied per invocation;
  counters fresh; no live resource state is retained by Program. Each
  optional limit is a pointer; nil measures without an additional cap,
  non-nil zero prohibits the resource. Canonical operation-specific
  caps are independently optional. Config rejects invalid or uninstalled
  external keys and values larger than 2^53−1. Counters use the same
  checked exact-JSON integer range, with a hard representational ceiling.
- Logical growth counts each new List slot, Dict key, Set member created
  during guest execution. New outer copies count their actual slots;
  shared nested values do not. Duplicate Set member/replaced Dict key
  count zero; deleting/popping gives no refund. Initial entry input and
  outgoing Go copies, record/tuple slots, compiled plans, strings,
  private native scratch and underlying heap capacity are outside these
  three units. Reserve before each logical insertion or known-sized
  materialization; literal and JSON-reader construction grows
  incrementally, not by unadmitted eager capacity. Admitted construction
  remains charged if later discarded or a subsequent operation fails,
  including recoverable parse failure after a partially constructed value.
- Count each resolved external guest attempt after argument evaluation
  and before invocation, normal capability denial, grant, or I/O.
  Aggregate and specific operation caps both pass before either counter
  increments; rejected attempts do not increment and nothing is invoked.
  Native stream creation is one attempt; consuming the stream does not
  create another guest invocation. The consuming WordCounts call is its
  own external attempt. Real host requests/retries/bytes/spending are
  independently metered by hosts, not inferred here.
- Every installed native export has a runtime classification: audited
  zero-growth, audited metered, or unsupported (see experimental
  inventory). Unknown registration fails closed. Unsupported operations
  fail at dispatch before effects even if the relevant cap is omitted.
  They do not reject paths that never execute them. Native function
  values retain callable type, spans, and alias identity via per-run
  wrappers at lookup; prepared host slots separately admit attempts
  before any callback/grant, including missing bindings.
- A returned typed host value is first shape-validated without guest
  construction using fixed existing host-node/byte/depth budgets,
  counting exact copied nested list slots. If the response cannot fit,
  reject before allocating guest lists; no refund of the already admitted
  external attempt. Hosts must not concurrently mutate a response during
  conversion. Host-side allocations and outbound argument copies are
  outside the logical growth meter. Existing conversion step cost is
  admitted before constructing a validated guest response.
- Resource rejection is a fatal N3046; an unmeterable operation is
  fatal N3047. Return structured admitted usage, including a reason,
  channel, operation, used, requested and limit on refusal, and the
  existing ProgramStats. No successful Value on failure; previously
  admitted I/O/output is not rolled back. No catchable guest Result is
  created from these diagnostics.
- Backend-independent logical units. Metered execution uses reference
  collection construction and serial callback path where optimized
  accounting parity is unproven. Prepared programs already disallow
  true parallel transforms; explicit unsupported parallel operators
  fail closed. Typed loops/VM and flat JSON producers are bypassed where
  not audited, but tail reentry, compact locals and existing ordinary
  representation are preserved when compatible. Ordinary Run and
  untagged builds never enter meter code.

## Evidence and consequences

Implementation: [runtime meter](../../compiler/resource_runtime_experiment.go),
[host reply preflight](../../compiler/resource_runtime_host_experiment.go),
[execution/admission oracles](../../compiler/resource_runtime_experiment_test.go),
[static/runtime independence](../../compiler/resource_runtime_static_parity_experiment_test.go),
[matched ordinary benchmark](../../compiler/resource_runtime_bench_test.go),
[metered benchmark](../../compiler/resource_runtime_metered_bench_experiment_test.go).

See [the experimental guide](../language/experimental-resource-runtime.md)
for API, inventory and unit definitions, and
[performance evidence](../performance/resource-runtime-slice2.md)
for matched verification. No static bound is a capability or an
admission proof; a conservative estimate greater than a policy cap does
not guarantee actual failure. Physical containment, time/spending
limits and independent host resource policy still belong to the runner.
Future work must meter remaining native/accelerated paths, evaluate
zero-overhead ordinary execution, and integrate CLI and replay separately.
