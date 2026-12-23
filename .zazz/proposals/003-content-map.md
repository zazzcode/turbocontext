# 003 · Content map

**Status** — Exploratory. The maintainer decides after the first release.

## Question

Can an agent move from a written rule to its callers and related material more accurately or cheaply than by composing direct searches?

## Candidate design

Index small passages from Markdown, plain text and static HTML. Give each a root-relative path, original line span, heading or ID when present, and a content generation. Keep a flat lexical index for candidate lookup. Maintain explicit forward and reverse links. Ask the relevant language adapter for semantic relationships only when a query needs them.

A verified reference must carry its resolver and source position. A document link must retain the original target and fragment. A mention by spelling stays a candidate until confirmed. Resolve duplicate anchors as ambiguous. Limit traversal depth, visited nodes and returned bytes. Replace incident edges after edits or rebuild the scoped map. HTML stays inert and local.

## Alternatives and trial

Compare direct searches, indexed passages plus explicit links, the experimental Go graph and an independently scoped Graphify route where available. Use fresh frozen questions spanning cycles, duplicate names, missing anchors, renamed files, script text and identical symbols in different languages. Charge build time, update cost and memory as well as latency. Score complete paths and wrong edges per answer. Keep the flat route if a graph cannot improve multi-hop answers at equal precision. See [historical findings](../learnings/token-efficiency/README.md).
