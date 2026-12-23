# Implementation plan

## Imported baseline

The CLI supports saved Markdown sections and links, Go definitions and references, ordered batches and restart on selected content changes. Public synthetic cases and the historical [measurement record](../evaluation/token-efficiency-results.md) establish different baselines. The next work is validation of the shipped path.

## Release gates

- Run the [test suite](../standards/testing.md) in a clean checkout and repeat on an independent Go module. Exercise ambiguity, missing servers, renamed files, build constraints, Unicode positions and overlapping edits. Block release on any silent stale result in scoped cases.
- Freeze fresh tasks and expected answers in both [pilot projects](../learnings/pilots/README.md). Compare the actual binary with direct gopls and targeted document reads. Include setup, retries and misses. Preserve exactness.
- Complete the [client exercise](../../docs/agents.md#acceptance-exercise) separately for Claude Code, Codex, Antigravity and Cursor before claiming support for each. Publish observed limitations even if client-specific work ships later.
- Verify module packaging, supported tool versions, license and attribution, read-only behavior, resource limits and documented failure paths. A human reviews the release decision and tag.

## After the first release

Decide whether repeated agent requests justify the local MCP adapter. Trial TypeScript and JavaScript next, then Python. Evaluate plain text, static HTML and cross-document maps independently. Each expansion needs its own cases and direct control. The public prototype does not imply a release date.
