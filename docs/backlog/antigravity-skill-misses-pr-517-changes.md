---
worth: yes
added: 2026-12-29
---
# the antigravity skill needs the changes of PR #517

PR #516 adds `plugins/antigravity/skills/revdiff/SKILL.md`, written from the skill text as it was before
PR #517. Blocked until #516 is merged. Then it needs the same three changes: how to recover a `--stdin`
review, dotted branches as refs, and no branch comparison without a main branch.

The other `skill-*` items here are in the same text, so one PR can fix all three copies. `CLAUDE.md` also
counts the launcher copies ("Both launcher copies", "all three launchers"), and #516 adds one more.
