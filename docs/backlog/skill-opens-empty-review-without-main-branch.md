---
worth: later
where: .claude-plugin/skills/revdiff/SKILL.md:needs_ask
added: 2026-12-29
---
# a clean git repo with no main branch opens an empty review

With no `origin/HEAD`, `main` or `master` (a repo whose only branch is `trunk`), `detect_git` leaves
`main_branch` empty. On a clean tree `apply_decision_logic` then sets `suggested_ref` to that empty value and
keeps `needs_ask` false, so the skill launches with no ref and the review is empty. `detect_jj` sets
`needs_ask` for a missing main branch, git does not.

Fix: set `needs_ask` in the clean feature-branch arm of `apply_decision_logic` when `main_branch` is empty, and
leave the `--all-files` arm for a repo with no commits alone. The script has copies for codex and pi that
must stay in sync. Surfaced reviewing PR #517.
