# Experimental resource accounting for prepared programs

Runtime resource contracts are independent of static resource discovery.
They are experimental and not distributed by default. Compile with
both `nutria_experimental_prepared_program` and
`nutria_experimental_resource_runtime`; the static inspection tag is
optional. Existing `Program.Run` is unchanged. There is no CLI enforcement,
new syntax, or new capability authority.

```go
func limit(n uint64) *uint64 { return &n }

p, err := nutria.Compile(ctx, nutria.CompileOptions{Source: source})
if err != nil { return err }
r, err := p.RunWithResources(ctx, nutria.ProgramRunOptions{
    Stdout: output,
}, nutria.ResourceLimits{
    ListElements: limit(1000),
    DictEntries:  limit(200),
    SetMembers:   limit(0),
    ExternalCalls: limit(20),
    Operations: map[string]uint64{
        "core.Println": 2,
        "host/model.Read": 1, // only if the host declared this adapter
    },
})
// r.Usage is populated even when the invocation fails.
// r.Result.Value is nil on failure; r.Result.Stats retains existing stats.
```

Omitted limits measure without an additional policy cap; an explicit
zero prohibits consuming that resource. The example host operation key
must be declared in the program; an unknown or non-external key is an
invalid configuration. All supplied keys/limits are copied and validated
once for each invocation. All logical counters have a representational
ceiling of 2^53−1 (exact JSON integer), even without a policy cap. The
per-operation count and aggregate must both fit before the operation
is admitted. Operations in usage are sorted by canonical identity.

The existing runtime budgets, context cancellation and host grants
still apply. A non-nil error is a fatal Go-side failure, never a guest
Result. N3046 means a resource limit would be exceeded; N3047 means
an operation is not audited for this experiment. A refusal contains
the typed reason, resource and operation (when applicable), limit,
used and requested fields. Rejected attempts are not charged. A
normal denial or recoverable I/O outcome still consumes an admitted
attempt. Previously performed admitted output or host actions are
not rolled back.

## Meaning of the counters

- List elements, Dict entries, Set members: cumulative actual logical
  slots newly materialized during guest execution. A duplicate Set
  insertion or existing Dict key replacement does not grow the
  collection. Removal/pop does not refund charges. A copy counts its
  new outer slots; sharing nested references does not duplicate their
  cost. Allocation capacity, private buffers, strings, tuple/record
  slots and physical heap are not these units. Partial admitted
  construction remains charged if a subsequent validation or
  recoverable parse error discards it. Initial Go entry inputs and
  outbound Go copies are excluded.
- External calls: one admitted guest attempt before native I/O, grant
  predicate or callback, including absent or denied grants. The
  separate aggregate and per-operation caps are not permissions.
  A file/line stream counts at its explicit creation call; iteration
  does not constitute a new guest invocation. text.WordCounts counts
  its explicit consuming call. Underlying I/O, retries, request cost,
  CPU, wall time and token spending are the host's responsibility.
- Adapter outputs: after an admitted host callback returns, validate
  and count its bounded typed response before allocating guest
  collections. An over-limit result is rejected before constructing
  any guest List slots, but the admitted external attempt remains
  charged. Hosts must not concurrently modify Go responses during
  conversion.

There is no mandatory static preflight: a safe runtime can run a program
whose static bound is unknown or above the policy cap.

## Experimental runtime coverage

The inventory is explicitly classified independently of purity,
with a guard for new/unclassified exports. Supported audited growth
paths include collection literals and indexed Dict insertion;
List Append, Reverse, Slice, Sorted and sequential Map/Filter;
Set Add and FromList; text Split, Words and WordCounts; cli.Args;
plain JSON Loads/Load/TryLoad and HTTP JSON when permitted; typed
Go host responses at the prepared boundary. Audited scalar/opaque or
forwarding operations do not create collection slots. For example,
regex.Match and strict JSON Parse are opaque/scalar; they are not
equivalent to a guest collection-decoding operation.

Regex.FindFirst, typed JSON Decode/TryDecode/Encode/TryEncode/Contract,
result.Details, JSONPath Query variants, JSON stdin streams, virtual
workspace and explicit parallel Map/Filter are not audited under this
runtime contract in Slice 2. An attempted call fails closed before
invocation even if no corresponding growth limit was specified.
Ordinary Run is not restricted. A path that is never executed does
not trigger refusal.

Typed-loop/VM and optimized callback paths without proven parity use
reference execution for metered runs. The existing guest step and
cancellation checks still apply. Measurement and enforcement are not
claims of physical resource isolation. Hosts must separately limit
system resources and their own adapters. See [ADR 0064](../adr/0064-runtime-resource-contracts.md).
