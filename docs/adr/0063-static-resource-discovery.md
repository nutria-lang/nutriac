# ADR-0063: Opt-in static resource discovery

**Status:** Experimental; prototype for #121 ([implementing PR #210](https://github.com/nutria-lang/nutriac/pull/210)). Not enabled in distributed
builds, not a permanent language or enforcement contract.

## Context and design gate

Agents choosing among independently supplied tools need to know whether
an invocation may grow collections or attempt many external operations.
Effects identify possible operations, and failure inspection identifies
possible failures; neither counts them. Existing runtime step,
capability, file and other limits are essential but cannot answer the
pre-execution question. The earlier [ADR 0016](0016-symbolic-resource-inspection.md)
collection-growth investigation was deferred. Revisit it now that prepared
programs and machine-readable contracts are available.

Precedents distinguish runtime accounting from static guarantees:
[Starlark's Go embedding](https://pkg.go.dev/go.starlark.net)
limits interpreter steps per thread without treating them as CPU or
memory; [Wasmtime's fuel and epoch configuration](https://docs.wasmtime.dev/api/wasmtime/struct.Config.html)
separates deterministic fuel accounting from time-based interruption.
Neither makes a count of logical collection slots a physical memory limit.

The smallest useful version is a separate opt-in analysis over the
existing checked call graph, with no new syntax, special rule, implicit
grant, execution semantics or checker rejection. Composition follows
lexical structure; unknown is explicit when sound facts are unavailable.
The inspector gives machine-readable bounds and deterministic evidence;
analyzer work and report expansion are bounded. Test arithmetic
independently, compare bounds with actual executions (including aliasing),
and measure analysis, report and release footprint separately.
Experimental evidence informs any graduation decision; it does not
authorize it.

## Decision

See [the experimental guide](../language/experimental-resource-inspection.md)
for the schema and examples.

- Count cumulative guest-visible List elements, Dict entries and Set
  members added, plus aggregate and per-operation guest external call
  attempts. Include native results and guest adapter responses; exclude
  initial entry inputs, outgoing host copies, GC/boxed storage or
  speculative backend buffers. No credit for removing slots. A proven
  zero describes a resource only, not termination, CPU, heap or grants.
- Independent build tag `nutria_experimental_resources`.
  `inspect --resources` and `inspect --resources --entry-only` project the
  same entry summary; ordinary inspection omits it.
  `CompileOptions.InspectResources` requests the entry projection and
  is exposed only in resource-tagged builds; prepared-only builds preserve
  the four-field public Go struct and reject the field at compile time. Descriptor snapshots
  are detached; build identity includes the experimental tag.
- Compose nonnegative constant/entry-length terms by sum, maximum and
  multiplication, substituting entry facts only when sound. Checked
  arithmetic; no unknown operand inside an expression. JSON integers
  are limited to 0..2^53-1; consumers must check operations when
  substituting lengths. Unsupported scalar range arithmetic is unknown.
- Conservative alias/mutation analysis invalidates unstable lengths.
  Arbitrary loops may retain independently proven zeros. A bounded
  fixed-point zero analysis runs on demand for recursive or
  analysis-limited call graphs. No positive-growth recursion proof.
  All installed native callables are explicitly classified; unsupported
  native growth and unconstrained adapter responses are unknown.
  Callback multiplicity is bounded for logical Map/Filter, unknown
  for sorting comparisons, independently of the outer copy.
- Backend-independent logical work; existing runtime limits remain
  authoritative. No estimate derived from the universal execution
  budget; no claim of exact wall time or physical allocation behavior.
- Cap analysis at 4,096 function/closure nodes, 65,536 captured call
  sites, admitting selected roots and resolved callees first; unrelated
  declarations cannot consume entry-only allowances. Before propagation,
  restore original declaration/closure order and reverse caller edge order
  by stable named-scan group, preserving existing failure witnesses and
  truncated code retention exactly. Count the assignment
  prepass and expression traversal in the 100,000 source-visit primary
  allowance, stopping before unaffordable argument suffixes, plus a separate
  100,000-visit allowance shared by on-demand reachable-only zero proofs, depth 64 for
  blocks/call descent and 128 expression depth. Terms have at most 64
  nodes. Keep eight distinct reason witnesses per bound; sort identities
  and preserve the first deterministic origin. At most 64 operation
  identities per function, retaining the lexically first known identities
  without spoiling their independent bounds. Additional operations
  are disclosed as incomplete. Reserve a shared 65,536-unit allowance
  for materialized expression/witness/operation expansions; selected
  entries first. Beyond it, preserve constant bounds and report explicit
  unknowns for omitted expressions; disclose omitted operation
  inventory. These are analysis/projection limits, not physical
  allocation or byte guarantees.

## Consequences and remaining work

Finite symbolic bounds depend on validated invocation-entry lengths of
the identified parameter type. Evaluate with checked arithmetic; missing
or overflowed inputs do not establish a finite numeric admission bound.
Recursive/condition loops, returned collection lengths, ambiguous
callable targets, and unsupported native growth can leave useful bounds
unknown. A report cannot authorize execution or substitute for runtime
enforcement. Defer billed-step/output-byte models, host-policy preflight,
runtime accounting/limits and positive-growth recursion proofs to
independently evaluated work. See [ADR 0064](0064-runtime-resource-contracts.md) for the separate runtime prototype.

## Evidence

Implementation and regression witnesses: [resource scanner](https://github.com/nutria-lang/nutriac/blob/fa4e3747ada3564f13edd1b44ec90869267c7370/compiler/resources_experiment.go), [logical execution oracles](https://github.com/nutria-lang/nutriac/blob/fa4e3747ada3564f13edd1b44ec90869267c7370/compiler/resources_experiment_test.go), and [prepared-program and alias controls](https://github.com/nutria-lang/nutriac/blob/fa4e3747ada3564f13edd1b44ec90869267c7370/compiler/resources_program_experiment_test.go). The implementing PR includes the root-isolation, bounded traversal and downstream Go compatibility regressions.

Tests use actual execution and independent public-expression evaluation:
Duplicate with 0–12 inputs; prepared entry inputs 0–20; sieve (64 logical
flag slots, 18 primes), recursive Fibonacci (55, zero collection growth);
List append/pop, Dict insertion, Set membership; per-operation branch
maxima; JSON loading; pinned review-policy CostCases and CostBatch;
256-item Map/Filter worker and replay controls. The adapter-entry
paired test and denied callback distinguish guest attempts from actual
callbacks. Paired distinct/aliased inputs execute across driver lengths
0–5, including 8 versus 14 guest slots at length three; the analyzer
conservatively reports List unknown while preserving independent zeros.
No physical heap measurements are presented as the logical oracle.

See [the matched resource inspection benchmark](../performance/resource-inspection-slice1.md) for inspection and prepared-compilation costs, report sizes and the measured local release footprint. Entry-only analyzes selected entries and transitive callees, skipping unrelated resource scans while keeping ordinary checking and effect discovery intact.
