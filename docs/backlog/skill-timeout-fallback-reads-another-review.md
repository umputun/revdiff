---
worth: yes
where: .claude-plugin/skills/revdiff/SKILL.md:Collecting launcher output
added: 2026-12-29
---
# the timeout fallback can read another review's notes

After a launch timeout the skill reads the newest `revdiff-output-*` file of the last two hours. With two
reviews open under one `$TMPDIR` that can be the other session's file, and its notes are processed as
directives. The text a few lines below names the possibility and gives the agent nothing to do about it.
PR #517 added a file check and a user confirmation for saved `--stdin` reviews only.

Fix: use the time and the annotated files only to skip candidates, and ask the user before processing any
file this search finds, since two reviews can annotate the same file name. The `O` flush path reuses the
search and needs the same. Same text in `plugins/codex/skills/revdiff/SKILL.md`, so change both copies. Surfaced reviewing
PR #517.
