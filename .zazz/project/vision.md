# TurboContext vision

Make finding the right context fast, even as a codebase grows. A developer should be able to ask which guidance governs a change, which code implements it and what else uses that code. TurboContext should return a small, inspectable map. Each connection should point to the source that supports it.

## What exists

Markdown headings and simple local links form a navigable document index in memory. Go definitions and references are resolved on demand through gopls. These are separate views today. A text mention cannot establish a Go relationship.

## Where to expand

1. Add TypeScript and JavaScript with project-aware symbol resolution, including aliases and re-exports. Follow with Python, where dynamic imports and uncertain types need explicit uncertainty.
2. Index plain text by paragraphs and line ranges. For static HTML use headings, IDs, visible text and local anchors. Preserve original line spans, skip scripts and styles, and never fetch assets or execute page code.
3. Join code and document locations with explicit, typed links. Distinguish a verified reference, a literal link and a possible mention. Offer a bounded neighborhood around a question, with a source position and freshness evidence for each edge.
4. Explore repository maps, change impact and multi-hop questions against the best direct route. Publish costs for building, updating and querying the map. Retire any optional layer that loses exact citations without a compensating use case.

## Relationship to Graphify

The overlap is graph exploration across code and writing. TurboContext prioritizes language-specific identity, precise saved-file locations and a small local answer. The earlier trial exercised a Graphify Markdown component only. It did not compare full products. Feature parity, inferred relationships, interactive visualization and a persistent whole-repository graph remain open choices. See the [map proposal](../proposals/003-content-map.md).

## How this vision evolves

The project maintainer revisits this page after each pilot. Record new evidence in [learnings](../learnings/README.md), propose a change when it affects scope, then update the current direction here and link the decision. Preserve earlier assumptions in Git history.

| Date | Direction and open question |
|---|---|
| 2026-12-23 | [Start with Go and Markdown](../proposals/001-turbocontext.md). Does a bounded map help agents complete real tasks more accurately or with less context? |
