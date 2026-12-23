# Pilot feedback and measurement

## Initial smoke check · 2026-12-23

The imported CLI located the expected task-context and branch-policy headings in both Zazzles and Zazzles Platform. Each run selected only `AGENTS.md` and sent two questions in one batch. The expected lines and file hashes were recorded locally first and the hashes rechecked afterward. The author had read both guides. This checks basic compatibility only. It provides no timing, token or client result.

## How much time might it save?

The earlier [Go comparison](../../evaluation/token-efficiency-results.md) measured 17.34 versus 2.81 exact tasks per second at four workers on repeated batches. That is 6.17× throughput in a specific driver. It returned the same 179.67 visible tokens per exact task. The portable CLI has different snapshot costs.

For planning, suppose repeated navigation takes 10–20% of elapsed time and that portion could accelerate by 6.17×. The idealized reduction is `share × (1 − 1/6.17)`, or roughly 8–17% before overhead. **5–15% less elapsed time** is a hypothesis for navigation-heavy work. A 30-minute task would save 1½–4½ minutes in that scenario. Throughput does not predict a single request's latency. Cold starts, retries and already-warm editor servers could erase or reverse any gain. There is no measured reduction in model input or cost.

## Next controlled trials

| Project | Candidate questions | Strong direct baseline |
|---|---|---|
| Zazzles | Find a governing standard, its referring guides and the declaration and tests for a Go helper | Known paths, scoped text search, bounded reads and current editor or direct gopls |
| Zazzles Platform (`zazzles-platform`) | Find a documented contract and its inbound links. Add Go questions when a representative module is available. | Same scope, current project guidance, targeted reads and Go tools when applicable |

1. Before testing, freeze new questions, selected files and hashes, revision, independent answer key, grading rules and budget. Keep grading data inaccessible to the answering agent. Separate known fixtures from unseen cases.
2. Compare direct navigation with the CLI on the same scope and evidence format. Rotate route order. Measure cold setup, warm work, single-user latency, four-worker throughput, failures, retries, ambiguity, missing material and a controlled peer edit in a disposable copy.
3. For authorized client trials keep model, tools, permissions, task and cache state comparable. Count all failed attempts. Record tool output separately from actual input, cached and uncached tokens reported by the client. Mark unavailable figures unknown. Include instructions, schemas, follow-up reads and corrections.
4. Block a recommendation on any silent stale answer or loss of exactness. For a token-efficiency claim use the historical target of at least 20% lower total **and** uncached input per correct task. Report wall time separately. Without real client usage records make only tool-level claims.

## Entry template

- Date, observer, project, revision, scope digest and private manifest identifier
- Client and version, model, tool versions, permissions and session lifetime
- Task mix, route order, independent cases, repetitions, edits and direct baseline
- Exact, wrong, stale, ambiguous, missing, failed and retried counts
- Setup time, p50 and p95 latency, end-to-end time, exact tasks per second and peak memory
- Visible tool tokens, measured total input, cached input and uncached input per correct answer
- Agent feedback, smallest failing example, proposed change, reviewer and retest result

Keep client records separate for Claude Code, Codex, Antigravity and Cursor. Publish only sanitized aggregates and examples cleared for sharing.
