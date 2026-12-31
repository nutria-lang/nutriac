# 0058: Expand machine-readable contracts for agent discovery

**Status:** Proposed, issue [#117](https://github.com/nutria-lang/nutriac/issues/117).

## Decision

Build on [ADR 0046](0046-native-api-descriptor-pilot.md). Keep the installed
binary authoritative for native API discovery through `nutria doc`; keep
program-specific inspection in `nutria inspect`, with a shared contract-shape
vocabulary as the latter grows. Do not introduce new language syntax, general
generics, provider dependencies, or a second handwritten registry.

This slice extends the declarative source from seven enriched exports to 34
of 115 across build profiles: all JSON and Result APIs, four List transforms,
and the previous text/math pilot. Returns describe concrete values, bounded
unions, dictionary shapes, opaque documents, streams, and bounded relationships
to guaranteed arguments. Unknown dynamic results remain explicitly unknown;
relationships are not permanent element-kind proofs. A Result is data and
neither error codes nor schemas grant authority.

Keep schema-v1 additive and preserve installed registration, legacy signature
and argument rules. Explicitly distinguish failure enumeration from fatal
diagnostic examples, capability requirements from active authority, and built
availability from runtime restrictions. Experimental exports stay gated.

This is discovery only. Checker/embedding consumption of new relationships and
program inspection/schema projection are separate tested slices. Symbolic
resource contracts and accounting remain in #121, precise failure taxonomy in
#120, and typed JSON lifecycle in #119. A pinned agent-effectiveness evaluation
remains required to complete #117.

## Encoding experiment

Prototype both interned JSON facets and whole-contract pools local to each build.
They shorten lookup rows but add decoding code and did not reduce the compressed
release binary relative to equivalent inline, pre-encoded JSON. Retain the
simpler schema-v1 representation for this pilot; avoid copying entire doc rows
when extracting display signatures. Revisit a compact layout before migrating
the remaining 81 exports if measurements justify it. Neither prototype
changes runtime enforcement or increases the release size caps.

See [measurements](../performance/native-descriptor-expansion.md).
