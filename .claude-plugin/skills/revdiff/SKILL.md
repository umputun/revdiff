---
name: revdiff
description: Review diffs, files, and documents with inline annotations in a TUI overlay, or answer questions about revdiff usage, configuration, themes, and keybindings. Opens revdiff in rex/agterm/tmux/zellij/herdr/kitty/wezterm/kaku/cmux/herdr.app/ghostty/iterm2/emacs-vterm, captures annotations, and addresses them. Works in git, hg, and jj repos (auto-detected). Activates on "revdiff", "review diff", "review changes", "annotate diff", "git review with revdiff", "hg review with revdiff", "review jj change", "interactive diff review", "revdiff all files", "review all files", "browse all files", "revdiff <file>", "revdiff README.md", "revdiff /tmp/notes.txt", "review this file", "annotate this file", "review file with revdiff", "open this review in revdiff", "show review in revdiff", "review in revdiff", "revdiff config", "revdiff themes", "revdiff keybindings", "how to configure revdiff", "what themes does revdiff have".
argument-hint: 'optional: ref(s), "all files", or file path'
allowed-tools: [Bash, Read, Edit, Write, Grep, Glob]
---

# revdiff - TUI Diff Review

Review diffs with inline annotations using revdiff TUI in a terminal overlay. Works in git, hg, and jj repos (auto-detected).

## Activation Triggers

- "revdiff", "review diff", "review changes", "annotate diff"
- "revdiff HEAD~1", "revdiff main"
- "hg review with revdiff", "review jj change"
- "revdiff all files", "review all files", "browse all files"
- "revdiff all files exclude vendor"
- "revdiff README.md", "revdiff docs/plan.md", "revdiff /tmp/notes.txt" — single-file review (`--only` mode)
- "review this file", "annotate this file", "review file with revdiff"
- "open this review in revdiff", "show review in revdiff", "review in revdiff" — open an in-session review (preload mode)

## Answering Questions

If the user asks a question about revdiff (configuration, themes, keybindings, installation, usage) rather than requesting a review session, consult the reference files in `references/` and answer directly. Do NOT launch the TUI for informational questions.

- `references/install.md` — installation methods and plugin setup
- `references/config.md` — config file, options, colors, chroma themes
- `references/usage.md` — examples, key bindings, output format

## Using Existing Review History

If the user says things like "locate my review", "use my latest revdiff annotations", "pull up the review I just did in another terminal", or "what did I annotate earlier" — the user ran revdiff outside this plugin flow and wants Claude to process the stored annotations. Read the most recent file from the persistent history directory via the helper script, then process the annotations through Step 3.5 classification as if they had come from a fresh launcher call:

```bash
${CLAUDE_SKILL_DIR}/scripts/read-latest-history.sh
```

The script resolves the history dir from `$REVDIFF_HISTORY_DIR` (default `~/.config/revdiff/history`), finds the repo subdir via VCS root basename (jj/git/hg), and prints the newest `.md` file whose `path:` header names the current checkout (a directory header must equal the repo root; a single-file `--only` header without git matches when the file sits directly in the root). Each history file contains a header (path, refs, and — when available — a git commit hash), the annotations in `## file:line (type)` format, and the raw git diff for annotated files. The `commit:` line and diff block are captured from git only; in hg/jj repos the diff block will be empty and no commit hash is recorded. See `references/usage.md` "Review History" section for directory layout, stdin/only handling, and override options.

The history file is also the recovery path when a review is cut short by a lost connection: on signal termination (a SIGHUP from a dropped SSH/tmux client, or a SIGTERM) revdiff saves the current annotations to history — never the `-o` output — so `read-latest-history.sh` still recovers them.

The script never finds a `--stdin` review: revdiff saves those in the `stdin` subdirectory of the history dir, with the header `path: stdin`. To recover one, go through the `.md` files there with this header, newest first. Skip those saved before this review was launched and those with no annotation on a file from the reviewed diff, as far as you know either. Reviews from other sessions land in the same place and nothing in the file tells them apart, so show the user the entry's time and annotations and process them only after the user confirms they belong to this review. If they belong to another review, go on to the next entry.

## Opening an In-Session Review

When the user asks to open an in-session review in revdiff (the conversation already contains review comments produced earlier in the session), write those comments to a temp file (e.g. `/tmp/revdiff-review-XXXXXX.md`) using the format documented in `references/usage.md` ("Output Format" section), then run the normal launcher flow (Step 1 ref detection, Step 2 invocation) with `--annotations=<temp-path>` appended. Step 3 onward handles the curated annotations as usual.

## Reviewing a Diff That Lives Outside the Working Tree

Some review targets are not the current repo state: a GitHub PR diff, a patch file on disk, or `git format-patch -1 --stdout` output. Feed the unified diff to `revdiff --stdin` and the input is parsed as a real multi-file diff (one tree entry per file, hunk navigation, per-file annotations) instead of a context-only buffer. revdiff auto-detects the unified-diff signature; on a malformed patch the input falls back silently to raw-text mode.

Use this instead of the normal launcher flow when:
- the user asks to "review PR #N", "review this patch", "review `gh pr diff` output", or supplies a patch URL/path
- the diff describes commits that are not checked out locally (e.g. someone else's branch on a remote-only PR)
- the user pastes a unified diff and asks for a review of *that diff*, not the working tree

Hand the diff to the launcher as a file with `--stdin-file=PATH`, a launcher option that feeds the file to revdiff as `--stdin`. Never pipe or redirect into the launcher: under Claude Code's sandbox a pipe or redirect keeps the whole command sandboxed, which blocks every backend.

1. For command output, write it to a private temp file and print the path, in one call; a failing producer removes the file and stops the flow:
   ```bash
   f=$(mktemp "${TMPDIR:-/tmp}/revdiff-input-XXXXXX") && gh pr diff 123 > "$f" && echo "$f" || { rm -f "$f"; false; }
   ```
   `git format-patch -1 --stdout` works the same way. A patch file already on disk needs no copy: use its path directly.
2. Resolve the launcher and run it as in Step 2, with the file:
   ```bash
   /abs/path/printed/by/resolver/launch-revdiff.sh --stdin-file=/path/printed/in/step/1
   ```
3. After reading the launcher's output and exit status, remove the temp file from step 1 in a separate call. Never remove a patch file the user supplied.

`--stdin` is mutually exclusive with refs, `--staged`, `--only`, `--all-files`, `--include`, `--exclude`, and `--annotations`, so do not combine with the Step 1 ref detection — go directly to Step 3 once the launcher returns. Annotations come back keyed by the real file paths from the diff (not by `--stdin-name`).

## How It Works

1. Launch revdiff in a terminal overlay (Rex zoomed split, agterm full-pane overlay, tmux popup, Zellij floating pane, herdr tab, kitty overlay, wezterm/Kaku split-pane, cmux split, Herdr.app overlay, ghostty split+zoom, iTerm2 split pane, or Emacs vterm frame)
2. User navigates the diff, adds annotations on specific lines
3. On quit, annotations are captured from stdout
4. Claude reads annotations and addresses each one
5. Loop: re-launch revdiff to verify fixes, user can add more annotations
6. If the user quits without annotations, report that no annotations were captured and stop the review workflow

## Workflow

### Step 1: Determine Review Mode

**All-files mode**: If `$ARGUMENTS` matches "all files", "all-files", or "browse all files" (with optional "exclude <prefix>" parts), use **all-files mode**:
- Pass `--all-files` to the launcher
- If user mentions exclude patterns (e.g., "exclude vendor", "exclude vendor and mocks"), pass each as `--exclude=<prefix>`
- Skip ref detection entirely, go directly to Step 2
- Example: "all files exclude vendor" → `--all-files --exclude=vendor`

**Directory review mode**: If `$ARGUMENTS` is a single token that looks like a path (starts with `/`, `~/`, `./` or `../`, or contains `/`) and names a directory (`test -d "$ARGUMENTS"`, e.g. `/abs/path/to/subrepo` or `./plugins/foo`), the user is naming a repository to review, not a file: make it absolute with `(CDPATH= cd -- "$ARGUMENTS" && pwd -P)`, replacing a leading `~/` with `$HOME/` before both commands since a quoted `~` is not expanded, pass the result as `--dir=<abs-path>` and follow the `--dir` paragraph in Step 2, including running the ref detection below from inside that directory. This check runs before file review mode, which would otherwise turn the path into `--only=<path>`. A bare word such as `docs` is not a directory review even when that directory exists, since it can also be a branch name: leave it to the file and ref rules below.

**File review mode**: If `$ARGUMENTS` is a single token that points at a file on disk (e.g., `docs/plans/feature.md`, `/tmp/notes.txt`, `README.md`, `main.go`, `file.blah`), treat it as file review:
- Decide with `test -f "$ARGUMENTS"` — if the file exists, it's file review mode
- Also treat as file review if the token starts with `/` or `./`, or contains `/` and has a file extension (e.g., `src/app.go`), even when the file is not yet reachable from the current directory
- Exception: a token that does not start with `/` or `./`, is not on disk, and resolves as a ref in the repository's VCS (`jj log -r`, else `git rev-parse --verify` or `hg log -r`), such as the branch `release/v1.2.3`, is a ref. So is a `..` or `...` range
- Skip ref detection entirely
- Go directly to Step 2 with `--only=<filepath>` (no ref argument)
- Works both inside and outside a VCS repo — revdiff reads the file from disk as context-only
- Ambiguous token (e.g., `main` — both a branch name and a potential filename without extension) → prefer ref mode; ask the user only if neither `test -f` nor that ref check resolves

**Ref mode**: If `$ARGUMENTS` contains explicit ref(s) (e.g., `HEAD~1`, `main`, or `main feature` for two-ref diff), use as-is.

**Auto-detect**: If no ref provided, run the smart detection script:

```bash
${CLAUDE_SKILL_DIR}/scripts/detect-ref.sh
```

The script outputs structured fields:
- `branch`, `main_branch`, `is_main`, `has_uncommitted`, `has_staged_only`
- `suggested_ref` — the ref to pass to revdiff (empty = uncommitted changes)
- `use_staged` — `true` when all changes are staged and nothing is unstaged
- `needs_ask` — if `true`, ask the user before proceeding

**When `use_staged: true`**, pass `--staged` for a review of uncommitted changes with no ref — without `--staged`, revdiff would show an empty diff. Leave it out of a branch comparison: that diff already includes the staged changes, and with `--staged` it would miss edits made later without staging them.

**When `needs_ask: true` and `main_branch` is empty**, leave out the branch comparison: offer uncommitted changes when `has_uncommitted` is true, or ask for a ref or a file. `--staged` goes only with the uncommitted choice.

**Otherwise, when `needs_ask: true`** (on a feature branch with uncommitted changes), use AskUserQuestion:
- **"Uncommitted only"** — pass no ref (review just working changes)
- **"Branch vs {main_branch}"** — pass main_branch as ref (full branch diff including uncommitted)

**When `needs_ask: false`**, use `suggested_ref` directly:
- On main + uncommitted → no ref (uncommitted changes)
- On main + staged only → no ref + `--staged` (staged changes)
- On main + clean → `HEAD~1` (last commit)
- On feature branch + clean → main branch name (full branch diff)

### Step 2: Launch Review

When you are launching revdiff for the user (e.g., right after a refactor or analysis), pass `--description="..."` so the info popup (`i` key) explains what the change is and what to look at — markdown is supported. For longer prose, write the markdown to a temp file and pass `--description-file=/tmp/revdiff-desc-XXXXXX.md`. The two flags are mutually exclusive; both are optional. Skip when there's no useful context to add.

**When the recent change likely created new untracked files** (new packages, new test files, new docs, new scripts that haven't been `git add`-ed yet), pass `--untracked` so those files appear in the tree. Use this in working-tree mode (no ref, no `--staged`); skip it for ref-to-ref reviews where untracked files are not part of the historical diff.

Pass `--word-diff` when the change is mostly small edits inside existing lines (renames, signature or argument changes, refactors that rewrite part of a line), so the changed words are highlighted within each paired add/remove line. Skip it when the change mostly adds or removes whole blocks. The `W` key toggles the same highlighting during the review.

Pass `--wrap --wrap-hang` when the user asks for wrapped markdown lists, task items and quotes to line up under their own text. The hang applies to markdown files only; `w` still toggles wrap during the review.

Pass `--color-cursor-line-bg=#rrggbb` only when the user asks to highlight the whole cursor line in a specific color. It has no effect with a theme selected; the color then goes in the theme file.

**When the review target is a repository other than the current working directory** (the change spans several repos, or the user names a repo path), launch once per repository and pass `--dir=<abs-path>` to the launcher. `<abs-path>` must be absolute: the shell does not expand `~` after `--dir=`. Run the Step 1 ref detection from inside that directory: `(cd <abs-path> && ${CLAUDE_SKILL_DIR}/scripts/detect-ref.sh)`. Relative paths in the other arguments (e.g. `--only`) resolve from `<abs-path>`, and the returned annotation paths are relative to that repository.

Pass `--start-at-change` only when the user explicitly asks for that cursor preference; never infer it automatically.

Pass `--filter-unreviewed` only when the user asks for the tree limited to files not marked reviewed; never infer it automatically. The `F` key toggles the same filter during the review.

Pass `--cross-file-motion` only when the user explicitly asks for cursor motion to continue into adjacent files; never infer it automatically.

Pass `--stop-at-annotations` only when the user explicitly asks for `[` and `]` to also stop at annotations outside hunks; never infer it automatically.

Run the launcher through the override-chain resolver, in two separate Bash calls:

1. Resolve the launcher on its own:
   ```bash
   "${CLAUDE_SKILL_DIR}/scripts/resolve-launcher.sh" launch-revdiff.sh "${CLAUDE_PLUGIN_DATA}"
   ```
   It checks `user → bundled` (see `references/install.md` for override paths) and prints the first-found absolute path. If it exits nonzero (`error: launcher not found in override chain: launch-revdiff.sh`), stop and report its stderr; the override file is missing or not executable.
2. Run the printed path literally, shell-quoted, with the arguments:
   ```bash
   /abs/path/printed/by/resolver/launch-revdiff.sh [base] [against] [--dir=/abs/path] [--staged] [--untracked] [--word-diff] [--filter-unreviewed] [--cross-file-motion] [--stop-at-annotations] [--only=file1] [--all-files] [--exclude=prefix] [--description=text|--description-file=path]
   ```

Resolve again for every launch. Keep the second call a plain command, with no `$VAR` expansion, command substitution, pipe, redirect or cleanup in it: Claude Code's sandbox blocks every backend (`osascript` for Ghostty and iTerm2, a local socket for the rest), and Claude Code exempts a command from the sandbox only when every part of it matches the user's `*/launch-revdiff.sh*` exclusion (see `references/install.md`).

**IMPORTANT — long-running command**: The launcher blocks until the user finishes reviewing in the TUI overlay, which can exceed the default bash tool timeout on many harnesses. Set the bash timeout parameter to the **maximum your harness allows** (e.g. 1800000 or higher on OpenCode) on the launcher call; the resolver returns in milliseconds. Do NOT use `run_in_background` for this — background-task handling is unreliable for interactive TUI launchers (processes may be killed unprompted, and polling loops can leave the session idle after the review finishes). If the review outlasts the timeout cap, the fallback in Step 3 handles it.

**Disconnect-resilient tmux window mode**: when running under tmux, prefix the launcher with `REVDIFF_TMUX_WINDOW=1` to open revdiff in a persistent, server-owned tmux window instead of a client-owned `display-popup`. The review then survives a dropped SSH or tmux client — reattach and it is still there. This is a launcher environment variable, not a revdiff flag.

**Herdr.app overlay**: Herdr.app and herdr are different backends; the launcher detects Herdr.app by `$HC_TERMINAL_ID` and opens revdiff as an overlay over the window. If you hide the review overlay, reopen the `revdiff-…` terminal from the Agents list in the sidebar; the agent waits until you quit revdiff.

**Pane-scoped overlay (herdr)**: when running under herdr, `REVDIFF_HERDR_PANE=1` opens revdiff in a zoomed split of the agent's own pane instead of a new fullscreen tab, keeping the agent pane one keypress away. The user sets it in the environment; it falls back to the tab overlay on an older herdr CLI. This is a launcher environment variable, not a revdiff flag.

**Pane-scoped overlay (agterm)**: when running in an agterm split, `REVDIFF_AGTERM_PANE=1` opens revdiff in the agent's own pane instead of over the whole session, leaving the sibling pane live and visible. The user sets it in the environment; it is ignored outside a split. This is a launcher environment variable, not a revdiff flag.

**Floating panel (agterm)**: `REVDIFF_AGTERM_SIZE_PERCENT=N` (1-100) opens the session-wide agterm overlay as a floating panel at N percent of the session, keeping the agent's chat visible around the review. The user sets it in the environment; a pane-scoped overlay ignores it. This is a launcher environment variable, not a revdiff flag.

The script:
- Detects available terminal (Rex → agterm → tmux → Zellij → herdr → kitty → wezterm/Kaku → cmux → Herdr.app → ghostty → iTerm2 → Emacs vterm)
- Launches revdiff in an overlay
- Captures annotation output to a temp file
- Prints captured annotations to stdout

The bundled launcher sets `REVDIFF_EXIT_CODE_ON_ANNOTATIONS`; exit `10` means annotations were captured and is not a launcher failure. Treat other nonzero statuses as failures. On those failures the launcher relays revdiff's own stderr — report that text verbatim instead of guessing which argument was at fault.

### Step 3: Process Annotations

**Collecting launcher output**: In the normal case the launcher returns synchronously with annotations on stdout — process them as described below. If the bash tool reports exit `10`, read stdout and process it as annotations; do not call it a failure. If the bash tool instead reports a timeout (on Claude Code the task keeps running in the background after the 10-minute cap; on other harnesses it may be killed outright), only the launcher process died, but revdiff itself is still open in the overlay and no annotations are lost: revdiff writes them to disk the moment the user quits, and `O` flushes them any time. Do NOT retry the launcher. Use the fallback:

1. Reassure the user and offer both paths, making clear nothing is lost — keep it short and do NOT explain the save mechanics (disk writes, `O` flush, quit-to-save); the user does not need them. Say something like: "The process waiting on your revdiff review timed out and exited — that's harmless, and any annotations you made are safe. Whenever you're done, message me and tell me to either load your annotations and continue, or that you're done and want to stop." Do NOT assume they want to load; quitting with no annotations, or choosing to stop, is a valid outcome.
2. Wait for the user to reply. They cannot respond while the overlay has focus, so their reply means they are back at the session (they quit, or flushed with `O` and switched back).
3. On their reply you MUST act; do not stop at step 1. If they chose to stop, acknowledge and end. Otherwise read the persisted annotations, most recent output file first (the launcher writes to `$TMPDIR` when set, falling back to `/tmp`):
   ```bash
   output_file="$(find -H "${TMPDIR:-/tmp}" -maxdepth 1 -type f -name 'revdiff-output-*' -user "$(id -u)" -mmin -120 -exec ls -t {} + 2>/dev/null | head -1)"
   if [ -n "$output_file" ] && [ -f "$output_file" ]; then
     cat "$output_file"
   fi
   ```
4. The file may belong to another review: two reviews can be open under one `$TMPDIR`, and both can annotate the same file name. Skip it when it is empty, was saved before the latest launch of this review, or has no annotation on a file that launch opened (a file from the reviewed diff, or the explanation file in Step 3.5), as far as you know either. For raw text shown with `--stdin`, match the name supplied with `--stdin-name`, which defaults to `scratch-buffer`. Otherwise show the user its time and annotations, and process them as described below only after the user confirms they belong to this review. When a file is skipped or rejected, go on to the next older one; the same `find` without `| head -1` lists them all.
5. If no output file is left, fall back to the durable review history, which survives even when the launcher's cleanup removed the temp file: run `"${CLAUDE_SKILL_DIR}/scripts/read-latest-history.sh"` and take the annotations from its `## Annotations` section (see "Using Existing Review History"). Check that entry and ask the user the same way as in step 4. The script prints only the newest entry of this checkout: when it is skipped or rejected, go through the older `.md` files in the same history subdirectory whose `path:` header names this checkout. The script looks up the repository it runs in, so after a `--dir` launch run it inside that directory: `(cd <abs-path> && "${CLAUDE_SKILL_DIR}/scripts/read-latest-history.sh")`. After a `--stdin` review, look in the `stdin` history subdirectory instead of running the script (same section). If neither has annotations the user confirms, tell the user that none were found.

Under Herdr.app a hidden overlay is still open: reopen `revdiff-…` from the Agents list.

Both reads return complete content: revdiff writes the output file atomically on exit, and the history entry is complete before the process exits. That guarantees no partial read, not that the file belongs to this review. The lookup only considers your own files and excludes files older than two hours, but a recent leftover or a second review of yours live under one `$TMPDIR` can still be the newest match, which is why step 4 checks every file.

A reviewer may also keep revdiff open on purpose and press `O` to flush the current annotations to the same output file mid-session, without quitting. The flush uses the same atomic write, so the fallback read above still returns a complete file. When the user says something like "I flushed my notes, go ahead" while the overlay is still open, read the most recent output file as in steps 3 and 4 of the timeout fallback, the user's confirmation included, and process the annotations; do NOT relaunch revdiff. If no output file is confirmed, say so and stop there: the history holds nothing from a review that is still open. After you finish the code changes, the reviewer reloads with `R` and continues in the same session. A `--stdin` review cannot reload: if the reviewer wants to see the edits, launch a new review with a fresh diff after they quit. No launcher flags change for this — the launcher already passes an output file, and `O` reuses it.

If the script produces output, the user made annotations. The output format is:

```
## file.go:43 (+)
use errors.Is() instead of direct comparison

## store.go:18 (-)
don't remove this validation
```

Each annotation block has:
- `## filename:line (type)` — which file and line, `(+)` = added, `(-)` = removed, `(file-level)` = file note
- Comment text below — what the user wants changed

### Step 3.5: Classify Annotations

Split annotations into two categories:

**Explanation requests** — annotation matches either rule (case-insensitive):
- contains two or more consecutive question marks anywhere in the text (`??`, `???`, etc.) — a language-neutral shortcut for "please explain"
- OR starts with one of: `explain`, `remind`, `describe`, `what is`, `what are`, `how does`, `how do`, `clarify`

These are questions the user wants answered, not code changes.

**Code-change directives** — everything else. These are instructions to modify code.

**If explanation requests are found:**

1. Answer each explanation request — read the referenced code, generate a clear markdown explanation
2. If there are also code-change directives in the same batch, note them as pending (they carry over to Step 4 after the explanation loop)
3. Enter the **explanation loop**:

   a. Write the explanation to a temp markdown file (e.g., `/tmp/revdiff-explain-XXXXXX.md`)
   b. Launch revdiff with `--only=/tmp/revdiff-explain-XXXXXX.md` via the launcher script — this opens the explanation as a scrollable markdown view with TOC sidebar
   c. **If user quits without annotations** → explanation accepted, clean up temp file, proceed:
      - If pending code-change directives exist → go to Step 4
      - Otherwise → go to Step 6 (re-launch revdiff with the original diff ref and the same `--dir`, if the review used one)
   d. **If user annotates the explanation** → these are follow-up questions or clarification requests. Read the annotations, refine/extend the explanation markdown, write updated temp file, go back to step (b)

The explanation loop continues until the user quits without annotating. This allows a natural back-and-forth dialogue where the user can ask for more detail or corrections on specific parts of the explanation.

**If no explanation requests** — all annotations are code-change directives, proceed directly to Step 4.

### Step 4: Plan Changes

Enter plan mode (EnterPlanMode) to analyze code-change annotations:
- List each annotation with file and line reference
- Describe the planned change for each
- Get user approval before modifying code

### Step 5: Address Annotations

After plan approval, fix the actual source code. Each annotation is a directive.

### Step 6: Loop

After fixing (or after "Continue review" from Step 3.5), run the launcher script again with the same ref and the same `--dir`, if the review used one. The user can:
- Add more annotations → go back to Step 3
- Quit without annotations → no annotations captured (no output); go to Step 7

### Step 7: Done

When the script produces no output, no annotations were captured. Inform the user and stop the review workflow. This result alone does not authorize further mutations. Prior explicit user instructions still apply.

## Example Sessions

```
User: "revdiff HEAD~1"
→ launch revdiff in tmux popup with HEAD~1 diff
→ user annotates: "handler.go:43 - use errors.Is()"
→ user quits
→ annotations captured
→ enter plan mode: "add errors.Is() check at handler.go:43"
→ user approves
→ fix applied
→ re-launch revdiff HEAD~1
→ user sees fix, quits without annotations
→ "No annotations were captured."
```

```
User: "revdiff HEAD~3"
→ launch revdiff in tmux popup with HEAD~3 diff
→ user annotates: "server.go:72 - explain what this mutex protects"
→ user quits
→ annotation classified as explanation request (starts with "explain")
→ Claude reads server.go:72, generates markdown explanation
→ writes to /tmp/revdiff-explain-XXXXXX.md
→ launch revdiff --only=/tmp/revdiff-explain-XXXXXX.md (explanation view with TOC)
→ user reads explanation, annotates: "what about the race condition on line 80?"
→ Claude refines explanation, rewrites temp file
→ re-launch revdiff --only=/tmp/revdiff-explain-XXXXXX.md
→ user reads updated explanation, quits without annotations
→ explanation accepted, clean up temp file
→ re-launch revdiff HEAD~3 (back to diff review)
→ user quits without annotations
→ "No annotations were captured."
```

```
User: "revdiff all files exclude vendor"
→ launch revdiff with --all-files --exclude=vendor
→ user browses all tracked files, annotates as needed
→ same annotation loop as above
```

```
User: "revdiff docs/plans/feature.md"
→ test -f docs/plans/feature.md succeeds → file review mode
→ launch revdiff with --only=docs/plans/feature.md (context-only view, no ref)
→ user annotates prose: "section 'Open questions':3 - drop this, resolved"
→ user quits
→ same annotation loop as above (applies to the file content)
```
