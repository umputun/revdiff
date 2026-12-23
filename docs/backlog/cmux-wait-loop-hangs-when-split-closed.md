---
worth: maybe
where: .claude-plugin/skills/revdiff/scripts/launch-revdiff.sh
added: 2026-12-11
---
# cmux wait loop hangs when the review split is closed early

The cmux branch of all three launchers (`.claude-plugin/skills/revdiff/scripts/launch-revdiff.sh`, its codex
copy, and `plugins/revdiff-planning/scripts/launch-plan-review.sh`) waits with `while [ ! -f "$SENTINEL" ]`
and nothing else. If the user closes the review split from cmux before revdiff writes the completion file,
the pane's shell dies on SIGHUP, the sentinel never appears, and the launcher polls until the agent cancels
it or its tool timeout fires.

A fix would check the review surface by its stable id while waiting and fail when cmux reports it gone and a
final check still finds no sentinel. On cmux 2.0 the call is `cmux --json pane <id> show`, which exits 1 with
`selector.not_found` once the pane is gone; `cmux --json pane current split` returns the id in
`.value.pane_id`, and the launchers do not read it. Open design points: which cmux call reports surface
liveness across 0.63 and 0.64+, and what exit code a cancelled review returns. The herdr pane path's `pane_not_found` handling
is the precedent for the shape.

Surfaced by the revmux review of #489 (issue #488); present before that change.
