# Proposed discovery integration for coding agents

**Offer one local lookup interface with a shell fallback.** Keep a flat index for passage
search. Add explicit Markdown links for navigation when needed. Reuse gopls inside a session
only when the caller can detect edits and invalidate stale results. These are design choices
for a future implementation. No client has been configured or tested by these experiments.

The [agent tool guide](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/agent-tool-integrations.md) owns worktree settings.
The [Go navigation guide](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md) owns client setup. The design below
uses the capabilities described in those guides. Availability needs verification in each
actual client.

## Smallest useful interface

The [local prototype](evidence.md#portability-checkpoint) accepts a batch on standard input. One process can answer
concurrent requests against the same saved checkout and stop when its input closes. A shell
client can send one batch per invocation. A future optional stdio MCP adapter could keep the
same worker alive between turns where a client supports it. Keep the adapter thin and measure
the input cost of its tool schema before enabling it by default. No network listener is needed.

| Proposed request | Input | First response |
|---|---|---|
| `find` | Plain question and optional area | Best section, path, heading line and a short relevant excerpt, or an explicit tie or miss |
| `links` | A returned section and direction | Local destinations or referring lines, preserving each occurrence and fragment |
| `definition` | Saved source path and position | Verified Go name, declaration path and position |
| `references` | Verified declaration | Caller locations with the declaration marked separately |
| `read` | Prior result and bounded range | Requested source lines, including continuations needed to interpret the rule |

The prototype returns request IDs, status and relative citations. A client adapter would also need a checkout generation.
Keep raw matches, server logs and intermediate candidates local. Return a truncation flag
and a continuation cursor when a result exceeds the requested limit. Bind cursors to the
generation. Do not present a partial reference set as complete.

For example, an agent checking a change to concurrency tests could locate
[Concurrency](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/standards/testing.md#6-concurrency), read the worker-pool requirement,
then follow its [verification link](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/docs/contributing.md#verification). An agent
updating the rule could request incoming links instead. No recursive expansion is needed.
A link is evidence of a citation. Applicability still comes from the
[task table](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/AGENTS.md#load-context-by-task) and [standards index](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/standards/index.yaml).

## Client entry points

| Client | First integration to try | What to verify before relying on it |
|---|---|---|
| [Claude Code](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md#claude-code) | Use the local batch command for documents. Prefer the existing Go plugin when the agent can query it. Use the batch Go path when plugin evidence is unavailable. | A real agent lookup returns the assigned root for both a definition and references. A saved peer edit changes its answer. Avoid starting a second server for the same operation. |
| [Codex](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md#codex) | Invoke the batch command from the assigned checkout. Compare it to direct gopls commands. Consider a session-scoped stdio adapter only if reuse across turns warrants it. | Check the physical root, module, command output, error stream and writable private caches. Verify both clean and edited reference sets. |
| [Antigravity](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md#antigravity) | Try the agent's own navigation surface. Use the workspace terminal for the batch command where available. | Demonstrate the agent can obtain citations. Editor navigation alone leaves this pending. If neither surface is available, report that limitation. |

An editor may include unsaved buffers. The measured worker reads saved files only. Keep
those modes explicit and decline to combine results from different snapshots. A terminal
invocation that exits after one question cannot retain a warm server for the next turn.

## Freshness and failure handling

1. Bind one worker to the physical worktree, HEAD, module and build configuration. Refuse a
   wrong root or out-of-scope URI. Limit reads to the approved source and documentation
   manifest. Avoid credentials, private ledgers, generated reports and other checkouts.
2. Compute a generation from paths and bytes. Refresh Markdown postings and both link
   directions for changed sources and targets. Include additions, removals and renames.
   Equal sizes and timestamps cannot prove that contents match.
3. Serialize refreshes between batches. For saved Go files, send create, change and delete
   events to the local server before dispatching new requests. Restart for uncertain event
   delivery or changes to the workspace, module, toolchain or build context. Never reuse
   an answer solely because the earlier declaration still exists.
4. Match concurrent replies by request ID. Translate Go byte columns to the negotiated LSP
   position encoding. Check paths, source ranges and expected identities. A timeout or a
   package-load failure is an error. Return ambiguity separately from no match.
5. Recheck the generation before publication. Discard a changed batch and retry once from
   a fresh snapshot. Return a stale status if changes continue. On server failure close the
   process and use a fresh direct lookup in the verified checkout. Stop on a root mismatch.

The [edit experiment](../../evaluation/token-efficiency-results.md#peer-edits) exercised
saved Go changes between requests and one change before publication. Refreshing an entire
production workspace, unsaved buffers, watcher loss and branch switches still need tests.

## Adoption checks

For each client, record the exact surface used and run the
[checkout probes](https://github.com/zazzcode/zazzles/blob/0a5f6042421947bd59ea2b5b1f3927f6a92b0066/.zazz/docs/gopls-setup.md#verify-the-checkout) through the agent.
Then try a standards lookup, a backlink, a duplicate test name and a peer edit in a
disposable module. Include a wrong-root rejection, timeout, restart and shutdown.
Compare returned citations to the direct path before measuring concurrent work.
Keep the existing direct route available by closing the worker and bypassing the adapter.

A useful speed result can justify a local prototype. A token-efficiency decision needs
the [whole-task input comparison](discovery.md#measuring-input) for that client.


## What to extract into a standalone project

Keep file selection, heading ranking, explicit links, request scheduling and response
format independent of a particular repository. Markdown search works without Go installed
when using a prebuilt binary. The Go backend discovers a local gopls only when requested.
Zazzles would own its source lists, required reading order and acceptance-block rules.
Those rules should not be compiled into the generic search engine.

The local experiment accepts `find`, `in`, `follow`, `definition` and `references` and
a batch of those operations. The bounded read operation, continuation cursors and client
adapters above remain design proposals. Start with the terminal command in an existing
session. Validate a heading and an incoming link against their saved sources before
trying the mixed Go and Markdown batch. Keep native Go navigation as the control.

An independent project would need a chosen module path and license, tests on an unrelated
real module, a documented interface version and a clean build on a second platform.
A versioned Go install and prebuilt archives are possible distribution paths. The first
portability checks cover synthetic projects only. They do not establish release readiness.
