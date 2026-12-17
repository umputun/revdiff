---
worth: maybe
where: app/review/stats.go:ComputeStats
added: 2026-12-17
---
# info popup totals run one full diff per file

`ComputeStats` walks every entry and calls `FileDiff` with full-file context, then counts `+`/`-` lines, so
the `i` popup footer shows `loading…` for seconds on a large review. On this repo a 586-file git range took
6.5 s that way and 0.1 s with one `git diff --numstat -M -z <range>`. Surfaced while weighing issue #504
(per-file counts in the tree, closed as not planned).

A git-only numstat path is not a drop-in: it must reproduce the staged-only retry for added files
(`--cached`), the disk reads for untracked files, and untracked renames off the throwaway index, or the
totals change. Binary files report `-` in numstat. hg, jj and stdin would keep the current loop. No user has
reported the delay.
