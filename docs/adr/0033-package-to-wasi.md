# ADR-0033: Source-only package to WASI command

**Status:** Experimental, local branch only.

**Source:** [#95](https://github.com/nutria-lang/nutriac/issues/95).

## Context

The Playground runs the Nutria interpreter in JS-targeted Wasm. Users need a portable command artifact that can run independently of the source tree or a separately installed Nutria CLI, especially for bounded agent-policy workloads. Native Wasm lowering is an independent performance project.

## Decision

Use the existing checker to capture only the transitive source graph, normalize paths against the same canonical entry root, and validate the captured snapshot again against an immutable virtual filesystem. Embed those exact bytes in a generated Go WASI Preview 1 command with pinned Go 1.27.4. Do not execute guest code at build time. Do not bundle input data or infer capabilities. Backend activation is a private build tag; no new command is exposed by the ordinary Nutria CLI. The generated command reuses the native CLI's strict policy parser and diagnostic renderer. Build with fixed target, trimpath and deterministic linker flags, with atomic no-overwrite publication.

Separate package imports and runtime data; both the outer WASI host restriction and inner exact-file grants are required. No baked-in grants. The launcher chooses runtime limits and options before `--`; everything after is guest input. The runtime accepts source-only packages, stdin/stdout and read grants in v1; no live net/env/clock, arbitrary process execution, or writable filesystem. Use the existing logical-step and output limits plus independent host limits. See the [experiment README](../../experiments/package-wasi/README.md) for security constraints and commands.

## Alternatives considered

- Compile the entire dynamic language to Wasm: greater complexity, separate typed IR performance experiment. Not required for portable packaging.
- Include the project directory or embed preapproved grants: can inadvertently ship private data and overbroad authority. Reject both.
- Expose general Wasm function exports/component ABI: useful for resident hosts but requires value and capability interface design; defer.
- Ship a prebuilt Wasm template and patch source data: could avoid user Go toolchain and reduce packaging time; requires reliable data-segment construction/version binding. Defer until cost/benefit is known.

## Consequences and evidence

The proposal introduces deployment portability, **not a compute-speed improvement**. The same reference interpreter executes the same operations. Host engines need a new instance; native process launches, cache-populated Wasmtime process launches and cache-disabled Wasmtime compilation are distinct measurements. An uncached compile is not a cold disk measurement; no resident engine/fresh-instance benchmark is claimed.

Dec 23, 2026: M1 ARM64, Go 1.27.4, Wasmtime 52.0.1, seven randomized paired process launches per case, exact stdout checked each time. Benchmarks use released Hello World and three-order Sales Report, plus the pinned agent receipt fixture in the experiment. `cache=y` was deliberately populated before timing, `cache=n` disables compiled-code reuse. Times include process launch and the measurement wrapper; RSS is total peak host resident memory, not Nutria allocation traffic or guest linear memory.

| Workload | Native v0.50.0 median | Wasmtime populated cache | Wasmtime disabled cache | Native / cached / uncached peak RSS (MiB) |
|---|---:|---:|---:|---:|
| Hello World | 11.95 ms | 82.37 ms | 1803.64 ms | 11.39 / 56.08 / 252.42 |
| Sales Report | 13.62 ms | 84.31 ms | 1762.76 ms | 11.98 / 56.09 / 253.30 |
| Agent receipt | 12.60 ms | 84.07 ms | 1636.16 ms | 11.70 / 56.09 / 249.53 |

Portable artifact sizes (raw / gzip-9, bytes): Hello World 7,866,063 / 2,139,908; Sales Report 7,867,578 / 2,140,460; receipt 7,866,732 / 2,140,093. No `.cwasm`/host-specific code-cache bytes are included. A source-path relocation yielded a byte-identical receipt module. Native vs virtual-loader exact step counts: Sales Report 104, current receipt 61, stale receipt 41; real Wasmtime agrees, including failure one step before completion.

The final agent command took 6.48 s to build with a fresh isolated Go compiler cache (one run), and 229.57 ms median with a populated Go cache (five runs), all byte-identical. Node 24.6.0 Preview 1 ran the exact same artifact bytes and matched success output, 104/61 step counts, and nonzero denial exit. It is an interoperability spot check, not a security comparison. The native CLI's matched stripped Darwin ARM64 builds (no VCS metadata) grew from 7,988,082 to 7,988,130 raw bytes (+48); deterministic Go gzip level 9 changed from 3,427,936 to 3,427,905 bytes (-31). No native CLI feature was enabled; this is not the complete signed release-size gate.

Native and tagged Go suites, vet, targeted race tests, normal-WASI collection tests, default Playground cross-build, full Wasmtime integration harness and manual JSON-stream stdin smoke passed. The one-step-short case matches the native partial stdout exactly (the JSON text was emitted before charging for the final newline).

No claim of production hardening, cross-architecture reproducibility or secure Node WASI isolation. In particular, the WASI prototype uses pinned Go's descriptor open functionality; the trusted launcher must restrict host data mounts against blocking special-file substitution. A future production design should address descriptor-relative stat/nonblocking semantics and verify other WASI engines' behavior. Preserve the native release size gate and remeasure any proposed default changes.

## References

- [ADR-0017: Exact file grants](0017-exact-capability-grants.md)
- [ADR-0021: Typed-loop specialization](0021-typed-loop-specialization.md)
- [WASI experiment](../../experiments/package-wasi/README.md)
- [Wasmtime CLI](https://docs.wasmtime.dev/cli-options.html)
