# Standards and documentation search

Freeze at 0a5f6042. Include tracked Markdown in standards, architecture,
internal guides and user docs excluding samples plus root README and
AGENTS. Author-inspected keys. No model. Same flat Go section ranking
on both routes. Split on headings outside fences. Match distinct lower
case ASCII alphanumeric words of length at least four, removing common
question words. Two extra points for each heading word hit, one point
per body or heading hit. Unique maximum with at least two distinct hits,
else none. Return exact heading citation plus result links. Follow means
all requested words occur in an explicit link label inside that section.
Incoming means all explicit links to its exact file and heading anchor.
Do not count a file-only link as a reference to a specific section.

Compare scanning resident text on demand for links with a lightweight
graph of precomputed local links in both directions. No outside targets.
Strong direct control may prefilter by file basename. Charge build costs,
run 100 repeated four-worker batches per method after the first batch.
Check answer stability. Score independently against heading and link
sets, including negatives. Report per-operation latency and visible
O200k output, not model input. This measures navigation only. No
generalization to client usage or full Markdown grammar.
