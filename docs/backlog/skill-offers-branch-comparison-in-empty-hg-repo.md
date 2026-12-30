---
worth: maybe
where: .claude-plugin/skills/revdiff/SKILL.md:needs_ask
added: 2026-12-29
---
# a new hg repo with no commits is offered a branch comparison

`detect_hg` always sets `main_branch` to `default`, and a repo with no commits gets `needs_ask`. The skill
then offers "Branch vs default" with nothing to compare with, and "Uncommitted only" even when
`has_uncommitted` is false.

Fix: clear `main_branch` in `detect_hg` when there are no commits, keeping `is_main` as it is, which leads to
the rule PR #517 added for an empty one. The script has copies for codex and pi that must stay in sync. Surfaced reviewing PR #517.
