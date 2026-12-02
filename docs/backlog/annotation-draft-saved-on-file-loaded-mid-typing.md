---
worth: maybe
where: app/ui/loaders.go:handleFileLoaded
added: 2026-12-02
---
# an annotation typed while another file loads is saved on that file

The success branch of `handleFileLoaded` replaces `file.name`, `file.lines` and the cursor without checking
`m.annot.annotating`, and `saveAnnotation` (`app/ui/annotate.go`) reads `m.file.name` and
`cursorDiffLine()` at save time rather than at start.

1. Start with `a.go` displayed, the tree focused, and `b.go` next in the tree.
2. Press `j`, then Tab and Enter before `b.go` finishes loading. `togglePane` checks only
   `file.name != ""`, so the draft opens on the `a.go` line under the cursor.
3. Type a comment and press Enter after `b.go` has loaded.

The comment is saved on `b.go` at its current cursor line, which is the top of the file, or the first
changed line with `--start-at-change`. The header shows `b.go` and the input stays open, but nothing says
the draft changed targets. The only timing requirement is opening the draft before the load completes.
Surfaced reviewing PR #475, which cancels the draft on the failed-load path (`clearLoadedFile`) and left
the success path as it was.

The fix is a choice still to make: cancel an open draft when a load of another file completes, as the
failed path does, or capture the target file and line when the annotation starts and save against that.
Ignoring Tab and Enter while `file.requestedPath` names another file, as commit c00a4f6 did for the
compact toggle, stops this repro only: a file-level annotation (`A`) has its own entry point and opens
from the diff pane after `n` the same way.
