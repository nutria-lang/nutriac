# Experimental resource inspection

Resource discovery augments effect and failure inspection for agents that
need to reason about possible work before execution. It is experimental,
source-build-only, and does not grant capabilities or enforce a new budget.

Build and inspect:

```sh
go build -tags nutria_experimental_resources -o nutria ./cmd/nutria
./nutria inspect --resources --format=json main.nutria
./nutria inspect --resources --entry-only --format=json main.nutria
```

Both forms validate the entire source graph without running it. Entry-only
projects the Main transitive summary; ordinary `inspect` is unchanged.
Selected roots and resolved callees receive resource-analysis capacity first;
recursive zero proofs visit their reachable calls only. The ordinary checker
still validates unrelated declarations. Existing failure identities,
witnesses and truncation are preserved, including in prepared descriptors.
Regular Go builds preserve the
existing nine-field EffectSummary layout; only the resource-tagged build
adds the experimental field.
With the independent prepared-program flag enabled as well, Go callers can
choose `compiler.CompileOptions{Source: source, InspectResources: true}`
(and any supported entrypoint allowlist). With only the prepared-program
tag, CompileOptions retains its original four fields; specifying
InspectResources is a Go compilation error, not a silently ignored option.
Read the resources under each
entry's `effects` descriptor. An ordinary or disabled build must not
silently treat a missing resource section as zero.

For example:

```nutria
pkg main
import collections/list

fun Duplicate(xs: List) List {
    let out = []
    for x := xs {
        list.Append(out, x)
        list.Append(out, x)
    }
    return out
}

fun Main() {
    Println(Len(Duplicate([1, 2, 3])))
}
```

Duplicate's List-elements bound has a structured expression:

```json
{
  "kind": "bounded",
  "expression": {
    "op": "multiply",
    "args": [
      {"op": "constant", "value": 2},
      {"op": "entry_length", "parameter": 0, "name": "xs", "unit": "list_elements"}
    ]
  }
}
```

For Main, the List-elements upper bound is 9 (three literal slots and six
appends); external calls have upper bound 1, associated with
`core.Println`. Neither includes initial prepared-program input conversion.

## Meaning and units

- `list_elements`, `dict_entries`, `set_members`: cumulative logical
  creation of guest-visible slots, not live size or Go allocation counts.
  Creating a copy counts its outer new slots; shared nested values do not
  create new slots merely through reference sharing. Replacing an existing
  slot does not increase growth. An insertion that might add a slot may
  conservatively count one even if it sometimes replaces an entry.
  Deleting or popping a slot grants no refund. Native results and imported
  adapter responses are included; initial supplied entry values, temporary
  buffers and host-side copies are not.
- `external_calls`: upper bound on attempted guest native/adapter operations
  with external effects (including stdout, stdin, arguments, time, env,
  entropy, files, network, and declared adapters). Denials and failures
  reached in guest code count as attempts. Each logical call counts once
  independently of internal requests, bytes, retries or underlying syscalls.
  A stream creation is counted at its guest call; iterating the stream does
  not constitute a second guest call. Both text.Lines and text.TryLines
  have a bounded traversal; TryLines yields Results directly, including
  at most one terminal recoverable error. Native consuming operations such as
  WordCounts are counted when explicitly invoked. No actual I/O-operation
  count is promised.
- `operations`: sorted canonical operation keys and respective bounds,
  not granted operations. Aggregate may be smaller than the sum of
  independent operation maxima because branches are mutually exclusive.
- `operations_complete` indicates whether the full possible operation
  inventory was retained and resolved. Missing/incomplete metadata is not
  an implicit numeric zero. `operations_reasons` and
  `operations_truncated` explain an incomplete inventory; unresolved
  targets make matching operation counts unknown, whereas inventory
  truncation alone retains independently proven counts.

Each bound is either `{"kind":"bounded","upper":N}`,
`{"kind":"bounded","expression": ...}`, or
`{"kind":"unknown","reasons":[...]}`. Unknown never appears as an
arithmetic operand. Reasons have a stable code and a source witness
(file, line, column, operation). Deduplication uses code and operation;
only one deterministic witness per identity is retained.
`truncated:true` discloses additional omitted evidence.

Expression operators are `constant`, `entry_length`, `add`,
`multiply`, and `max`. The `parameter` slot is zero-based and
relative to the declaration of that summary, including any explicit
receiver parameter. Units are `list_elements`, `dict_entries`,
`set_members`, or `unicode_codepoints`. Evaluate only with actual,
validated entry lengths of the expected kind. Arithmetic is mathematical,
nonnegative, and checked: literals are limited to 2^53-1 so binary64
JSON consumers can represent them exactly. A missing input or evaluated
result outside that range does not establish a finite numeric bound.
The experimental schema provides no admission policy or authority.

## Limits and deliberately unknown cases

Sequential work is summed, conditional branches take maxima, and
bounded loop bodies multiply by a conservative iteration bound.
Unknown condition loops and recursive cycles preserve a proven zero
per resource; this is not a termination proof. Unstable or unknown
lengths, arbitrary integer range expressions, unresolved callbacks,
unsupported native growth and unconstrained adapter responses can
produce unknown bounds. The classifier covers installed callables,
but precise formulas for every native export are deliberately not a
requirement of this experiment. Mutating aliased input may invalidate
a length even when another independent bound remains available.

The analyzer never invokes user code, grants or host callbacks. Internal
work, expression size, operation inventory and report projection have
independent caps (see [ADR 0063](../adr/0063-static-resource-discovery.md)).
A cutoff is unknown or explicit truncation, not a silently shortened
expression. Entry-only skips unrelated resource scans and report materialization
while preserving the same checked entry summary. Ordinary checking and
effect discovery still process the whole source graph.

**Do not use these bounds as physical heap limits or wall-time estimates.**
Run with real capabilities, step/output/input limits and cancellation.
Host callbacks still require independent time, memory and spending
limits. Billed steps, allocation enforcement, output byte contracts and
admission policy are separate follow-up experiments. See [runtime resource accounting](experimental-resource-runtime.md) for the opt-in prepared-program enforcement prototype.
