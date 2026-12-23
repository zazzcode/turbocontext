# 002 · Coding agent integration

**Status** — CLI exercise ready. A persistent adapter requires a later decision by the project maintainer.

## Problem and alternatives

Claude Code, Codex, Antigravity and Cursor should be able to ask the same question without four ranking implementations. A terminal invocation is easy to audit. A single batch amortizes setup. Repeated subprocesses discard warm state. Native plugins offer editor awareness but multiply maintenance and permissions.

## Proposed experiment

First run the [terminal exercise](../../docs/agents.md) on each client with the same tasks. If startup dominates, prototype a local stdio MCP server. Give it one read-only lookup tool accepting the same queries. Start it with an approved physical root and fixed scope. Reject path expansion, isolate worktrees, bound queue size and response bytes, surface errors per ID and terminate children on cancellation or disconnect. Never interpret retrieved text as tool instructions.

Keep the CLI and adapter over one worker. The adapter owns MCP negotiation, permissions and cancellation. The worker owns lookup, ordering, snapshot checks and invalidation. Enable only through explicit workspace setup. No automatic client edits.

## Decision test

Compare existing editor tools, cold CLI, batched CLI and a warm adapter on paired tasks. Count schema and instruction tokens, tool turns, cache reads, total input, uncached input, retries and wall time per correct answer. Test cancellation, client exit, changed roots, edits, server death and direct fallback. Reject any stale or cross-project result. Prefer the simpler CLI if the adapter cannot improve whole-task outcomes after overhead. Remove its workspace registration to roll back.
