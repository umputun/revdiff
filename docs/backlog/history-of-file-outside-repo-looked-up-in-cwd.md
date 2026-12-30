---
worth: later
where: .claude-plugin/skills/revdiff/scripts/read-latest-history.sh:belongs
added: 2026-12-30
---
# the history of a file reviewed outside a repository is looked up in the current directory

For a single `--only` file without git, `saveHistory` stores the review under the name of the directory that
holds the file, with the file's path in the header. `read-latest-history.sh` looks under the name of the
directory it runs in, and accepts only a file that sits directly there. After reviewing `/tmp/notes.txt` from
another directory outside git, the script prints nothing, and the skill reports no saved notes though they
are on disk.

It takes three things at once: no repository, another directory, and a lost output file. Fix: after such a
review, look in the history directory named after the file's parent and match the file's path in the header.
The script has copies for codex and antigravity that must stay in sync. Surfaced reviewing PR #516.
