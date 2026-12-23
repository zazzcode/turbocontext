# Content and languages

## Documents

The current Markdown reader splits files into heading sections. Term postings record body and heading hits. A separate table stores explicit outgoing destinations per section and incoming lines per target. Ranking never depends on link popularity. The user can ask for incoming links to a standard without reading all of its referring documents. A backlink proves a written link only.

A future document reader should emit passages and explicit links with original path and span. Plain text needs paragraph boundaries. Static HTML needs a parser that preserves source coordinates and ignores executable content. Keep format-specific anchor rules with the reader. Evaluate cross-format links before changing the CLI contract.

## Languages

The `language` interface selects relevant paths and opens a `resolver` for one root and snapshot. The resolver answers concurrent semantic requests and owns its language process. The worker controls cache lifetime, ordering and retry. Only `goLanguage` is wired today. The test resolver exercises that boundary without a second shipped language.

For TypeScript and JavaScript, decide project roots from compiler configuration and test aliases, re-exports and generated declarations. Python requires an explicit environment and import policy. A future resolver should declare configuration inputs, position encoding and confidence limits. Choose an adapter by file and root, isolate its workspace and add invalidation tests before enabling it. Move the current Go-specific nested-module walk rule into that selection policy when supporting additional roots.

## Evidence

Do not infer identity from names or from a document mention. Keep candidate links distinct from verified definitions and references. The [content map proposal](../proposals/003-content-map.md) gives the experiment needed before combining those views.
