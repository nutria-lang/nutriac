# ADR 0041: Bounded RFC 9535 JSONPath over existing JSON values

**Status:** Experimental proposal, [issue #112](https://github.com/nutria-lang/nutriac/issues/112). Build tag: `nutria_experimental_jsonpath`. Not available in an ordinary release.

## Context

Agents frequently need to extract a few fields from GitHub API responses,
SARIF, configuration and tool output. Existing `TryStdinItems` intentionally
supports a different, streaming-oriented item path. A standard in-memory
selection language is more useful than inventing additional path syntax.
The merged numeric decoder (ADR 0040) remains independent.

## Decision

Expose six functions in `enc/json` in the experimental build only:

- `Query(value, path)`, `TryQuery(value, path)`: fresh List of values.
- `QueryPaths(value, path)`, `TryQueryPaths(value, path)`: fresh List of
  Dicts, each containing `path` (RFC normalized path) and `value`.
- `CompilePath(String)`, `TryCompilePath(String)`: immutable, opaque
  compiled plan, accepted by either query API alongside Strings. No implicit
  cache or document handle.

Use a bounded recursive-descent parser, typed filter expressions, and
direct execution over ordinary Lists and insertion-ordered Dicts, without
serialization or copying the input graph. The entire input graph is validated
for JSON compatibility on each query; only ancestors are tracked for cycles,
so shared acyclic subtrees are distinct occurrences. Singular member/index
chains used in comparisons, length/count/value and existence checks do not
allocate temporary nodelists. Value-only queries do not build normalized
paths. Selected aggregates retain ordinary reference identity: modifying a
selected List or Dict can modify the original through that alias. The outer
result List and path-aware wrapper Dicts are new.

```mermaid
flowchart TD
    A[Path String or compiled plan] --> B{String?}
    B -- Yes --> C[Bounded parse and validate]
    B -- No --> D[Reuse immutable plan]
    C --> E[Validate input graph]
    D --> E
    E --> F[Metered selector traversal]
    F --> G{Path-aware?}
    G -- No --> H[Fresh List of selected values]
    G -- Yes --> I[Fresh List of path and value Dicts]
    E -- Invalid --> J[Input error]
    F -- Resource limit --> K[Fatal diagnostic]
```

Support root/current-node identifiers, child/descendant segments, name/index,
wildcard, selector unions, slices with negative bounds and steps, and filters
with existence, comparison, negation, conjunction and disjunction. Implement
`length`, `count`, `value`. Reject `match` and `search` explicitly until
RFC 9485 I-Regexp can be implemented and bounded correctly. This is a subset
of [RFC 9535](https://www.rfc-editor.org/rfc/rfc9535.html), not a claim of
full compliance. The existing streaming API is untouched.

Order is array order, Dict insertion order and selector order; duplicate
matches are retained. Missing (Nothing) is distinct from null. Equality
compares arrays/objects structurally, independently of object member order.
Mixed Int/Float comparison compares exact stored values without first
rounding the Int to Float (e.g. Int 9007199254740993 differs from Float
9007199254740992.0). Literal numeric range and representation match Nutria's
signed 64-bit Int and finite IEEE Float; decimal/exponent spellings round on
conversion. Selector integers are restricted to the RFC interoperable range.
No string/numeric coercion and no change to ordinary language equality.

Static checking of directly resolved literal paths includes Try APIs
(diagnostic N3037); use a dynamic String if invalid input is expected and
should be handled as a Result. Syntax and incompatible JSON input errors
carry `invalid_jsonpath` / `invalid_json_value`. The Try APIs do not recover
step, cancellation or structural/resource denials. No capability is granted;
queries are read-only and fallible, and excluded from parallel callback proofs
even through a helper function. Alias escape analysis remains conservative.

## Resource limits

- 4,096-byte source; 256 plan nodes and 64 parser nesting levels.
- 128 document nesting levels and 131,072 expanded document occurrences.
- 65,536 matches per nodelist, 262,144 cumulative intermediate matches,
  and 256 simultaneously nested descendant traversal levels.
- 8 MiB conservative combined string work/materialization allowance,
  including normalized path sizing scans, exact escaped-path materialization
  and path-aware wrapper storage. Escaped paths reserve one builder capacity;
  plain keys concatenate once without allocating an oversized buffer. This
  is a logical byte-work allowance, not a hard Go heap limit.
- Existing runtime step/cancellation checks cover parsing, input traversal,
  string work, selection, comparisons and result materialization.
  Checks precede bounded allocations. No partial successes.
- Compiled plans own bounded source and have conservative REPL retention
  accounting; not portable serialized bytecode.

Validation is O(expanded input size) on every query. This is deliberate:
the source can contain mutable aggregates, and reusing a compiled path does
not authorize skipping validation. Traversal cost depends on selectors,
descendants and filters; repeated descent may grow combinatorially and is
stopped by metering/structural limits.

## Evidence

The path-builder review fix was measured on an Apple M1, Go 1.27.4, using
compiled `$.*` against a one-key Dict (three 200 ms runs, median):

| Key | Prior ns/op | Exact sizing ns/op | Prior B/op | Exact sizing B/op |
| --- | ---: | ---: | ---: | ---: |
| Short ASCII | 539 | 452 | 1,096 | 1,088 |
| 40 ASCII bytes | 785 | 497 | 1,192 | 1,120 |
| 900,000 control bytes | 8,068,931 | 6,412,711 | 33,259,371 | 5,407,795 |

The long key now needs only one path buffer, rather than repeated geometric
growth. A one-million-byte fully escaped key instead fails the logical byte
budget including the newly charged sizing scan.


Pinned [upstream compliance suite](https://github.com/jsonpath-standard/jsonpath-compliance-test-suite/tree/9c3681e0822c4ac3c806c5c9b07c3737bc7d82be)
`cts.json` SHA256
`9041d15d892e65c6ded600581abed3c2fa988c3987e4dff91db90e5a2eede858`:
683 non-regex cases pass, 63 valid regex cases deliberately deferred,
7 invalid regex cases rejected, no unexpected failures (753 total).
Result values and normalized path alternatives are compared independently;
native, JavaScript WASM and WASI pass. Unit tests cover aliases and cycles,
mixed Int/Float exactness, invalid Unicode/data, budget denial, cancellation,
parallel admission and static diagnostics. The CI profile downloads the
pinned suite and checks its hash before testing. No runtime dependency.

Apple M1, Go 1.27.4, medians of three 100 ms samples, with data decoded before
query timing. Small SARIF uses existing 3,096-byte synthetic integration
fixture; expanded artificial SARIF has 300 findings. Real public API snapshot:
30 Nutria pull requests (115 through 67), 690,980 JSON bytes, SHA256
`9d098e27b60ecdbceeb13fbf03f3b0157ac2bcfab124782e816ba6d7b6a8d0bd`.
The comparison is initial working prototype versus optimized implementation,
not versus prior Nutria releases (which have no JSONPath).

| Compiled query | Initial time | Final time | Initial → final bytes/op | Initial → final allocations |
|---|---:|---:|---:|---:|
| SARIF direct | 5.20 µs | 5.17 µs | 1,224 → 1,064 | 12 → 7 |
| SARIF wildcard | 5.63 µs | 7.96 µs | 2,200 → 2,200 | 18 → 18 |
| SARIF descendant | 8.49 µs | 8.68 µs | 1,624 → 1,624 | 11 → 11 |
| SARIF filter | 6.11 µs | 7.03 µs | 2,568 → 2,184 | 30 → 18 |
| SARIF paths | 7.35 µs | 8.49 µs | 5,648 → 5,648 | 71 → 71 |
| Expanded SARIF filter | 257.9 µs | 268.3 µs | 63,288 → 44,088 | 628 → 28 |
| API direct | 458.5 µs | 482.8 µs | 704 → 608 | 7 → 4 |
| API wildcard | 456.1 µs | 479.5 µs | 5,360 → 5,360 | 16 → 16 |
| API filter | 463.9 µs | 500.8 µs | 7,280 → 5,360 | 76 → 16 |
| API descendant | 897.2 µs | 936.3 µs | 6,064 → 6,064 | 11 → 11 |
| API paths | 472.8 µs | 494.8 µs | 22,776 → 22,776 | 322 → 322 |

String versus compiled final SARIF-direct: 5.72 → 5.17 µs; 2,024 → 1,064
B/op and 18 → 7 allocs/op. API direct string/compiled are both ~0.48 ms:
full graph validation dominates. Untouched decoder control allocations
are identical (SARIF 428, API 41,811); timing changed 14.93 → 16.12 µs and
2.78 → 2.93 ms, so do not claim a statistically established latency win
from this non-interleaved measurement. The clear improvement is removing
temporary nodelists in filters (e.g. 95.5% fewer allocations on expanded
SARIF). Final code also charges additional path and key work. Raw benchmark
harness remains separate from production code.

## Consequences

Querying already decoded JSON is practical without a JSONPath dependency,
but the mandatory input scan makes repeated direct field lookup slower than
ordinary Nutria indexing. Reusing immutable validated documents would
require a separately proven ownership/storage model. Graduate only after
further application measurements and a binary-size decision. The ordinary
7% release size cap is unchanged; the tag must remain off by default.

The signed prototype's ordinary compressed binaries passed all four gates
on Go 1.27.4. The opt-in profile adds approximately 25–34 KB compressed
depending on target (Darwin ARM64: 3,429,768 → 3,456,666 bytes; 26,898 bytes).
All four tagged targets exceed the regular 7% gate, which is why graduation
is not proposed. Explicit JavaScript WASM and WASI tests and Go 1.21.13
(with the external linker on modern macOS) passed. Parser/evaluator fuzzing
ran 322,975 executions without an unexpected panic. Shared acyclic
graph tests also exercise distinct normalized occurrences and budget denial
on empty descendant walks, including traversal nested within a filter.
