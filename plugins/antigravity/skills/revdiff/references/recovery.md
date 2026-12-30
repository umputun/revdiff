# Collecting Annotations After a Timeout or an `O` Flush

When step 5 below calls for the history, use `BypassSandbox: true` for the script and for reading the history directory. "Using Existing Review History" and the numbered workflow steps are in `SKILL.md`.

## After a launcher timeout

1. Reassure the user and offer both paths, making clear nothing is lost — keep it short and do NOT explain the save mechanics (disk writes, `O` flush, quit-to-save); the user does not need them. Say something like: "The process waiting on your revdiff review timed out and exited — that's harmless, and any annotations you made are safe. Whenever you're done, message me and tell me to either load your annotations and continue, or that you're done and want to stop." Do NOT assume they want to load; quitting with no annotations, or choosing to stop, is a valid outcome.
2. Wait for the user to reply. They cannot respond while the overlay has focus, so their reply means they are back at the session (they quit, or flushed with `O` and switched back).
3. On their reply you MUST act; do not stop at step 1. If they chose to stop, acknowledge and end. Otherwise read the persisted annotations, most recent output file first (the launcher writes to `$TMPDIR` when set, falling back to `/tmp`):
   ```bash
   output_file="$(find -H "${TMPDIR:-/tmp}" -maxdepth 1 -type f -name 'revdiff-output-*' -user "$(id -u)" -mmin -120 -exec ls -t {} + 2>/dev/null | head -1)"
   if [ -n "$output_file" ] && [ -f "$output_file" ]; then
     cat "$output_file"
   fi
   ```
4. The file may belong to another review: two reviews can be open under one `$TMPDIR`, and both can annotate the same file name. Skip it when it is empty, was saved before the latest launch of this review, or has no annotation on a file that launch opened (a file from the reviewed diff, or the explanation file in Step 3.5), as far as you know either. For raw text shown with `--stdin`, match the name supplied with `--stdin-name`, which defaults to `scratch-buffer`. Otherwise show the user its time and annotations, and process them as in Step 3 only after the user confirms they belong to this review. When a file is skipped or rejected, go on to the next older one; the same `find` without `| head -1` lists them all.
5. If no output file is left, fall back to the durable review history, which survives even when the launcher's cleanup removed the temp file: run `<skill-dir>/scripts/read-latest-history.sh` and take the annotations from its `## Annotations` section (see "Using Existing Review History"). Check that entry and ask the user the same way as in step 4. The script prints only the newest entry of this checkout: when it is skipped or rejected, go through the older `.md` files in the same history subdirectory whose `path:` header names this checkout. The script looks up the repository it runs in, so after a `--dir` launch run it inside that directory: `(cd <abs-path> && <skill-dir>/scripts/read-latest-history.sh)`. After a `--stdin` review, look in the `stdin` history subdirectory instead of running the script (same section). If neither has annotations the user confirms, tell the user that none were found.

Under Herdr.app a hidden overlay is still open: reopen `revdiff-…` from the Agents list.

Both reads return complete content: revdiff writes the output file atomically on exit, and the history entry is complete before the process exits. That guarantees no partial read, not that the file belongs to this review. The lookup only considers your own files and excludes files older than two hours, but a recent leftover or a second review of yours live under one `$TMPDIR` can still be the newest match, which is why step 4 checks every file.

## After an `O` flush

A reviewer may also keep revdiff open on purpose and press `O` to flush the current annotations to the same output file mid-session, without quitting. The flush uses the same atomic write, so the fallback read above still returns a complete file. When the user says something like "I flushed my notes, go ahead" while the overlay is still open, read the most recent output file as in steps 3 and 4 of the timeout fallback, the user's confirmation included, and process the annotations; do NOT relaunch revdiff. If no output file is confirmed, say so and stop there: the history holds nothing from a review that is still open. After you finish the code changes, the reviewer reloads with `R` and continues in the same session. A `--stdin` review cannot reload: if the reviewer wants to see the edits, launch a new review with a fresh diff after they quit. No launcher flags change for this — the launcher already passes an output file, and `O` reuses it.

The background launcher still returns when the reviewer quits, with exit `0` or `10`, and its stdout can repeat the flushed notes. Skip the ones already processed from this launch and handle only new or changed ones.
