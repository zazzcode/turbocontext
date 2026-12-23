# Code structure

Keep the root Go command and CI tools standard-library-only. Put historical dependencies and replay code in the nested research module. Share a coordinator for scope, ordered output and retry. Place language-specific policy behind the [resolver boundary](../architecture/adapters.md).

**Desired ✅** A new resolver converts native source positions and returns checked relative addresses. The worker handles retries.

**Not desired ❌** A client plugin guesses declarations by spelling, stores results across projects or duplicates the index.

Keep tests next to code and synthetic inputs under `testdata/`. Split by responsibility when a change crosses parsing, process management and client presentation.
