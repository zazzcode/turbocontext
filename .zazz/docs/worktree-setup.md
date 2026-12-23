# Worktree setup

The maintainer uses a bare Git directory with sibling working trees. A regular clone is sufficient to try the CLI. Before development inspect `pwd -P`, `git worktree list`, `git status --short --branch` and the assigned base. Keep existing drafts intact.

When assigned a new independent deliverable and the base is current, use `git worktree add -b feature-name ../feature-name stage` from the integration checkout. Verify the path, branch and base before editing. Keep scratch in that worktree. Use [Worktrunk](wt-cheat-sheet.md) only when available.
