# Stacked changes

Use the [stack skill](../../.agents/skills/gh-stack/SKILL.md) only for an explicitly assigned stack. Verify the installed command help, base and branch ownership. Use one working tree with a bottom branch targeting `stage` and each next layer targeting its parent. Keep each layer independently testable. On unexpected ancestry, preserve drafts and inspect the stack before any rewrite. Default to a single draft PR.
