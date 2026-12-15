---
worth: maybe
where: app/ui/sidepane/filetree.go:Render
added: 2026-12-15
---
# empty file list gives no reason

When the file list is empty, the tree says only "no changed files". It does not say that the default
view (no ref, not staged) is uncommitted changes, or that a single ref is diffed against the working
tree. So `revdiff` or `revdiff HEAD` on a clean tree reads as a bug. Issue #497 is that case: the
reporter expected the last commit and filed it as a worktree problem
(https://github.com/umputun/revdiff/issues/497).

A fix would make the empty-list text say which mode it is in, e.g. "no uncommitted changes" for the
default view. `FileTree` does not know the mode, so the model would pass the text or the mode in.
The wording, and whether to suggest a ref such as `HEAD~1`, is still to be decided.
