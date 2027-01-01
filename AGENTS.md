# Nutria contributor guidance

## Language feature design gate

Before adding or removing a language feature, answer these questions in the design issue, ADR, or pull request. This applies to syntax, semantics, standard-library APIs, and execution behavior. A proposal should solve an observed application problem rather than introduce a feature simply because another language has it.

| # | Design question |
| - | --------------- |
| 1 | What real application problem motivates this feature? |
| 2 | Can existing language constructs solve it adequately? |
| 3 | How have other languages approached this problem? |
| 4 | What is the smallest useful version? |
| 5 | Does it preserve locality and readability? |
| 6 | Does it introduce exceptions to existing language rules? |
| 7 | Can the checker reason about it? |
| 8 | Can the effect inspector describe it? |
| 9 | Can its resource consumption be accounted for? |
| 10 | Can its failures be diagnosed and reproduced? |
| 11 | Can it be tested independently and exhaustively where practical? |
| 12 | What experimental evidence justifies making it permanent? |

Use existing constructs first. Identify tradeoffs, alternatives, and unanswered questions explicitly; do not treat an unknown as a passed gate. For removals, consider existing programs, diagnostics, and migration or compatibility implications. Prefer a small, reversible experimental slice when evidence is missing, with independent correctness oracles and matched benchmarks where applicable. Keep experimental and permanent features distinct: a successful prototype is evidence for a graduation decision, not automatic approval to ship it.

Record the reasoning and evidence before committing to permanent behavior. If the answers reveal a simpler solution or insufficient benefit, narrow, defer, or reject the proposal.

## Project positioning

Use the following canonical wording in public-facing project descriptions and
taglines. Preserve it verbatim unless the maintainer explicitly changes it.

- **Description:** Nutria is a small programming language for building automation whose behavior can be understood, tested and controlled, whether written by humans or AI agents.
- **Tagline:** Build tools you can reason about.
