---
worth: later
where: .claude-plugin/skills/revdiff/SKILL.md:Collecting launcher output
added: 2026-12-29
---
# the skill promises reload in a --stdin review

After an `O` flush the skill says the reviewer reloads with `R` to see the agent's edits. Reload is off in
`--stdin` mode, where revdiff answers "Reload not available in stdin mode" and keeps the original patch.

Fix: one sentence that a `--stdin` review needs a new launch with a fresh diff. Same text in
`plugins/codex/skills/revdiff/SKILL.md`. Surfaced reviewing PR #517.
