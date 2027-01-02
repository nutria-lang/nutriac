# 0062: Named immutable record invariants

**Status:** Experimental core and external boundary prototype for [#118](https://github.com/nutria-lang/nutriac/issues/118).
Requires the source-build tag **nutria_experimental_record_invariants**; not enabled by either release profile.

## Application and minimal design

An agent can produce a finding with the correct field types yet a negative line or inverted range.
A validating constructor function using existing conditionals and explicit failure works, but direct record literals,
spread updates and independent data boundaries can bypass that function.
Eiffel demonstrates executable named specifications, Ada demonstrates type constraints and explicit boundaries,
and SPARK demonstrates stronger verification with additional restrictions.
Nutria already has read-only record members; avoid the alias-dependent object-invariant problem
by restricting predicates to immutable data. See [Contracts in Practice](https://se.inf.ethz.ch/people/estler/publications/Contracts_In_Practice.pdf)
and [Ada/SPARK type contracts](https://docs.adacore.com/spark2014-docs/html/ug/en/source/type_contracts.html).
No general refinement types, procedural contracts, automatic freezing, theorem prover, or new permissions.

    record Finding {
        firstLine: Int
        lastLine: Int
        invariant positive: firstLine > 0
        invariant ordered: lastLine >= firstLine
    }

Contextual invariant clauses follow fields, named uniquely, separated by newline or comma.
Ordinary record declarations retain comma separation; the tag permits newline-only fields in
invariant-bearing declarations. A field or function called invariant remains legal.
Clause names and declaration source locations identify the exact rule.
The checker requires Boolean predicates over nonnullable declared Int, Float, Bool, String,
enum fields, and paths through nonnullable nominal record fields. Signed scalar literals,
qualified enum variants, comparisons on matching kinds and short-circuit Boolean operators only.
No calls, indexing, arithmetic other than signed literals, collection contents, globals, I/O,
nullable dereferencing or effects. Unrelated mutable collection members retain normal aliasing.
Limit: 32 clauses, 64-byte names, 512 expression/path nodes total, 64 expression levels and 32 path
components. Source and parser limits also apply.

## Construction and check semantics

Link predicates to immutable slot plans after all nominal field declarations have been resolved.
Evaluate a complete typed record after every field expression, after any existing deep-field
revalidation, and before publishing its value. Record spread validates only the final record.
Do not run a predicate on ordinary access or argument passing. No partial record escapes on failure;
previous side effects of field expressions are not rolled back. A record's rule cannot change
through a mutable collection alias, and plans are read-only during concurrent runs.

Validate declarations even when unused. Static checks reject proven false clauses on literal
scalar/enum fields, nested literals and literal spread bases. Other values are unknown, not
implicitly true or false. Use a bounded 4,096-unit local proof budget; precharge numeric token bytes before each literal parse, and stop at the first unknown clause or exhaustion. Reuse lexically resolved enum identities in the checker and inspector so earlier proven-valid enum constructions do not mask the first possible violation.
No speculative calls or symbolic constraint solving. Runtime enforcement is mandatory even when
a literal is statically proven valid. Declaration errors use N2013; a false predicate uses
N3045 with the construction span, qualified declaration/clause name and clause declaration location.
Evaluate clauses in source order, stop at first fatal violation. Reuse contract failure category,
with the construction site as a bounded witness; omit a possible N3045 only if all clauses at
that site are proven true. For discovery only, a successful same-nominal spread base already
satisfies each clause whose immutable root field dependencies are untouched by the overrides.
Check this within the same static work budget, independently of possible base and field failures;
changed dependencies still require a proof or remain possible failures. This does not skip any
runtime invariant check or narrow the existing static checker semantics. No new effects or grants.

Meter each evaluated plan node against the usual run step budget, field path work, and precharge
one step per 16 potentially compared string bytes (rounded up) before comparing. Boolean
operations short circuit; the skipped subtree consumes no work. This bounded conservative
byte charge is not exact machine CPU accounting. A charge may fail or cancel normally; no grace
budget or unmetered validation.

## Staging and boundaries

Slice 1 rejected invariant-bearing external targets defensively. Slice 2
enables typed JSON and prepared-program boundary integration, still only
under the experimental source-build tags. All creation paths validate the
completed record after type and nested checks. Prepared conversion validates
both directions, including generic nested data and rich typed collections;
boundary work is included in the ordinary run budget and BoundarySteps.
Incorrect values return a Go error at the existing boundary, not a guest
Result or a partially published output. Host-defined synthetic records
do not acquire guest invariant declarations through their host signatures.

Strict JSON decode/encode uses N3045 for the first encountered invariant
when no earlier shape errors exist. Try variants retain invalid_shape with
up to 16 deterministic structured errors; an invariant error names the
clause, expression, source-root-relative declaration and record JSON Pointer. Shape failure in
a record suppresses evaluation of that record's predicates, not independent
valid siblings. No cancellation or limit failure becomes a recoverable
shape error. Strict mode does not evaluate or render independent later invariant failures after an earlier shape error. Strict decode reports N3045 in failure discovery when its resolved target graph contains invariants; the installed native descriptor includes the conditional outcome only when invariants are linked.

`json.Contract(T, profile)` replaces the experimental `json.Schema`; it
returns a clean standard JSON Schema paired with record-level invariant
metadata. Export a whole faithfully representable clause or omit it
explicitly (never partially project an OR/NOT). Metadata includes the
record, name, expression, truncation status, schemaPath and
jsonSchemaRepresentable. The exact_invariants profile refuses unsupported
clauses; schema projection is conditional on ordinary structural validity
and cannot promise the additional Float decimal round-trip constraint.
Local validation always applies. No schema is authority. Projection and metadata have independent bounded work, occurrence and byte ceilings. Flatten homogeneous Boolean chains, and omit entire clauses whose schema fragments exceed the serializer depth ceiling (the exact profile rejects them). The final envelope is checked against the same depth limit. No declaration location is rendered or billed for metadata consumers that do not return it.
Build identity lists the two experimental features; regular runtime
and release profiles do not enable them.

## Evidence required before graduation

Independent finite-domain validity checks, static and dynamic rejection parity, alias and spread
regressions, imports, REPL and formatter, cancellation/exact step boundaries, interpreter/VM/parallel
parity where available, prepared concurrent invocations and nested boundary rejection. Compare
a valid workload with equivalent manual checks and with no validation; report steps,
allocations and latency separately from ordinary release size. Do not change caps to enable
an experiment. Experimental results cannot themselves authorize graduation.

### Slice 2 local boundary evidence

Apple M1, Go 1.27.4, three 200 ms samples per case (median wall time).
Identical pre-parsed JSON documents with three fields as used in review
findings (line, category, text); the invariant version additionally
checks a positive line and nonempty category/text. No manual-check
baseline or throughput guarantee is implied.

| Decoded records | Shape only | Shape + 3 invariants | Billed steps (plain / checked) | Allocations/op (both) |
| --- | ---: | ---: | ---: | ---: |
| 1 | 329.5 ns | 405.2 ns | 22 / 31 | 11 |
| 1,000 | 198.6 µs | 291.2 µs | 21,001 / 30,001 | 6,005 |

Both 1,000-record cases allocate approximately 161,104 B/op. The
additional nine steps per record are the three invariant comparisons,
not hidden work. Reproduce with:

```sh
go test -tags 'nutria_experimental_record_invariants nutria_experimental_typed_json' \
  ./compiler -run '^$' -bench '^BenchmarkRecordInvariantJSONBoundary$' -benchmem -count=3 -benchtime=200ms
```
