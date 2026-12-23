# 001 · Local discovery for Go and Markdown

**Decision owner** — Project maintainer. The owner selected TurboContext as the project name and Go and Markdown as the first-release scope. Release approval remains open.

## Problem

Repeatedly starting Go tools and rereading large manuals slows concurrent investigation. A wrong caller or stale standard costs more than a slow lookup. Developers and agents need a cheap way to locate and check primary evidence.

## Proposed delivery

Distribute one Go command. Use the editor or direct gopls for a single known position. For repeated work reuse a flat passage index, forward and reverse document links and one gopls process per selected snapshot. Preserve source locations. Reject ambiguous or changing results. Keep graph experiments out of the default command.

| Alternative | Trade-off |
|---|---|
| Targeted direct reads and fresh gopls | Strong baseline, easy to verify, repeated process startup |
| Share without invalidation | Six silent wrong results in the peer-edit trial |
| File notifications | Faster in the controlled trial, needs proof around dropped events and project changes |
| Precompute a Go graph | Extra setup and maintenance. Go identity still needs semantic verification |
| Full graph extraction | Worth studying for exploration. The tested Markdown component lost citation detail |

## Acceptance and rollback

Use the [release gates](../project/implementation-plan.md#release-gates) and [recorded results](../evaluation/token-efficiency-results.md). Require equal exactness at the same evidence budget and a measured benefit for repeated work. On missing tools, incomplete scope or suspected stale state, stop the process and return to direct lookup. No server installation, global settings, model calls or repository changes are required for lookup.

## Exclusions

The MVP has no additional programming languages, plain-text or HTML ingestion, persistent stores, unsaved editor buffers, hosted services or generated relationship summaries.
