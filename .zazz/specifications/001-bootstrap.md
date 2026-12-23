# 001 · Standalone prototype

**Owner** — Project maintainer. **Milestone** — Initial repository, no release tag.

## Scope

Import the saved-file Go and Markdown CLI, portable fixtures, public research source, historical evidence and Zazz workflow. Add a replaceable language resolver, client guide, two-project feedback process and a CI path that keeps documentation lint active. Preserve the source worktrees and private data.

## Acceptance record

| Criterion | Evidence |
|---|---|
| Resolve definitions and references across packages and edits | [Portable checks](../../portable_test.go) |
| Keep document lookup independent of gopls and expose ties | [Cases](../../testdata/portable/questions.tsv) |
| Reject repeated drift and invalidate equal-size edits | [Lifecycle tests](../../backend_test.go) |
| Support client trials with direct fallback | [Agent guide](../../docs/agents.md) and [initial checks](../learnings/pilots/README.md) |
| Retain earlier evidence without production dependencies | [Research module](../../research/README.md) |
| Verify the Markdown fast path and document safety | [Selector tests](../../tools/ci/main_test.go) and [linter tests](../../tools/mdlint/rules_test.go) |

Use the [verification gates](../standards/testing.md). Halt on leaked private material, an unexplained stale response or an unauthorized external operation. Live client trials, new language support and a tagged release are separate decisions.
