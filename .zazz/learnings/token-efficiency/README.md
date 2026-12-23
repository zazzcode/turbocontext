# Token efficiency when working on Zazzles

> Historical record from Zazzles. For the current tool see the [CLI reference](../../../docs/cli.md) and [four-client pilot](../../../docs/agents.md).

**Keep direct Go discovery with gopls.** For repeated questions in the same checkout, reuse a flat
index of passages. A shared gopls process is worth pursuing only with reliable change notifications
and a check for edits before returning an answer. Silent reuse gave convincing but stale references.

**Use a small link index selectively.** It can answer “which guides point to this rule?” quickly.
Ordinary Markdown search found the same sections without it. Keep the lightweight Go graph as an
experiment. The Graphify component tested here dropped locations required for exact citations.

**No model input saving has been demonstrated.** In the full-quality comparisons the agent would
have received identical evidence. A faster tool and fewer internal searches can still send the
same number of tokens.

These conclusions come from local December 2026 research on Zazzles itself. The author read the
source when preparing the answer keys. No model participated in the offline comparisons. The
[measurements](../../evaluation/token-efficiency-results.md) separate questions from repetitions,
setup from reuse and internal output from visible answers.

## What to read

| Question | Evidence and interpretation |
|---|---|
| Why did the first graph comparison look promising? | [What the direct wrapper changed](discovery.md#why-the-wrapper-matters) |
| Can a graph help find a standard or check who cites it? | [Searching Markdown](discovery.md#standards-and-other-markdown) |
| Can a worker trust a Go answer after another worker saves a file? | [The stale reference](discovery.md#the-stale-reference) |
| How could three coding clients use the same lookup? | [Proposed integration and client checks](agent-integration.md) |
| Which inputs were frozen, and did one binary work in different layouts? | [Evidence and portability](evidence.md) |
| What would count as a real token saving? | [Measurement boundaries](discovery.md#measuring-input) |

This is research for agents navigating the Zazzles repository. Code Scan's
[target repository graph](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/architecture/repository-graph.md) answers a different question.
The [startup rules](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/AGENTS.md) and [Go navigation guide](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md)
still govern agent behavior. The proposed integration has no effect on installed clients.
