---
name: revdiff
description: Review diffs, files, and documents with inline annotations in a TUI overlay, or answer questions about revdiff usage, configuration, themes, and keybindings. Opens revdiff in rex/agterm/tmux/zellij/herdr/kitty/wezterm/kaku/cmux/herdr.app/ghostty/iterm2/emacs-vterm, captures annotations, and addresses them. Works in git, hg, and jj repos (auto-detected). Activates on "revdiff", "review diff", "review changes", "annotate diff", "git review with revdiff", "hg review with revdiff", "review jj change", "interactive diff review", "revdiff all files", "review all files", "browse all files", "revdiff FILE", "revdiff README.md", "revdiff /tmp/notes.txt", "review this file", "annotate this file", "review file with revdiff", "open this review in revdiff", "show review in revdiff", "review in revdiff", "revdiff config", "revdiff themes", "revdiff keybindings", "how to configure revdiff", "what themes does revdiff have".
---

# revdiff - TUI Diff Review

Review diffs with inline annotations using revdiff TUI in a terminal overlay. Works in git, hg, and jj repos (auto-detected).

## Script Path Resolution

Resolve `<skill-dir>` from this skill's absolute `SKILL.md` path in `<skills>` (its parent directory) and substitute that literal path in every script call (`<skill-dir>/scripts/detect-ref.sh`, `<skill-dir>/scripts/launch-revdiff.sh`, `<skill-dir>/scripts/read-latest-history.sh`). Do not wrap command paths in `$SCRIPT_DIR` or `$(...)`, which disable Antigravity's prefix-matched "Always Allow" approvals.

Run `detect-ref.sh` sandboxed first (`BypassSandbox: false`); rerun with `BypassSandbox: true` if `--dir` is outside the workspace, it cannot start, or it reports `branch: unknown` (e.g. a linked git worktree). Run `launch-revdiff.sh` and `read-latest-history.sh` with `BypassSandbox: true` (terminal sockets and `~/.config/revdiff/history`).

**Note**: `${CLAUDE_PLUGIN_DATA}` launcher overrides are Claude-only; Antigravity users edit `launch-revdiff.sh` in a local checkout and reinstall with `agy plugin install`.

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

If the user says things like "locate my review", "use my latest revdiff annotations", "pull up the review I just did in another terminal", or "what did I annotate earlier" — the user ran revdiff outside this plugin flow and wants the agent to process the stored annotations. Read the most recent file from the persistent history directory via the helper script, then process the annotations through Step 3.5 classification as if they had come from a fresh launcher call:

```bash
<skill-dir>/scripts/read-latest-history.sh
```

The script resolves the history dir from `$REVDIFF_HISTORY_DIR` (default `~/.config/revdiff/history`), finds the repo subdir via VCS root basename (jj/git/hg), and prints the newest `.md` file whose `path:` header names the current checkout (a directory header must equal the repo root; a single-file `--only` header without git matches when the file sits directly in the root). Each history file contains a header (path, refs, and — when available — a git commit hash), the annotations in `## file:line (type)` format, and the raw git diff for annotated files. The `commit:` line and diff block are captured from git only; in hg/jj repos the diff block will be empty and no commit hash is recorded. See `references/usage.md` "Review History" section for directory layout, stdin/only handling, and override options.

The history file is also the recovery path when a review is cut short by a lost connection: on signal termination (a SIGHUP from a dropped SSH/tmux client, or a SIGTERM) revdiff saves the current annotations to history — never the `-o` output — so `read-latest-history.sh` still recovers them.

## Opening an In-Session Review

When the user asks to open an in-session review in revdiff (the conversation already contains review comments produced earlier in the session), write those comments to a temp file (e.g. `/tmp/revdiff-review-XXXXXX.md`) using the format documented in `references/usage.md` ("Output Format" section), then run the normal launcher flow (Step 1 ref detection, Step 2 invocation) with `--annotations=<temp-path>` appended. Step 3 onward handles the curated annotations as usual.

## Reviewing a Diff That Lives Outside the Working Tree

For non-working-tree diffs — GitHub PR diffs, patch files, `git format-patch -1 --stdout`, remote-only PRs, or pasted unified diffs — pass the diff to `revdiff --stdin` via `--stdin-file=PATH`. revdiff auto-detects unified diffs as a multi-file diff (falling back to raw text on malformed patches). Separating the producer from `launch-revdiff.sh` avoids needing a separate unsandboxed approval for each pipeline stage.

1. For command output, write to a private temp file and print the path (use an existing patch file's path directly):
   ```bash
   f=$(mktemp "${TMPDIR:-/tmp}/revdiff-input-XXXXXX") && gh pr diff 123 > "$f" && echo "$f" || { rm -f "$f"; false; }
   ```
   Pass `BypassSandbox: true` for network commands like `gh pr diff` (or `curl -fsSL https://github.com/<owner>/<repo>/pull/<N>.diff` for public GitHub PRs when `gh` is unavailable; sandbox has no network by default); local commands like `git format-patch -1 --stdout` run sandboxed.
2. Run the launcher (`BypassSandbox: true`, `WaitMsBeforeAsync: 10000`):
   ```bash
   <skill-dir>/scripts/launch-revdiff.sh --stdin-file=/path/printed/in/step/1
   ```
3. After reading output and exit status, remove the step-1 temp file in a separate call (never remove a user-supplied patch file).

`--stdin` is mutually exclusive with refs, `--staged`, `--only`, `--all-files`, `--include`, `--exclude`, and `--annotations`, so do not combine with the Step 1 ref detection — go directly to Step 3 once the launcher returns. Annotations come back keyed by the real file paths from the diff (not by `--stdin-name`).

## How It Works

1. Launch revdiff in a terminal overlay (Rex zoomed split, agterm full-pane overlay, tmux popup, Zellij floating pane, herdr tab, kitty overlay, wezterm/Kaku split-pane, cmux split, Herdr.app overlay, ghostty split+zoom, iTerm2 split pane, or Emacs vterm frame)
2. User navigates the diff, adds annotations on specific lines
3. On quit, annotations are captured from stdout
4. The agent reads annotations and addresses each one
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
- Skip ref detection entirely
- Go directly to Step 2 with `--only=<filepath>` (no ref argument)
- Works both inside and outside a VCS repo — revdiff reads the file from disk as context-only
- Ambiguous token (e.g., `main` — both a branch name and a potential filename without extension) → prefer ref mode; ask the user only if neither `test -f` nor `git rev-parse --verify` resolves

**Ref mode**: If `$ARGUMENTS` contains explicit ref(s) (e.g., `HEAD~1`, `main`, or `main feature` for two-ref diff), use as-is.

**Auto-detect**: If no ref provided, run the smart detection script (`BypassSandbox: false`; rerun with `BypassSandbox: true` if `--dir` is outside the workspace, it cannot start, or `branch: unknown`):

```bash
<skill-dir>/scripts/detect-ref.sh
```

The script outputs structured fields:
- `branch`, `main_branch`, `is_main`, `has_uncommitted`, `has_staged_only`
- `suggested_ref` — the ref to pass to revdiff (empty = uncommitted changes)
- `use_staged` — if `true`, pass `--staged` to the launcher (staged-only changes detected)
- `needs_ask` — if `true`, ask the user before proceeding

**When `use_staged: true`**, pass `--staged` to the launcher. This means all changes are in the index (staged) with nothing unstaged — without `--staged`, revdiff would show an empty diff.

**When `needs_ask: true`** (on a feature branch with uncommitted changes), use `ask_question` with options:
- **"Uncommitted only"** — pass no ref (review just working changes; include `--staged` when `use_staged: true`)
- **"Branch vs {main_branch}"** — pass `main_branch` as ref (full branch diff including uncommitted)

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

**When the review target is a repository other than the current working directory** (the change spans several repos, or the user names a repo path), launch once per repository and pass `--dir=<abs-path>` to the launcher. `<abs-path>` must be absolute: the shell does not expand `~` after `--dir=`. Run the Step 1 ref detection from inside that directory: `(cd <abs-path> && <skill-dir>/scripts/detect-ref.sh)`. Relative paths in the other arguments (e.g. `--only`) resolve from `<abs-path>`, and the returned annotation paths are relative to that repository.

Pass `--start-at-change` only when the user explicitly asks for that cursor preference; never infer it automatically.

Pass `--filter-unreviewed` only when the user asks for the tree limited to files not marked reviewed; never infer it automatically. The `F` key toggles the same filter during the review.

Pass `--cross-file-motion` only when the user explicitly asks for cursor motion to continue into adjacent files; never infer it automatically.

Pass `--stop-at-annotations` only when the user explicitly asks for `[` and `]` to also stop at annotations outside hunks; never infer it automatically.

Run the launcher script via `run_command` with `BypassSandbox: true` and `WaitMsBeforeAsync: 10000`:

```bash
<skill-dir>/scripts/launch-revdiff.sh [base] [against] [--dir=/abs/path] [--staged] [--untracked] [--word-diff] [--filter-unreviewed] [--cross-file-motion] [--stop-at-annotations] [--only=file1] [--all-files] [--exclude=prefix] [--description=text|--description-file=path]
```

**IMPORTANT — long-running command**: The launcher blocks until the user quits revdiff. Reviews >10s move to a background task automatically after `WaitMsBeforeAsync` — normal, not a timeout. Briefly inform the user, stop calling tools to end your turn, and never poll `manage_task` or kill the task; Antigravity wakes you automatically with exit `10` (annotations) / `0` (none) and stdout. If interrupted, use the Step 3 fallback.

**Herdr.app overlay**: Herdr.app and herdr are different backends; the launcher detects Herdr.app by `$HC_TERMINAL_ID` and opens revdiff as an overlay over the window. If you hide the review overlay, reopen the `revdiff-…` terminal from the Agents list in the sidebar; the agent waits until you quit revdiff.

**Optional launcher env vars**: prefix `REVDIFF_TMUX_WINDOW=1` for a disconnect-resilient, server-owned tmux window instead of a popup; `REVDIFF_HERDR_PANE=1`, `REVDIFF_AGTERM_PANE=1`, and `REVDIFF_AGTERM_SIZE_PERCENT=N` configure herdr/agterm overlays (launcher env vars, not revdiff flags; see `references/usage.md`).

The script:
- Detects available terminal (Rex → agterm → tmux → Zellij → herdr → kitty → wezterm/Kaku → cmux → Herdr.app → ghostty → iTerm2 → Emacs vterm)
- Launches revdiff in an overlay
- Captures annotation output to a temp file
- Prints captured annotations to stdout

The bundled launcher sets `REVDIFF_EXIT_CODE_ON_ANNOTATIONS`; exit `10` means annotations were captured and is not a launcher failure. Treat other nonzero statuses as failures. On those failures the launcher relays revdiff's own stderr — report that text verbatim instead of guessing which argument was at fault.

### Step 3: Process Annotations

**Collecting launcher output**: Normally the launcher returns (within `WaitMsBeforeAsync` or via reactive background-task wakeup) with annotations on stdout — process them below. Exit `10` means annotations were captured, not a failure. On `no overlay terminal available` (e.g. Antigravity App/IDE sidebars without a multiplexer), advise running `revdiff` in a terminal and asking to load latest revdiff annotations. If it times out instead, revdiff is still open in the overlay and nothing is lost (`q` saves on quit, `O` flushes anytime). Do NOT retry the launcher. Use the fallback:

1. Reassure the user and offer both paths, making clear nothing is lost — keep it short and do NOT explain the save mechanics (disk writes, `O` flush, quit-to-save); the user does not need them. Say something like: "The process waiting on your revdiff review timed out and exited — that's harmless, and any annotations you made are safe. Whenever you're done, message me and tell me to either load your annotations and continue, or that you're done and want to stop." Do NOT assume they want to load; quitting with no annotations, or choosing to stop, is a valid outcome.
2. Wait for the user to reply. They cannot respond while the overlay has focus, so their reply means they are back at the session (they quit, or flushed with `O` and switched back).
3. On their reply you MUST act; do not stop at step 1. If they chose to stop, acknowledge and end. Otherwise read the persisted annotations, most recent output file first (the launcher writes to `$TMPDIR` when set, falling back to `/tmp`):
   ```bash
   output_file="$(find -H "${TMPDIR:-/tmp}" -maxdepth 1 -type f -name 'revdiff-output-*' -user "$(id -u)" -mmin -120 -exec ls -t {} + 2>/dev/null | head -1)"
   if [ -n "$output_file" ] && [ -f "$output_file" ]; then
     cat "$output_file"
   fi
   ```
4. If the output file has content, process it as annotations below. If it is empty or missing, fall back to the durable review history, which survives even when the launcher's cleanup removed the temp file: run `<skill-dir>/scripts/read-latest-history.sh` and process the annotations from its `## Annotations` section (see "Using Existing Review History"). The script looks up the repository it runs in, so after a `--dir` launch run it inside that directory: `(cd <abs-path> && <skill-dir>/scripts/read-latest-history.sh)`. Only if both are empty did the user quit without annotating.

Under Herdr.app a hidden overlay is still open: reopen `revdiff-…` from the Agents list.

Both reads return complete content: revdiff writes the output file atomically on exit, and the history entry is complete before the process exits. That guarantees no partial read, not that the file belongs to this review. The lookup only considers your own files and excludes files older than two hours, but a recent leftover or a second review of yours live under one `$TMPDIR` can still be the newest match.

A reviewer may also keep revdiff open on purpose and press `O` to flush the current annotations to the same output file mid-session, without quitting. The flush uses the same atomic write, so the fallback read above still returns a complete file. When the user says something like "I flushed my notes, go ahead" while the overlay is still open, read the most recent output file exactly as in the timeout fallback and process the annotations; do NOT relaunch revdiff. After you finish the code changes, the reviewer reloads with `R` and continues in the same session. No launcher flags change for this — the launcher already passes an output file, and `O` reuses it.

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

Write the plan as a markdown list analyzing code-change annotations:
- List each annotation with file and line reference
- Describe the planned change for each
- Ask the user: "Proceed with these changes?"

Wait for user confirmation before modifying code.

### Step 5: Address Annotations

After user approves the plan, fix the actual source code. Each annotation is a directive.

### Step 6: Loop

After fixing (or after "Continue review" from Step 3.5), run the launcher script again with the same ref and the same `--dir`, if the review used one. The user can:
- Add more annotations → go back to Step 3
- Quit without annotations → no annotations captured (no output); go to Step 7

### Step 7: Done

When the script produces no output, no annotations were captured. Inform the user and stop the review workflow. This result alone does not authorize further mutations. Prior explicit user instructions still apply.

## Example Sessions

```
User: "revdiff HEAD~1"
→ launch revdiff on HEAD~1 → user annotates handler.go:43 ("use errors.Is()") and quits
→ present plan → user approves → apply fix → re-launch revdiff HEAD~1
→ user quits without annotations → "No annotations were captured."
```

```
User: "revdiff HEAD~3"
→ user annotates server.go:72 ("explain what this mutex protects") → write /tmp/revdiff-explain-XXXXXX.md
→ launch revdiff --only=/tmp/revdiff-explain-XXXXXX.md → refine on follow-up annotations until clean exit
→ delete temp file → re-launch revdiff HEAD~3 → clean exit → "No annotations were captured."
```

```
User: "revdiff all files exclude vendor"
→ launch revdiff --all-files --exclude=vendor → user browses tracked files and annotates → same loop
```

```
User: "revdiff docs/plans/feature.md"
→ test -f succeeds → launch revdiff --only=docs/plans/feature.md → user annotates prose → same loop
```
