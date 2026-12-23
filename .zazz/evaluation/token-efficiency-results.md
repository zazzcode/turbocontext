# Finding Zazzles documentation and Go evidence

Local offline experiments, 22–23 December 2026. See the
[learnings](../learnings/token-efficiency/README.md) for the decision and
[evidence notes](../learnings/token-efficiency/evidence.md) for the frozen inputs and limits.

All new comparisons used Zazzles at `0a5f6042` on one macOS arm64 machine. The author
inspected sources and froze questions, manifests and private keys before testing each set.
Repeated attempts measure variation on the same questions. They do not increase the sample
of independent questions. No agent sessions or language models were benchmarked.

Unless specified, throughput is exact tasks divided by batch wall time. The denominator
includes misses. Output per exact task charges all attempts. Visible counts use O200k on
the final wrapped answers. Process output can stay internal. Neither measures model input.

## Earlier discovery

The historical report at `69269618` recorded 2,974 visible tokens across 16 tasks for both
Go discovery and the strongest direct awk control. Go delivered 2.84 times the four-worker
throughput. Even perfect filtering could remove at most 13.8% of that output format.
Without selected phrases both returned just one exact answer in 16. These figures are
retained from the earlier summary. The original comparison was not rerun.

## Named test pilot

Eight positive Audit lifecycle questions used selected phrases, 343 tracked specifications
and 451 Agent and Audit test files. Every route found the full passage and ten declarations
in each batch. Six batches per route gave 240 attempts. Each proposed declaration required
a gopls check. The graph removed the locator after passage search.

| Method | Child calls per 8 | Captured tokens | Visible tokens | Reused 2 workers per second | Build ms |
|---|---:|---:|---:|---:|---:|
| Section-aware awk and rg | 26 | 2,225 | 1,317 | 2.03 | — |
| Multiline rg and rg | 26 | 2,225 | 1,317 | 2.46 | — |
| Go discovery and rg | 26 | 2,225 | 1,317 | 2.12 | — |
| Go discovery and lightweight graph | 18 | 1,990 | 1,317 | 2.43 | 53 |
| Go discovery and Graphify | 18 | 1,990 | 1,317 | 2.31 | 566 |

Two reused batches and one build per graph leave timing uncertain. The 10.6% drop in captured
tokens became zero once intermediate results were hidden. The earlier 1,470 lightweight links
and 1,397 inferred Graphify links are inventory counts. No full-corpus recall was established.

## Contract discovery

Six batches per route on 16 new questions gave 576 attempts. This time each worker ranked
complete acceptance blocks from the question, then found the first sibling README link,
test declarations and any requested helper references. A correct abstention was required
for ambiguous, missing or unnamed targets and unrelated questions. All routes returned the
right 14 passages and two no-match decisions, with no missing or extra source lines.

| Method | Exact per 16 | Child calls | Visible per exact | Build ms | Fresh 4 workers per second | Reused 4 workers per second |
|---|---:|---:|---:|---:|---:|---:|
| Section-aware awk | 16 | 43 | 121.8 | — | 3.14 | 3.04 |
| Multiline rg | 16 | 43 | 121.8 | — | 3.49 | 3.45 |
| On-demand Go | 16 | 27 | 121.8 | — | 3.55 | 4.05 |
| Flat Go passage index and rg | 16 | 27 | 121.8 | 16.9–24.6 | 3.92 | 4.11 |
| Flat index and lightweight graph | 16 | 14 | 121.8 | 70.1–86.7 | 3.93 | 3.66 |
| Flat index and Graphify | 12 | 10 | 159.5 | 867.5–948.3 | 3.04 | 3.60 |

The full-quality routes returned identical 1,948-token batches. The lightweight graph reduced
internal child output from 1,824 to 1,470 tokens compared with flat Go. Their respective
four-worker warm rates overlapped across two repeats. For the graph they were 3.27 and 4.16,
for flat Go 4.29 and 3.94. The strongest direct route in this sample became the next control.

The lightweight graph linked all 12 unique-target mentions. Graphify linked eight at the
required line. Three repeated mentions and one slash-qualified subtest lacked an edge.
Both declined the same two ambiguous names and one absent name. Graphify's 1,914-token
batch omitted evidence and avoided four gopls checks. The bridge used the Markdown extractor
and mention resolver at `2229fd58` with Go AST declaration nodes. All its resolved symbol
links were inferred. The full CLI, Go parser and model features were outside the test.

In a separate parcel fixture, all six routes answered eight states correctly. Every prior
answer became invalid at the next edit. Median detection plus full refresh was 0.85 ms for
flat Go, 0.97 ms for light and 93.16 ms for Graphify. The tiny module tested saved edits
between requests with fresh gopls calls.

## Reusing gopls

Twelve new questions, two routes and four batches per width gave 192 attempts.
Both used the same flat index of acceptance blocks and an rg declaration locator.
The control launched gopls for each operation. The shared worker multiplexed requests
over one local stdio connection per checkout and width. Neither cached completed answers.

Each batch required 11 locator calls and 13 Go operations. The latter included two
helper definitions and their reference sets, with eight and twelve positions including
declarations. The corpus also included an ambiguous declaration, an absent target
and a no-match question. All answers were byte-identical across routes and rounds.
Visible output was 179.67 tokens per exact task in this format.

| Workers | Route | Batch | Exact | Setup ms | Wall s | Task p95 ms | Exact per second |
|---:|---|---|---:|---:|---:|---:|---:|
| 1 | CLI | First | 12/12 | 25.2 | 19.98 | 10,607 | 0.60 |
| 1 | Shared | First | 12/12 | 66.1 | 2.70 | 1,711 | 4.45 |
| 1 | CLI | Three reused | 36/36 | — | 31.41 | 2,613 | 1.15 |
| 1 | Shared | Three reused | 36/36 | — | 2.91 | 193 | 12.36 |
| 4 | CLI | First | 12/12 | 22.6 | 4.33 | 3,130 | 2.77 |
| 4 | Shared | First | 12/12 | 41.8 | 1.42 | 1,209 | 8.42 |
| 4 | CLI | Three reused | 36/36 | — | 12.81 | 2,742 | 2.81 |
| 4 | Shared | Three reused | 36/36 | — | 2.08 | 403 | 17.34 |

At four workers reuse gave **6.17 times the exact throughput**. Repeated batch times
were 4.87, 4.05 and 3.89 seconds for the control and 0.71, 0.65 and 0.71 for shared
gopls. All batches included content checks before and after work. They cost 235 ms
and 219 ms in total across those three batches respectively. Setup includes index
construction and any server initialization. Deferred loading counts in request time.
Task p95 excludes batch-level checks and setup. The first serial CLI batch ran first
and had a 10.6 second outlier. The OS and Go caches were not flushed. Route order
rotated. Grading and final shutdown were outside the timing.

## Peer edits

A separate rail module had two tests calling different helpers. Each state dispatched
both questions twice at width four. The keys required the contract, owner, test and
helper declarations, and all reference positions. All routes checked paths and bytes.
Only the treatment of Go state differed.

| Route | Exact | Wrong without error | Failed requests | Wall s | Exact per second |
|---|---:|---:|---:|---:|---:|
| Fresh CLI per operation | 32/32 | 0 | 0 | 7.74 | 4.13 |
| Shared without notifications | 4/32 | 6 | 22 | 0.50 | 8.01 |
| Shared with file notifications | 32/32 | 0 | 0 | 0.90 | 35.70 |
| Restart on changed content | 32/32 | 0 | 0 | 1.81 | 17.65 |

The edits moved a call between helpers, swapped declaration lines, renamed a caller
file, added a caller, removed another, exchanged the test calls and finally shifted
both declarations. Three edits kept size and modification time unchanged. The first
edit alone produced four plausible stale answers without notifications. The final edit
landed after retrieval but before publication. Every route rejected four candidate
answers and retried once. Wall time includes this work. Rejected candidates are
excluded from the 32 published outcomes per route.

A second run with Go race instrumentation reproduced the exact, wrong and failed counts.
It also repeated the Markdown comparison below. Its timings are excluded. These trials
covered closed files on disk and a controlled publication race. They give no guarantee
for unsaved buffers, lost watcher events, continuous churn or module changes.

## Markdown navigation

Fourteen new questions covered six section searches including a no-match, four outgoing
links and four incoming-link sets. Both routes used the same 1,569 heading sections from
159 Markdown files. The control scanned the relevant resident text for explicit links,
prefiltering incoming links by destination. The lightweight Go graph precomputed outgoing
and reverse links. This was an extension to the Markdown lookup, separate from Go
declaration edges. Neither route used gopls or Graphify for these questions.

| Route | Exact per batch | Build ms | First batch ms after build | Reused mean batch ms | Visible tokens per batch |
|---|---:|---:|---:|---:|---:|
| Flat sections and direct links | 14/14 | 69.7 | 2.26 | 3.31 | 222 |
| Flat sections and indexed links | 14/14 | 83.9 | 0.18 | 0.16 | 222 |

| Operation | Direct median µs | Indexed median µs | Direct p95 µs | Indexed p95 µs |
|---|---:|---:|---:|---:|
| Find a section | 11.42 | 9.04 | 40.38 | 35.08 |
| Follow a link | 19.17 | 13.62 | 139.17 | 47.79 |
| Find incoming links | 1,294.54 | 9.33 | 3,515.54 | 43.88 |

All 101 batches per route were stable at four workers. Timings use the last 100 for
reuse. This is an in-process microbenchmark. One build each, a small corpus and a
link-heavy task mix cannot establish a general break-even point. Both methods used the
same ranking, so small differences in plain search time are noise. The 222 tokens cover
citations and link locations only. Reading the rule itself would add context.
