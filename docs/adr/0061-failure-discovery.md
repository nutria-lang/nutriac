# 0061: Conservative failure discovery

**Status:** Prototype for [#120](https://github.com/nutria-lang/nutriac/issues/120).
No runtime recovery or language grammar changes.

## Application and decision

Agents validating automation need more than `may_fail` to choose a
recovery branch, repair a call, and avoid treating denied authority as an
ordinary input error. Nutria's explicit Result and match constructs are
already sufficient for handling expected errors. As in Go's explicit errors
and Rust's Result, a failed value is distinct from uncontrolled termination;
we do not introduce exceptions, checked-throws syntax, implicit retries,
new contracts, or mandatory error annotations.

Reuse the linked effect graph and the compact native catalog (#117), keeping
the existing evaluator and all legacy effect flags. Extend inspect schema v2
and prepared-program schema v1 additively. The two failure channels describe
potentially encountered native, intrinsic and host failures, not escaping
Results and not guarantees about a specific dynamic value. Use exact existing
codes when known, category-only facts when the catalog cannot attach a code,
and explicit uncertainty. Custom literal codes remain domain data. Fatal
examples never imply a closed set. An empty complete channel only covers
the supported encounter vocabulary; universal cancellation and budgets
remain separate. A host adapter's declarations or this inspection result
never grant authority.

Collect only during source inspection or prepared compilation; ordinary
checks, runs, and parallel eligibility retain their existing analysis.
One bounded witness per category/code identity and channel, by deterministic
breadth-first propagation on reverse call edges, includes original site and
at most eight call sites. Each function/channel retains at most 64 facts.
Drop excess identities with incompleteness propagated independently of the
fact propagation. A shared boundary classification uses resolved declarations,
audited native count rules and registered host signatures. A rejected call
retains legacy effects and argument-expression failures, but cannot propagate
callee failures or imply a returned Result. Collection callbacks rejected for
arity cannot propagate their body failures. Unknown failure facts originate at
scanner sites and propagate only over failure edges, not legacy effect edges.
Host denial can precede arity validation; registered host adapters otherwise
remain Result boundaries whose recoverable codes are unknown. Unknown call
targets remain unknown. No recursion over
the call graph or path enumeration; bounded identity count ensures finite
propagation even in cycles. Actual guest resource accounting is unchanged.

## Entry projection and internal costs

An agent consuming only Main's transitive report need not receive every
function's witnesses. Keep the complete default report and use the same
validation, graph, propagation and entry witness in the explicit
`--entry-only` projection. JSON identifies it with `entry_only: true`
and an empty `functions` array. This does not change the language,
eligibility, runtime authority or billing. Invalid unused declarations
still produce diagnostics. Use the same compact installed native
contracts, decoded lazily into a process-wide bounded read-only cache
with per-inspection memoization; host declarations and unresolved keys
never populate it. Allocate channel findings at their bounded counts.
All three changes preserve the corrected default report and are
measured separately.

## Validation and graduation

Test a Result handled internally, a missing granted file versus a denied
read or operation-specific size limit, dynamic/literal/custom and forwarded
codes, original sites, recursive/callback/unused closures, long chains,
identity truncation, repeated deterministic output, prepared descriptor
ownership and replay parity. Legacy checker and executor tests remain
independent oracles. Check native, JS/WASM, WASI, race, and combined tags.
Compare matched inspection time/allocations (including large call graphs),
warm execution and existing binary-size gates before recommending release.
A successful prototype does not justify extending inference to escape
analysis, callback specialization, host-declared failure contracts, or
catching terminal errors. Those remain separate decisions.
