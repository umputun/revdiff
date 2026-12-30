---
worth: later
where: .claude-plugin/skills/revdiff/SKILL.md:use_staged
added: 2026-12-29
---
# the skill passes --staged to a branch comparison

On a feature branch with staged-only changes `detect-ref.sh` sets both `needs_ask` and `use_staged`. The
`use_staged` rule is unconditional, so picking "Branch vs {main_branch}" launches `<main> --staged`. The first
view is right, but edits made later without staging them do not show after `R`.

Fix: with `use_staged`, keep `--staged` for a review of working changes with no ref, the automatic one on the
main branch included, and leave it out of a branch comparison. Same text in `plugins/codex/skills/revdiff/SKILL.md`. Surfaced reviewing
PR #517.
