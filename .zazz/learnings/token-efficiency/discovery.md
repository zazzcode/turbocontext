# What helped an agent find evidence

**The useful unit was a complete answer with a source location.** For a rule, that might be a
heading and the paragraph that states the exception. For a Go call, it is the resolved declaration
and, where requested, its references. A short answer that silently loses one location can cost a
second search or lead the agent to edit the wrong file.

## Why the wrapper matters

The early discovery comparison depended heavily on the search phrases. Searching the same corpus
without selected phrases reduced both routes to one exact answer in sixteen. A speed comparison
with the right words already supplied therefore describes one step of the agent's job.

In the [fixed-key pilot](../../evaluation/token-efficiency-results.md#named-test-pilot), each graph
removed a declaration search. The apparent output saving disappeared when the direct route kept
intermediate output internal too. The next experiment asked the worker to find the passage itself,
locate its owning index entry, resolve test names and sometimes trace a helper.

That [broader trial](../../evaluation/token-efficiency-results.md#contract-discovery) exposed the
difference between a relationship and a citation. The same test can support two criteria under the
same heading. A section-to-test edge can describe that relationship correctly and still lose the
second line. Graphify retained the earlier mention in three such cases. A slash-qualified subtest
also lacked a parent declaration edge. The tested component had no fallback. A future resolver
could keep every occurrence and fall back to a direct lookup when an edge is absent.

A test name in prose plus a verified declaration establishes identity. It does not prove the test
ran, covers the behavior or still enforces the rule. An ambiguous name needs more context. An
absent test may be planned work. Both outcomes are worth returning explicitly.

## Standards and other Markdown

Start with the task table in [AGENTS.md](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/AGENTS.md) and the
[standards index](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/standards/index.yaml). They describe applicability. The flat index can
then locate a heading inside the relevant material. In the [Markdown comparison](../../evaluation/token-efficiency-results.md#markdown-navigation)
both methods located the same passages.

The interesting operation was looking in the opposite direction. For example,
[Execution Records](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/agent-execution-discipline.md#execution-records) is referenced by
both the [orientation](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/zazzles-agent-orientation.md#working-protocol) and the
[worktree guide](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/worktree-setup.md#deliverables-directory-policy). An agent revising
that section can ask for the two referring lines before deciding what else needs review. The
direct route searches resident text. The graph groups those lines by the target file and anchor
when building the index. That made the repeated lookup faster, with the same answer length.

Keep that operation optional. A link documents a relationship, not an instruction to load another
file. Following every link increases context and defeats the repository's selective reading policy.
An unlinked rule can still apply. An empty list of explicit links cannot establish that nobody
depends on a rule.

## The stale reference

In the [peer-edit trial](../../evaluation/token-efficiency-results.md#peer-edits), another file
changed which helper it called. The new name had the same length and the file kept its modification
time. Both helpers still existed in their original locations. A language server that missed the
save returned the old caller set without an error. Checking the spelling of the declaration alone
would have accepted it.

A second failure can occur even with reliable notifications. The files can change after retrieval
but before a result is handed back. The experiment deliberately changed a declaration at that point.
Comparing path and content snapshots caught the change, and the worker discarded the entire batch
and retried. This protects the tested publication window. It cannot guarantee that files remain
unchanged after the answer arrives.

## Measuring input

There are three separate quantities.

1. Internal output includes candidate paths, raw declarations and language-server responses. A
   wrapper can consume all of it locally.
2. Visible output is the text returned to the agent. The offline scores count this text using
   O200k. Counts from different answer formats are not directly comparable.
3. Total and non-cached model input come from usage records for the whole task. They also reflect
   tool descriptions, instructions, prompts, repeated context, follow-up turns and cache behavior.

For a future authorized trial, freeze new questions and private keys before running the agent.
Pair each client and model with its strongest direct control. Keep the tool inventory and task
scope comparable, record cache conditions, and charge misses, retries and corrections to the
numerator. Divide each input total by exact tasks. The research target is about 20% less of
**both** input measures with no loss of correctness and higher concurrent throughput. No offline
result here meets the evidence requirement for that claim.
