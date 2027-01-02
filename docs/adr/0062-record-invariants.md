# 0062: Named immutable record invariants

**Status:** Experimental core prototype for [#118](https://github.com/nutria-lang/nutriac/issues/118).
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

The core is deliberately separate from the typed JSON and prepared boundary integration. In
slice 1, a typed JSON target graph containing an invariant-bearing record is rejected (N3044),
including schema generation and typed encoding. Prepared-program named input/output contracts
containing such records are rejected, including rich typed collection edges. Detect those records by a memoized traversal of distinct linked declarations and shapes across entrypoints, independently of JSON Schema expansion limits; invariant-free sharing graphs retain prior acceptance. Generic values
cannot smuggle an invariant-bearing record through a detached input or output. Internal
construction and scalar results are supported. Host-defined record conversion rejects
invariant-bearing targets defensively. Build identity lists the tag. Ordinary runtime,
checker/formatter and release profiles do not enable it.

Slice 2 will implement the strict/Try/Go error separation, deterministic bounded aggregation
for typed JSON after the field shapes are valid, structured rule expressions and declaration
witnesses, and per-profile schema coverage. Export the whole exactly representable clause
or omit it explicitly (never partially project an OR/NOT). Keep the provider schema clean
and pair it with record-level named invariant metadata, including expression and whether the
selected schema profile can express it. Exact profiles refuse unsupported clauses; local
validation always applies. No schema is authority. This is deferred, not a claim of support.

## Evidence required before graduation

Independent finite-domain validity checks, static and dynamic rejection parity, alias and spread
regressions, imports, REPL and formatter, cancellation/exact step boundaries, interpreter/VM/parallel
parity where available, prepared concurrent invocations and nested boundary rejection. Compare
a valid workload with equivalent manual checks and with no validation; report steps,
allocations and latency separately from ordinary release size. Do not change caps to enable
an experiment. Experimental results cannot themselves authorize graduation.
