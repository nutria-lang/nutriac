# 0059: Complete native API contract coverage

**Status:** Proposed, issue [#117](https://github.com/nutria-lang/nutriac/issues/117).

## Decision

Complete the discovery surface from [ADR 0058](0058-agent-contract-catalog-expansion.md).
Every one of the 115 all-build exports (101 currently installed by regular
and accelerated builds) receives a contract. A type declaration gets a
type shape rather than a fabricated return. Extend the existing vocabulary
with ordered Tuple items, Set elements, opaque handles and typed text streams.
Preserve all v0.59.0 contract fields and values, arguments, signatures,
registration and experimental tags.

## Language-design checklist

1. Real problem: humans and agents need the same accurate interface for every
   API, including errors and effects, before they write automation.
2. Existing prose and argument masks lack return structure; extend the
   existing declarative metadata rather than introducing new syntax.
3. Other ecosystems use structured API descriptions and separate execution
   permissions; Nutria's own existing schema is the compatibility baseline.
4. Smallest useful slice: native discovery only, including explicit unknowns.
5. Maintain locality: one source row per export, with generation and parity
   checks; no second handwritten signature table.
6. No new language rules. Type symbols and streams describe real existing
   distinctions, not newly expressible language types.
7. Checker behavior is unchanged. Relationships are discovery evidence,
   not inferred facts about mutable runtime values.
8. Effect inspection remains authoritative; a descriptor never grants
   permission, and callbacks remain conservatively incomplete.
9. No new guest work or billed steps. Size and lookup benchmarks measure
   host metadata overhead; symbolic resource contracts remain #121.
10. Separate recoverable Result codes from fatal diagnostic examples; a
    forwarded Result cannot claim exhaustive caller-defined error codes.
11. Validate structure, reject missing entries, compare both source and
    installed profiles, pin legacy schema-v1 fingerprints, and test
    representative shapes and actual runtime behavior.
12. Release only within approved size budgets; measure inline and compact
    encodings before selecting. Agent-effectiveness evaluation and
    program-specific contract projections remain open in #117.

The generated full catalog marks enrichment coverage complete, not knowledge
of every dynamic return or failure. Experimental features are discoverable
only in the builds where registered. See [native documentation](../language/doc.md).

See [local measurements](../performance/native-contract-full-coverage.md).
