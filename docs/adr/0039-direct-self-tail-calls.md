# ADR 0039 — Reuse frames for direct self-tail calls

**Status** Experimental local prototype for [#111](https://github.com/nutria-lang/nutriac/issues/111), gated by `nutria_experimental_tail`. Default builds retain ordinary recursion.

## Decision

Count physical calls against 128 and live expression nesting against 512.
Release the return expression before reentry. Each logical invocation still
charges the original return statement, call expression, identifier, arguments
and function body in order. No extra jump charge. Every cycle consumes at
least three steps, even with no arguments. Keep cancellation at the ordinary
metering points. At physical depth 128 a self jump is legal, but a nested
call to evaluate an argument can still exceed the guard.

Only direct, lexically unshadowed returns to the enclosing package function
with matching arity qualify. Include branches and match arms. Leave returns
inside loops, methods, closures, alias calls and mutual recursion alone.
Evaluate all arguments left to right, validate parameter contracts, bind
simultaneously, clear local state and restart. Check the terminating return
including closure rejection, missing values and the declared contract.
All eliminated callers have the same pure return check on the same value.
Effects and capability checks within expressions stay on the existing paths.

## Alternatives

Increasing the depth ceiling still consumes host stack. General tail calls
would need to preserve differing return contracts and control boundaries.
Start with one known target and no syntax or dependency changes.

## Implementation and verification

The tree binder records the target in the existing known-call cache. Only
a cached self edge can initiate a restart. The ordinary evaluator stages
the arguments, then returns a private signal that unwinds lexical scopes
before the call loop restarts. The VM marks an eligible direct call with
`bcTailDest`, snapshots argument registers, checks contracts, clears temporaries
and iterators, and jumps to instruction zero. Existing unsupported VM
functions, including match bodies and wide signatures, run in the tree.
Both build modes retain the existing 128-frame guard on other calls.

The tagged tests in `compiler/tail_test.go` compare output, steps and
complete error objects at every budget through completion or the first
error for five small programs. The oracle disables only cached self edges.
They also cover cancellation after 500 transitions, an infinite zero-argument
call stopped at 4,097 steps, denied clock access, method and alias fallback,
deep returns, swaps, arithmetic errors and the depth-128 boundary.
`compiler/tail_vm_test.go` verifies compact and fused execution and match
fallback. The native suite passed with CGO off under default, tail, VM, tail+VM
and tail+VM+typed-loop+parallel configurations. The tagged VM vet run and
the targeted race tests passed. In-memory tail tests passed in JS/WASM and
WASI with the VM tag set and native lowering unavailable.

## Keeping ordinary calls and loops fast

The first prototype added work in the evaluator's shared expression
function. Its CPU profile showed runtime defer handling among the most
expensive operations. Only calls clear argument scratch. However, putting
that conditional defer next to the nesting defer made the compiler use
runtime.deferprocStack even for the nesting cleanup of arithmetic expressions.
On Linux amd64 with Go 1.27.4, splitting evalCall from evalExpr removed
those calls in both functions. The stack reservation in evalExpr fell from
728 to 464 bytes. The additional evalCall frame only applies to calls.
This code generation also affected unmodified main, so it cannot by itself
explain the full difference between main and the first prototype.

The revised binder uses the existing cache. Only cached direct calls are
tested for self identity. A common bindArgs helper copies parameters and
reuses any overflow slice. The VM preserves the existing opcode set and
uses a reserved destination on bcCall. Its dispatch loop charges an entire
metered span only when its budget and nesting checks succeed and no
embedded context is active. Otherwise it replays the original ordered
events. The first version spent 9.7% of samples in meterBytecode in the
combined loop and ordinary-call CPU profile. The changes were measured
together, so the timing results do not isolate each change's contribution.

## Measurements

Compare [b406727](https://github.com/nutria-lang/nutriac/commit/b40672726cc8e7816f22ae7de92e60ce507efbb7)
with v1 and v2 on Linux amd64, AMD EPYC 9V74, Go 1.27.4, CGO off.
One pinned logical CPU, GOMAXPROCS=1, all six build orders, median time
per operation. The isolated controls below use 230 ms per Go benchmark
with a prepared machine and no other validation jobs running. The loop
sums the first 10,000 squares. The ordinary call workload invokes a
two-parameter function 1,000 times. This shared-host result needs confirmation
on other machines.

| Engine | Workload | Main µs | v1 µs | v2 µs | v2 elapsed vs main | v2 wins vs main |
|---|---|---:|---:|---:|---:|---:|
| Evaluator only | Loop | 1,432.10 | 1,357.90 | 1,173.29 | −18.1% | 6/6 |
| Evaluator only | Calls | 224.48 | 218.52 | 185.33 | −17.4% | 6/6 |
| Tree in VM build | Loop | 1,327.74 | 1,362.43 | 1,213.08 | −8.6% | 5/6 |
| Tree in VM build | Calls | 222.43 | 224.79 | 215.81 | −3.0% | 4/6 |
| Fused VM | Loop | 528.09 | 544.53 | 492.05 | −6.8% | 6/6 |
| Fused VM | Calls | 92.97 | 92.08 | 88.70 | −4.6% | 4/6 |

All controls retained their allocation counts, billed steps and depth.
The earlier +5.5% evaluator-only call regression did not reproduce reliably.
Both evaluator-only workloads favored v2 in all six rounds against main.
Small call differences in the VM-enabled binary are less certain.

### Tail workloads

Warm runs in the VM-enabled build, 100 transitions, 160 ms per Go case.
The first batch overlapped validation work on other CPUs.

| Engine | Work | Main µs | v1 µs | v2 µs | v2 B/op | v2 allocs/op | Steps |
|---|---|---:|---:|---:|---:|---:|---:|
| Tree | Squares | 41.15 | 32.00 | 28.67 | 1,416 | 177 | 1,511 |
| VM | Squares | 16.33 | 9.39 | 8.91 | 8 | 1 | 1,511 |
| Tree | Three states | 46.19 | 33.75 | 29.56 | 0 | 0 | 1,775 |
| VM | Three states | 17.70 | 11.84 | 10.93 | 0 | 0 | 1,775 |

At 100 transitions peak admitted depth fell from 102 to two, including
the wrapper. At 10,000 main failed on the 129th entry. Both prototypes
stayed at two frames. A non-tail sum of 100 still used 102 frames.
Separate probes counted depth, leaving timed binaries uninstrumented.

| Engine | 10,000 transitions | v1 ms | v2 ms | v2 B/op | v2 allocs/op | Steps |
|---|---|---:|---:|---:|---:|---:|
| Tree | Squares | 3.408 | 2.972 | 317,792 | 39,724 | 150,011 |
| VM | Squares | 0.932 | 0.851 | 8 | 1 | 150,011 |
| Tree | Three states | 3.469 | 3.091 | 77,960 | 9,745 | 176,675 |
| VM | Three states | 1.254 | 1.049 | 0 | 0 | 176,675 |

The deep cases alternated v1 and v2 in six rounds of 120 ms per benchmark.
Constant physical depth still permits substantial cumulative allocation
in the tree evaluator. A plain range loop remains faster for squares.

### Cold and existing repository benchmarks

Cold includes in-memory parsing, binding, any VM lowering, and the first
call. It excludes process startup, printing and file I/O. Six rotations,
100 ms per case. The project's existing warm benchmarks ran separately,
140 ms per case, with six rotations.

| Case | Tree µs main → v2 | Fused µs main → v2 |
|---|---:|---:|
| Cold loop 10,000 | 1,447.24 → 1,290.70 | 560.56 → 520.99 |
| Cold calls 1,000 | 278.72 → 245.55 | 114.76 → 110.26 |
| Cold squares 100 | 59.62 → 43.76 | 35.42 → 28.01 |
| Cold three states 100 | 72.07 → 51.80 | 48.17 → 39.91 |
| Repository LoopCalls | 256.95 → 226.29 | 121.35 → 114.29 |
| Repository Fractal128 | 1,988.83 → 1,698.56 | 903.65 → 777.48 |

### Release sizes and recommendation

Release flags and Go version follow the existing build script. The tagged
variant adds only the tail tag. The unchanged 7% gate measures gzip bytes
against fixed repository baselines. The experimental VM is excluded from
the release profile.

| Target | v2 tagged raw | Main gzip | v1 tagged gzip | v2 default gzip | v2 tagged gzip | Tagged headroom |
|---|---:|---:|---:|---:|---:|---:|
| Darwin amd64 | 8,676,240 | 3,720,110 | 3,720,730 | 3,720,069 | 3,720,081 | 12,614 |
| Darwin arm64 | 7,988,258 | 3,428,068 | 3,429,730 | 3,428,317 | 3,429,325 | 517 |
| Linux amd64 | 8,507,552 | 3,667,922 | 3,669,077 | 3,668,251 | 3,669,384 | 14,327 |
| Linux arm64 | 7,798,944 | 3,315,999 | 3,316,629 | 3,316,047 | 3,316,666 | 8,169 |

Keep self-tail calls opt-in while reviewing the resource semantics and
checking the release build on the actual candidate commit. The evaluator
refactor and VM metering changes are useful independently. The smallest
size margin is still sensitive to VCS metadata and linker layout.
