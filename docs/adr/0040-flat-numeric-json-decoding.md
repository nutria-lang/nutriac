# ADR 0040: Decode validated flat numeric JSON arrays directly

**Status:** Accepted ([PR #115](https://github.com/nutria-lang/nutriac/pull/115), [issue #91](https://github.com/nutria-lang/nutriac/issues/91)).

## Context

The existing decoder streams Go `json.Decoder.Token` values into boxed
Nutria Lists. On the pinned 53,940-value Diamonds prices projection
(260,425 bytes), decoding rather than file reading dominates the workload.
Token allocation, number classification and repeated List growth account
for avoidable cumulative allocation traffic. An internal List representation
change would affect every consumer (see [ADR 0038](0038-specialized-numeric-list-storage.md)).

## Decision

For source-bounded inputs of at least 64 bytes, probe only complete,
nonempty, flat numeric arrays. Reject non-number value starters, require
Go's strict JSON validator on the original bytes, count commas, and check
that the remaining logical steps can accommodate every element. If the
probe rejects the input, run the existing token reader with unchanged
diagnostics and budget ordering. Do not speculate on near-exhausted
budgets. A complete valid numeric array is converted directly into an
exactly sized ordinary boxed List. There is no cache, new capability,
new syntax, unsafe representation, or change to streaming JSON.

Both paths classify ASCII numeric spellings and share the same
`strconv` conversion; fractional or exponent spellings produce Float,
others signed Int, with existing range errors. A valid JSON number cannot
spell Infinity; float overflow is already detected by `ParseFloat`.
Preserve signed zero, element order, aliases, and error precedence.
Charge the array and each element exactly as before; check cancellation
before validation and at each logical value. The speculative scans are
bounded by the existing 1 MiB source limit and avoid value allocation before
syntax validation. The exact List reservation is bounded by both the
validated element count and remaining steps (a numeric token may still
fail range conversion). No partial value is returned.

```mermaid
flowchart TD
  A[Source size check] --> B{Large flat numeric candidate?}
  B -- No --> R[Reference token reader]
  B -- Yes --> C{Complete valid syntax and enough steps?}
  C -- No --> R
  C -- Yes --> D[Charge array / allocate exact List]
  D --> E[Charge each value / same numeric conversion]
  E --> F[Return List or original fatal error]
```

## Evidence

Apple M1, pinned Go 1.27.4; baseline signed v0.51.0
[`11e1b00`](https://github.com/nutria-lang/nutriac/commit/11e1b00b2cc3526e4f56bf378a34e09ea076724e).
Five alternating 150 ms samples per decoder; medians. Public
[Diamonds dataset](https://www.kaggle.com/datasets/shivam2503/diamonds)
prices projection SHA256
`b52c9c8b3d68b12665c08401990b4c2445ca2edd548a180c7eca0e089294f8b3`.
Other inputs are the pinned Sales Report orders fixture, a synthetic
SARIF-like nested object, and a synthetic Float array.

| Workload | Before | After | Before → after bytes/op | Before → after allocations |
| --- | ---: | ---: | ---: | ---: |
| Diamonds prices | 4.867 ms | 2.330 ms | 6,079,170 → 1,300,525 | 161,858 → 53,943 |
| Float array | 0.803 ms | 0.526 ms | 734,372 → 179,190 | 22,022 → 6,000 |
| Small Int array | 765 ns | 709 ns | 1,016 → 1,016 | 19 → 19 |
| Sales orders | 1.516 µs | 1.507 µs | 2,304 → 2,304 | 51 → 51 |
| SARIF-like object | 598 µs | 611 µs | 901,095 → 901,094 | 15,620 → 15,620 |

Fifteen alternating fresh CLI launches (two discarded warmups) with
identical outputs: `json.Load` 11.445 → 8.365 ms; granted `text.Load`
then `json.Loads` 11.308 → 8.423 ms. Ungranted read and low-budget
diagnostics match byte-for-byte. File read alone is ~30 µs.
Allocation traffic is not peak RSS. Bulk unmarshal into typed Int
storage plus boxing requires an additional temporary array; bulk
`json.Number` parsing was slower. A second custom number grammar was
also measured, but the selected implementation avoids maintaining a
separate JSON grammar and keeps the fixed release-size constraint.

Regression tests compare exact types and Float bits, output, failure
and billed steps with the reference reader across malformed, mixed,
nested, overflow, signed-zero, cancellation and low-budget cases.
The benchmark harness remains separate from the implementation.
The 7% release gate is unchanged; verify all four exact release targets
before merge.
