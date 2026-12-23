# Evidence and portability

The [results](../../evaluation/token-efficiency-results.md) give the run counts and timings.
This page records what was compared, how to reconstruct the cases and which evidence can be
carried forward. The experiments did not install or configure any coding agent.

## Reconstructing the comparisons

The Go trials used the repository revision `0a5f6042`, Go 1.27.3, gopls v0.24.0 and
local modules with downloads disabled. The earlier discovery summary came from `69269618`.
Do not pool it with the later trials. No historical paid sessions were rerun or rescored.

- **Named tests.** Match selected phrases in complete acceptance blocks. Require every
  continuation line and each cited test's declaration. The original eight questions were
  retained as controls. Regrading the original observations reproduced their scorecard.
- **Contract discovery.** Rank blocks using distinct question words through the first
  question mark. Resolve direct Markdown ownership links and test declarations separately.
  A section match cannot substitute for a missing test. Test explicit abstention as well as
  positive evidence. A failed early run mixed awk text with filenames. The harness rejected
  those paths, the prefilter was corrected, and the whole comparison was restarted.
- **Shared Go state.** Keep the flat index and rg locator fixed. Include two helper traces
  in different packages in the question set. For each, request the definition at the call and all
  references including the declaration. Check declaration paths and every line and column
  against a prewritten key. Count setup once per width and include the work of discarded
  batches. Use a disposable module to move a caller without changing file size or timestamp.
- **Markdown.** Use tracked standards, internal guides, architecture, user docs excluding
  samples, and the root README and agent instructions. Split on Markdown headings outside
  fences. Score distinct alphanumeric terms of at least four characters, excluding common
  question words. A heading hit receives two additional points. Require at least two hits
  and a unique best section. Test explicit link labels and exact destination anchors. Each
  result must give the right section and the full requested set of link locations.

The graph and non-graph Markdown routes shared a ranker. Neither handled every Markdown
extension. Repeated runs cannot establish how well paraphrases, multilingual text or
unseen repositories will rank. The simple heading slugs and inline links leave duplicate
anchors, reference-style links and explicit HTML anchors for a broader test.

## Frozen evidence

The SHA-256 values identify local frozen input manifests. Each manifest covers public cases,
private answers and source scope or synthetic inputs. They allow comparison to a retained
archive. They cannot reconstruct the files. Raw session logs, local caches, absolute paths
and private grading keys stay outside the durable documentation.

| Trial | Frozen manifest SHA-256 |
|---|---|
| Named tests | `3fec4bd954813f346d28fecbb54f23fc67740e178edd3dba7203409fa35fa0fd` |
| Contract discovery | `5c6d212c2c66ff48db5972de916ff7b6d90e57c9cb9716ab2139a895141e2026` |
| Shared gopls | `1b32fe924f93c673f21d05fd20e568405a67ae54ccb696d2629bf715d7ff090c` |
| Markdown navigation | `3c3108dddd02a3cbc941322c9c59be12d8ca4ede21edfb91c94ef9a7a4ab9b16` |
| Portability | `55026fc3f424d37ec3b40ee47f40f37876e27cf7deea6a4dadb5d092b4db1c59` |

## Portability checkpoint

One local Go binary passed 18 frozen checks across two synthetic Go modules and a
Markdown-only folder. The modules used different layouts. One crossed a package boundary
and shifted a declaration. The other gained and lost a caller while the worker stayed
alive. The document cases included a changed heading and link, a tie, an absent topic and
a run with no gopls on the executable path. The checks also required errors for an
out-of-scope path and a Go query without a module.

This portable prototype uses the **restart-on-change** strategy. It compares the selected
paths and bytes before and after a batch, rebuilds after a change, and retries once when
a batch overlaps an edit. It accepts independent requests concurrently but returns them in
input order. The original gopls benchmark used a different driver. Its speed measurements
cannot be assigned to the portable binary.

A local command is feasible without packaging the repository's acceptance format or its
private keys. Before a separate release, test an independent real project, licensing and
module ownership, source selection, multiple modules, editor buffers and client behavior.
Keep repository-specific policy and approval rules in the repository that owns them.
