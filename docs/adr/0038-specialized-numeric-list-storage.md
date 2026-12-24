# ADR 0038: Investigate homogeneous numeric backing for existing mutable Lists

**Status:** Proposed following an isolated feasibility experiment; no
production representation or runtime behavior change. ADR 0037 is reserved
for the independent conditional callback experiment.

**Source:** Baseline [f0260d2](https://github.com/nutria-lang/nutriac/commit/f0260d2a4197b0e08f45b319a47759a5b7f941da);
related [#91](https://github.com/nutria-lang/nutriac/issues/91) and
[#94](https://github.com/nutria-lang/nutriac/issues/94).

## Context

Existing Lists are mutable aliased objects backed by `[]any`. Typed numeric
kernels produce boxed values, and numeric JSON decoding retains boxed
elements. Memory traffic dominates some real data workloads. A representation
change is not just a kernel optimization: roughly 75 List-specific direct
backing accesses span the evaluator, JSON, native modules, REPL, embedding,
and typed/parallel execution. A partial storage substitution would make
these paths disagree about contents and length.

## Proposed decision and integration order

Keep one language-level mutable List type; introduce no new syntax or
observable type. First introduce an internal logical storage abstraction
with unchanged boxed representation and verify accessor performance and
all semantic boundaries. Then experiment with compact homogeneous finite
Int or Float backing (raw 64-bit values plus a kind), starting with typed
numeric Map outputs. Treat flat numeric JSON arrays as a subsequent producer
experiment, not a reason to redesign the entire JSON parser.

- Preserve the List object's identity and all aliases. Mutations with an
  incompatible kind demote the same object to boxed storage exactly once
  after existing validation and budget checks. No Int/Float coercion,
  unsafe interface construction, loss of signed zero or fabricated values.
- Logical length/index/iteration must access current values; mutations keep
  existing replacement/sorting/resizing/iteration rules. Slice/Reverse
  copies remain independent, equality/membership, nested lists, formatting,
  JSON, REPL and host conversions remain identical.
- Direct typed reads and raw outputs must remain speculative and read-only
  until successful completion, with same ordered output, first diagnostic,
  exact steps, cancellation and guarded replay. Logical resource and
  collection limits remain independent of physical backing.
- Benchmark the accessor-only slice and the subsequent compact producer
  separately against unchanged main. No default activation until all
  supported profiles, race/alias/mixed-kind tests, real workloads and
  fixed release-size bounds pass.

## Feasibility evidence (not an integrated List implementation)

Apple M1, Go 1.27.4. Exact 53,940-value [Kaggle Diamonds](https://www.kaggle.com/datasets/shivam2503/diamonds)
price projection (260,425 B JSON, SHA256
`b52c9c8b3d68b12665c08401990b4c2445ca2edd548a180c7eca0e089294f8b3`).
Three 150-ms samples, median allocation measurements. Every decoded input
value and 53,941 decoder steps matched. The probe uses the same Go
`json.Decoder.Token` mechanism and a reduced flat-numeric-only control flow;
the full parser and List consumers are not yet integrated.

| Workload | B/op current → probe | Allocations current → probe |
| --- | ---: | ---: |
| Actual Int JSON decoder | 6,078,990 → 3,037,995 | 161,858 → 107,918 |
| Square output backing, existing boxed typed chunk versus specialized checked one-op raw kernel | 1,299,904 → 434,241 | 53,942 → 2 |
| Separate bounded per-operation scalar box cache | 1,299,900 → 961,594 | 53,942 → 11,654 |

Estimated retained representation payload on the decoded prices:
950,272 B boxed interface-slice capacity plus 431,520 B scalar boxes
(1,381,792 B), versus 442,368 B raw compact backing capacity, about
68% smaller. This excludes headers, allocator overhead and GC effects,
and is not peak RSS. JSON B/op measures cumulative allocations. Kernel
probe is not a complete Map/ParallelMap or a representation-only timing
comparison. Wall-clock samples on this dataset were inconsistent under
machine activity: no production throughput claim. Aliasing, incompatible
type demotion, signed zero, checked overflow rejection and exact value/step
tests passed in the isolated probe only. Binary-size integration cost
remains unknown; the current release does not change.

## Alternatives considered

- A partial replacement of producer backing while retaining direct consumers:
  rejected because consumers would observe different logical lists.
- Safe Go conversion of contiguous raw scalars into `[]any`: each concrete
  scalar must still be boxed; unsafe interface forging or pointer wrappers
  would change semantics or depend on undocumented layout.
- Bounded box reuse: useful on repetitive outputs like sorted price squares,
  but high-cardinality unique synthetic prices had no allocation reduction
  and slightly worse latency. Not a substitute for raw storage or a general
  optimization without stronger evidence.
- New immutable arrays/typed List syntax: not warranted for this
  implementation-only investigation.

## References

[ADR 0034](0034-hybrid-executor-selection.md),
[ADR 0035](0035-referenced-slot-bridge.md),
[ADR 0032](0032-graduate-collection-transforms.md).
Benchmark and probe harness retained separately from the production tree.
