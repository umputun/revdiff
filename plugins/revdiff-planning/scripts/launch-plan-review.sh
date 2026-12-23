#!/usr/bin/env bash
# launch revdiff for plan file review via terminal overlay.
# usage:
#   launch-plan-review.sh <plan-file-path>           # --only mode
#   launch-plan-review.sh <new-path> <old-path>      # --compare-old/--compare-new mode
#
# arg order in compare mode is (new, old), NOT (old, new): a stale 1-arg
# launcher (pre-compare-mode user override copied from master before this
# feature shipped) silently picks $1 as PLAN_FILE. Putting <new> first means
# the stale launcher degrades to --only of the NEW revision (legacy UX, no
# regression) instead of opening the OLD revision the user already reviewed.
# output: annotations from revdiff stdout (empty if no annotations)
# exit: 0 clean, 10 annotations captured, other nonzero failure

set -euo pipefail

# Keep sq() defined here so REVDIFF_ARGS can pre-quote arguments before the
# REVDIFF_CMD template assembles the full shell command line.
sq() { printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"; }

if [ $# -eq 1 ]; then
    PLAN_FILE="$1"
    if [ ! -f "$PLAN_FILE" ]; then
        echo "error: file not found: $PLAN_FILE" >&2
        exit 1
    fi
    PLAN_ABS=$(cd "$(dirname "$PLAN_FILE")" && echo "$(pwd)/$(basename "$PLAN_FILE")")
    REVDIFF_ARGS="$(sq "--only=$PLAN_ABS")"
elif [ $# -eq 2 ]; then
    NEW_FILE="$1"
    OLD_FILE="$2"
    if [ ! -f "$NEW_FILE" ]; then
        echo "error: file not found: $NEW_FILE" >&2
        exit 1
    fi
    if [ ! -f "$OLD_FILE" ]; then
        echo "error: file not found: $OLD_FILE" >&2
        exit 1
    fi
    NEW_ABS=$(cd "$(dirname "$NEW_FILE")" && echo "$(pwd)/$(basename "$NEW_FILE")")
    OLD_ABS=$(cd "$(dirname "$OLD_FILE")" && echo "$(pwd)/$(basename "$OLD_FILE")")
    REVDIFF_ARGS="$(sq "--compare-old=$OLD_ABS") $(sq "--compare-new=$NEW_ABS")"
    PLAN_FILE="$NEW_FILE"
    COMPARE_MODE=1
else
    echo "usage: launch-plan-review.sh <plan-file-path> | <new-path> <old-path>" >&2
    exit 1
fi
COMPARE_MODE="${COMPARE_MODE:-0}"

# resolve revdiff to absolute path so overlay shells can find it
REVDIFF_BIN=$(command -v revdiff 2>/dev/null || true)
if [ -z "$REVDIFF_BIN" ]; then
    echo "error: revdiff not found in PATH" >&2
    exit 1
fi

TMPBASE="${TMPDIR:-/tmp}"
CWD="$(pwd)"

OUTPUT_FILE=$(mktemp "$TMPBASE/plan-review-output-XXXXXX")
trap 'rm -f "$OUTPUT_FILE"' EXIT

# pass exit-code-on-annotations via env, not a CLI flag: an old revdiff binary
# silently ignores an unknown env var but hard-fails on an unknown flag
REVDIFF_CMD="REVDIFF_EXIT_CODE_ON_ANNOTATIONS=true $(sq "$REVDIFF_BIN") $REVDIFF_ARGS $(sq "--output=$OUTPUT_FILE") $(sq --wrap)"
# in compare mode, default to --collapsed so the user reads the new state with
# new-line highlights instead of full +/- diff visual clutter — better UX for
# rolling plan-revision review where each round is a focused list of edits
if [ "$COMPARE_MODE" = "1" ]; then
    REVDIFF_CMD="$REVDIFF_CMD $(sq --collapsed)"
fi
OVERLAY_TITLE="plan: $(basename "$PLAN_FILE")"

is_cmux_session() {
    if [ -n "${CMUX_SURFACE_ID:-}" ]; then
        return 0
    fi
    if [ "${__CFBundleIdentifier:-}" = "com.cmuxterm.app" ]; then
        return 0
    fi
    case "${GHOSTTY_RESOURCES_DIR:-}:${GHOSTTY_BIN_DIR:-}" in
        *cmux.app*) return 0 ;;
    esac
    return 1
}

# rex: a split of the agent's own block, zoomed to fill the window; `rex split --wait` blocks
# until revdiff exits. Checked before agterm because a rex server started from an agterm shell
# passes AGTERM_* to its blocks. Session and block are explicit so rex never acts on the focused
# block of another session.
# rex 1.0 sets only REX_BLOCK and takes a block id for -s; older servers also set REX_SESSION,
# which keeps their arguments unchanged.
if [ "${TERM_PROGRAM:-}" = "rex" ] && [ -n "${REX_BLOCK:-}" ] &&
    command -v rex >/dev/null 2>&1; then
    REX_BIN=$(command -v rex)
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp"' EXIT

    # the new block's own REX_BLOCK names it, not the agent's block
    REX_INNER="$(sq "$REX_BIN") block zoom -s \"\${REX_SESSION:-\$REX_BLOCK}\" -b \"\$REX_BLOCK\" --on >/dev/null 2>&1; $REVDIFF_CMD; rc=\$?; printf '%s' \"\$rc\" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")"

    # --wait returns the status of this sh, which ends with mv, so only the sentinel carries
    # revdiff's code. stdout gets the creation result and must not reach the annotations
    "$REX_BIN" split -s "${REX_SESSION:-$REX_BLOCK}" -b "$REX_BLOCK" --split=right --cwd "$CWD" \
        --label "$OVERLAY_TITLE" --shell=none --wait -- sh -c "$REX_INNER" >/dev/null || true
    if [ ! -s "$SENTINEL" ]; then
        echo "error: revdiff did not finish in the rex split" >&2
        exit 1
    fi
    rc=$(cat "$SENTINEL")
    cat "$OUTPUT_FILE"
    exit "$rc"
fi

# agterm: `agtermctl session overlay open <cmd> --block` opens revdiff in a full-pane overlay over
# the agent's own session and blocks until it exits — like tmux's display-popup -E, so no sentinel is
# needed. checked right after rex so an agterm session uses its native overlay even when a multiplexer is
# also present. needs $AGTERM_SESSION_ID (set in every agterm session) and agtermctl on PATH; passes
# $AGTERM_SOCKET so it reaches the agterm instance hosting this session, and --cwd "$CWD" so the
# overlay runs in the launcher's directory. the overlay-open stdout is discarded so only the review
# output reaches this script's stdout (the hook reads it for annotations); revdiff's own exit code is
# propagated. sets the session status indicator to blocked while the overlay is up and restores active
# on every exit path.
if [ -n "${AGTERM_SESSION_ID:-}" ] && command -v agtermctl >/dev/null 2>&1; then
    AGTERM_TARGET=(--target "$AGTERM_SESSION_ID")
    [ -n "${AGTERM_SOCKET:-}" ] && AGTERM_TARGET+=(--socket "$AGTERM_SOCKET")
    # record which pane owns the block so agterm nav lands on the reviewing pane; agterm defaults to
    # the left pane otherwise, which misroutes navigation from a split or scratch session. only a
    # recognized value is passed, so anything else falls back to agterm's own default.
    AGTERM_STATUS=(session status blocked --blink)
    case "${AGTERM_PANE:-}" in
        left|right|scratch) AGTERM_STATUS+=(--pane "$AGTERM_PANE") ;;
    esac
    agtermctl "${AGTERM_STATUS[@]}" "${AGTERM_TARGET[@]}" >/dev/null 2>&1 || true
    trap 'agtermctl session status active "${AGTERM_TARGET[@]}" >/dev/null 2>&1 || true; rm -f "$OUTPUT_FILE"' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    rc=0
    agtermctl session overlay open "$REVDIFF_CMD" "${AGTERM_TARGET[@]}" --cwd "$CWD" --block >/dev/null || rc=$?
    cat "$OUTPUT_FILE"
    exit "$rc"
fi

# tmux: display-popup -E blocks until command exits
if [ -n "${TMUX:-}" ] && command -v tmux >/dev/null 2>&1; then
    # REVDIFF_TMUX_WINDOW=1: run the review in a server-owned tmux window instead of a popup, so it
    # survives a client disconnect (SSH drop / VPN expiry). mirrors the diff-review launcher's
    # agentdeck-window.sh opt-in: the window opens focused and the prior active window is restored
    # on exit.
    if [ "${REVDIFF_TMUX_WINDOW:-}" = 1 ]; then
        SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
        rm -f "$SENTINEL"
        trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp"' EXIT

        TMUX_PREV_WIN=$(tmux display-message -p '#{window_id}' 2>/dev/null || true)
        # no -d: the new window becomes the active one. tmux expands -c and -n as formats, so every
        # "#" in the start dir and window name is doubled.
        if ! TMUX_WIN_ID=$(tmux new-window -P -F '#{window_id}' -c "${CWD//\#/##}" -n "${OVERLAY_TITLE//\#/##}" \
                -- sh -c "$REVDIFF_CMD; rc=\$?; printf '%s' \"\$rc\" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")"); then
            echo "error: failed to open tmux review window" >&2
            exit 1
        fi

        # bound the wait on the window still existing: a window killed without writing the
        # sentinel ends the wait instead of hanging the hook
        while [ ! -f "$SENTINEL" ]; do
            grep -qxF "$TMUX_WIN_ID" <<<"$(tmux list-windows -F '#{window_id}' 2>/dev/null)" || break
            sleep 0.3
        done
        if [ -n "$TMUX_PREV_WIN" ]; then
            tmux select-window -t "$TMUX_PREV_WIN" 2>/dev/null || true
        fi

        rc=1
        [ -f "$SENTINEL" ] && rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
        cat "$OUTPUT_FILE"
        exit "${rc:-1}"
    fi

    # -T (title) requires tmux 3.3+; skip on older versions
    TMUX_ARGS=(tmux display-popup -E -w 90% -h 90%)
    if [[ "$(tmux -V 2>/dev/null)" =~ ([0-9]+)\.([0-9]+) ]]; then
        if [ "${BASH_REMATCH[1]}" -gt 3 ] || { [ "${BASH_REMATCH[1]}" -eq 3 ] && [ "${BASH_REMATCH[2]}" -ge 3 ]; }; then
            # tmux expands -T as a format: ## keeps a "#" in the title from starting #() or #{}
            TMUX_ARGS+=(-T " ${OVERLAY_TITLE//\#/##} ")
        fi
    fi
    TMUX_ARGS+=(-- sh -c "$REVDIFF_CMD")
    rc=0
    "${TMUX_ARGS[@]}" || rc=$?
    cat "$OUTPUT_FILE"
    exit "$rc"
fi

# zellij: floating pane with sentinel file carrying revdiff's exit code
if [ -n "${ZELLIJ:-}" ] && command -v zellij >/dev/null 2>&1; then
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    ZELLIJ_ORIG_TAB_ID=""
    if [ -n "${ZELLIJ_PANE_ID:-}" ] && command -v jq >/dev/null 2>&1; then
        ZELLIJ_ORIG_TAB_ID=$(zellij action list-panes --json --tab 2>/dev/null \
            | jq -r --arg p "$ZELLIJ_PANE_ID" \
                '.[] | select((.is_plugin // false) == false and .tab_id != null and .id == ($p | tonumber)) | .tab_id' 2>/dev/null \
            | head -1 || true)
    fi

    if [ -n "$ZELLIJ_ORIG_TAB_ID" ] && zellij run --floating --close-on-exit --tab-id "$ZELLIJ_ORIG_TAB_ID" \
            --width 90% --height 90% \
            --name "$OVERLAY_TITLE" \
            -- "$LAUNCH_SCRIPT" >/dev/null 2>&1; then
        :
    else
        zellij run --floating --close-on-exit \
            --width 90% --height 90% \
            --name "$OVERLAY_TITLE" \
            -- "$LAUNCH_SCRIPT" >/dev/null 2>&1
    fi

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# herdr: open a new fullscreen tab via the herdr CLI (must precede kitty —
# inside herdr-in-kitty KITTY_LISTEN_ON is set, so the kitty branch would
# otherwise win and open an overlay window herdr cannot composite into its panes)
if [ "${HERDR_ENV:-}" = "1" ] && command -v herdr >/dev/null 2>&1; then
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    # pin the tab to the caller's workspace: without --workspace, herdr tab create
    # targets the server's focused workspace (what the user is currently viewing),
    # not the caller's workspace
    HERDR_TAB_ARGS=(tab create --cwd "$CWD" --label "$OVERLAY_TITLE")
    [ -n "${HERDR_WORKSPACE_ID:-}" ] && HERDR_TAB_ARGS+=(--workspace "$HERDR_WORKSPACE_ID")
    HERDR_TAB_ARGS+=(--focus)
    HERDR_NEW=$(herdr "${HERDR_TAB_ARGS[@]}" 2>&1) || {
        echo "error: herdr tab create failed: $HERDR_NEW" >&2
        exit 1
    }
    # parse the ids: jq when available, falling back to grep when jq is absent OR
    # yields empty (e.g. herdr mixed a stderr line into the JSON via 2>&1). || true
    # keeps a parse miss from tripping set -e so the explicit id check below stays
    # reachable to emit a real error and close any created tab
    HERDR_TAB_ID=""
    HERDR_PANE_ID=""
    if command -v jq >/dev/null 2>&1; then
        HERDR_TAB_ID=$(printf '%s' "$HERDR_NEW" | jq -r '.result.tab.tab_id // empty' 2>/dev/null || true)
        HERDR_PANE_ID=$(printf '%s' "$HERDR_NEW" | jq -r '.result.root_pane.pane_id // empty' 2>/dev/null || true)
    fi
    if [ -z "$HERDR_TAB_ID" ]; then
        HERDR_TAB_ID=$(printf '%s' "$HERDR_NEW" | grep -o '"tab_id":"[^"]*"' | head -1 | cut -d'"' -f4 || true)
    fi
    if [ -z "$HERDR_PANE_ID" ]; then
        HERDR_PANE_ID=$(printf '%s' "$HERDR_NEW" | grep -o '"pane_id":"[^"]*"' | head -1 | cut -d'"' -f4 || true)
    fi

    if [ -z "$HERDR_PANE_ID" ] || [ -z "$HERDR_TAB_ID" ]; then
        echo "error: herdr tab create did not return pane/tab ids: $HERDR_NEW" >&2
        if [ -n "$HERDR_TAB_ID" ]; then
            herdr tab close "$HERDR_TAB_ID" >/dev/null 2>&1 || true
        fi
        rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
        exit 1
    fi

    if ! herdr pane run "$HERDR_PANE_ID" "sh $(sq "$LAUNCH_SCRIPT")" >/dev/null 2>&1; then
        echo "error: herdr pane run failed for pane $HERDR_PANE_ID" >&2
        herdr tab close "$HERDR_TAB_ID" >/dev/null 2>&1 || true
        rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
        exit 1
    fi

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    herdr tab close "$HERDR_TAB_ID" >/dev/null 2>&1 || true
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# kitty: overlay with sentinel file carrying revdiff's exit code
KITTY_SOCK="${KITTY_LISTEN_ON:-}"
if [ -n "$KITTY_SOCK" ] && command -v kitty >/dev/null 2>&1; then
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp"' EXIT

    KITTY_ARGS=(kitty @ --to "$KITTY_SOCK" launch --type=overlay --title="$OVERLAY_TITLE" --cwd=current)
    if [ -n "${KITTY_WINDOW_ID:-}" ]; then
        KITTY_ARGS+=(--match "window_id:${KITTY_WINDOW_ID}")
    fi
    KITTY_ARGS+=(sh -c "cd $(sq "$CWD") && $REVDIFF_CMD; rc=\$?; printf %s \"\$rc\" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")")

    "${KITTY_ARGS[@]}" >/dev/null 2>&1

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    rm -f "$SENTINEL"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# wezterm/kaku: split-pane with sentinel file for blocking
if [ -n "${WEZTERM_PANE:-}" ]; then
    WEZTERM_CLI=()
    if command -v wezterm >/dev/null 2>&1; then
        WEZTERM_CLI=(wezterm cli)
    elif command -v kaku >/dev/null 2>&1; then
        WEZTERM_CLI=(kaku cli)
    fi

    if [ ${#WEZTERM_CLI[@]} -gt 0 ]; then
        SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
        rm -f "$SENTINEL"
        trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp"' EXIT

        "${WEZTERM_CLI[@]}" split-pane --bottom --percent 90 \
            --pane-id "$WEZTERM_PANE" -- sh -c "$REVDIFF_CMD; rc=\$?; printf %s \"\$rc\" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")" >/dev/null 2>&1

        while [ ! -f "$SENTINEL" ]; do
            sleep 0.3
        done
        rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
        rm -f "$SENTINEL"
        cat "$OUTPUT_FILE"
        exit "${rc:-1}"
    fi
fi

# cmux: split pane via cmux CLI (must precede ghostty because cmux may expose Ghostty env vars)
if is_cmux_session; then
    # a cmux 2.0 pane names its session's own CLI, and the cmux on PATH can be another install
    CMUX_CLI="${CMUX_TUI_CLI:-cmux}"
    if ! command -v "$CMUX_CLI" >/dev/null 2>&1; then
        echo "error: cmux session detected but cmux CLI not found" >&2
        exit 1
    fi
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    # cmux 0.64+ leaves a new split unfocused unless asked; --focus goes after the direction
    # because older cmux takes the first argument as the direction and ignores the rest
    CMUX_NEW=$("$CMUX_CLI" new-split down --focus true 2>&1) || true
    CMUX_SURF=$(echo "$CMUX_NEW" | grep -o 'surface:[0-9]*' | head -1 || true)

    if [ -n "$CMUX_SURF" ]; then
        # send exec command immediately — the pty input buffer holds the text
        # until the new pane's shell finishes initializing and reads it
        "$CMUX_CLI" send --surface "$CMUX_SURF" "exec $(sq "$LAUNCH_SCRIPT")\n" >/dev/null 2>&1
    # without a surface id nothing is sent: `cmux send` without --surface would target the
    # caller's pane and replace the user's interactive shell via `exec ...`. cmux 2.0 rejects
    # new-split before it opens anything, and its own split command starts the script itself
    elif ! CMUX_SPLIT=$("$CMUX_CLI" pane current split --down --focus -- sh "$LAUNCH_SCRIPT" 2>&1); then
        echo "error: cmux could not open a split: $CMUX_NEW; $CMUX_SPLIT" >&2
        exit 1
    fi

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    # no explicit close: the exec'd launch script exits when the review tool does,
    # so cmux auto-closes the surface. closing by the short ref (surface:N) here
    # would risk hitting a recycled ref — another tab or the caller (see #217).
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# Herdr.app: run the review in an hc terminal and show it with `herdr-app do terminal.peek`,
# an overlay over the window that closes when revdiff exits. Herdr.app is not classic herdr
# (above): it sets HC_TERMINAL_ID, not HERDR_ENV, and is driven through hc (herdr-core) and
# herdr-app. It must precede ghostty, because Herdr.app embeds libghostty and sets
# TERM_PROGRAM=ghostty; every multiplexer and terminal backend before ghostty precedes it, so
# one started from a Herdr.app shell, which inherits HC_TERMINAL_ID, still wins.
if [ -n "${HC_TERMINAL_ID:-}" ]; then
    if ! command -v hc >/dev/null 2>&1 || ! command -v herdr-app >/dev/null 2>&1; then
        echo "error: Herdr.app session detected but hc/herdr-app CLI not found" >&2
        exit 1
    fi
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    # a review that was never shown holds no annotations, and the user has no way to know
    # a hidden terminal is waiting, so it is stopped by name: the name is claimed before
    # `hc run`, which covers a launcher killed before it parsed the address. A shown or
    # finished review is never touched.
    # shellcheck disable=SC2317,SC2329  # invoked from the EXIT trap below, which shellcheck cannot
    # see. both codes: shellcheck <0.11 reports this as SC2317, 0.11+ as SC2329
    herdr_app_cleanup_unshown() {
        if [ -n "$HC_SHOWN" ] || [ -f "$SENTINEL" ]; then
            return 0
        fi
        if [ "$HC_CLAIMED" = 1 ]; then
            hc kill "$HC_NAME" >/dev/null 2>&1 || true
            hc rm "$HC_NAME" >/dev/null 2>&1 || true
        fi
        rm -f "$LAUNCH_SCRIPT"
    }
    HC_NAME="revdiff-plan-$$-$RANDOM"
    HC_CLAIMED=""
    HC_SHOWN=""
    # the launch script removes itself, as in launch-revdiff.sh: a shown review whose sh has
    # not opened it yet must still start after the launcher is gone
    trap 'herdr_app_cleanup_unshown || true; rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp"' EXIT
    # INT/TERM exit through the EXIT trap, as in the agterm branch
    trap 'exit 130' INT
    trap 'exit 143' TERM
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")
rm -f "\$0"
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    # claimed before the call, as herdr claims HERDR_DISPATCHED before pane run: a failed or
    # interrupted call may still have created the terminal
    HC_CLAIMED=1
    HC_NEW=$(hc run --bg --json --rm --no-notify --name "$HC_NAME" --cwd "$CWD" -- sh "$LAUNCH_SCRIPT" 2>&1) || {
        # a taken name is another launcher's live review, never ours to stop. jq when
        # available, grep when jq is absent or yields empty, as for the address below
        HC_KIND=""
        if command -v jq >/dev/null 2>&1; then
            HC_KIND=$(printf '%s' "$HC_NEW" | jq -r '.error.kind // empty' 2>/dev/null || true)
        fi
        if [ -z "$HC_KIND" ]; then
            HC_KIND=$(printf '%s' "$HC_NEW" | grep -o '"kind": *"[^"]*"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/' || true)
        fi
        if [ "$HC_KIND" = name_taken ]; then
            HC_CLAIMED=""
        fi
        echo "error: hc run failed: $HC_NEW" >&2
        exit 1
    }
    # jq when available, grep when jq is absent or yields empty, as for HC_KIND above; the
    # pattern allows a space after the colon, so pretty-printed JSON parses too
    HC_ADDR=""
    if command -v jq >/dev/null 2>&1; then
        HC_ADDR=$(printf '%s' "$HC_NEW" | jq -r '.address // empty' 2>/dev/null || true)
    fi
    if [ -z "$HC_ADDR" ]; then
        HC_ADDR=$(printf '%s' "$HC_NEW" | grep -o '"address": *"[^"]*"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/' || true)
    fi
    if [ -z "$HC_ADDR" ]; then
        echo "error: hc run did not return a terminal address: $HC_NEW" >&2
        exit 1
    fi

    # the window registers a new terminal with a delay, so peek is retried for a short
    # wall-clock window; a review that already ended needs no overlay. $SECONDS counts
    # whole seconds, so `-lt 5` gives four to five seconds; a good peek leaves at once.
    # A signal is recorded here, not acted on, as launch-revdiff.sh does around its herdr pane split: `exit 143` would run
    # as soon as a successful peek returns and before HC_SHOWN=1, and the EXIT trap would
    # stop a review the user has just seen. A recorded signal ends the loop and is paid
    # once HC_SHOWN tells the trap what to do. A trap with a command, never `trap ''`,
    # which herdr-app would inherit as SIG_IGN.
    HC_PEEK=""
    HC_SIGNALLED=0
    trap 'HC_SIGNALLED=130' INT
    trap 'HC_SIGNALLED=143' TERM
    SECONDS=0
    while [ "$HC_SIGNALLED" = 0 ] && [ ! -f "$SENTINEL" ] && [ "$SECONDS" -lt 5 ]; do
        if HC_PEEK=$(herdr-app "do" terminal.peek --terminal "$HC_ADDR" 2>&1); then
            HC_SHOWN=1
            break
        fi
        sleep 0.3 || true
    done
    trap 'exit 130' INT
    trap 'exit 143' TERM
    [ "$HC_SIGNALLED" != 0 ] && exit "$HC_SIGNALLED"
    if [ -z "$HC_SHOWN" ] && [ ! -f "$SENTINEL" ]; then
        echo "error: Herdr.app could not show the review: $HC_PEEK" >&2
        exit 1
    fi

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    # no explicit close: hc run --rm removes the terminal when the launch script exits.
    # the sentinel stays until the EXIT trap, so the cleanup there still sees a finished review
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# ghostty: split pane via AppleScript (macOS only, requires Ghostty 1.3.0+; 1.4.0+ to target the agent tab)
if [ "${TERM_PROGRAM:-}" = "ghostty" ] && command -v osascript >/dev/null 2>&1; then

    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    GHOSTTY_TITLE=$(printf '%s' "$OVERLAY_TITLE" | LC_ALL=C tr -d '[:cntrl:]')
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
printf '\033]2;%s\007' $(sq "$GHOSTTY_TITLE")
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > $(sq "$SENTINEL").tmp && mv -f $(sq "$SENTINEL").tmp $(sq "$SENTINEL")
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    # the tool shell is usually detached, so the nearest ancestor with a tty is the agent terminal
    GHOSTTY_TTY=""
    GHOSTTY_PID=$$
    while [ "${GHOSTTY_PID:-0}" -gt 1 ] && read -r GHOSTTY_PID GHOSTTY_T < <(ps -o ppid=,tty= -p "$GHOSTTY_PID" 2>/dev/null); do
        case "$GHOSTTY_T" in tty?*) GHOSTTY_TTY="/dev/$GHOSTTY_T"; break ;; esac
    done

    if ! GHOSTTY_TERM_ID=$(osascript - "$LAUNCH_SCRIPT" "$GHOSTTY_TTY" <<'APPLESCRIPT'
on run argv
    set launchScript to item 1 of argv
    set agentTty to item 2 of argv
    tell application "Ghostty"
        set cfg to new surface configuration
        set command of cfg to launchScript
        set wait after command of cfg to false
        try
            if agentTty is "" then error
            set ft to first terminal whose tty is agentTty
        on error
            set ft to focused terminal of selected tab of front window
        end try
        set newTerm to split ft direction down with configuration cfg
        perform action "toggle_split_zoom" on newTerm
        return id of newTerm
    end tell
end run
APPLESCRIPT
    ); then
        rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
        exit 1
    fi

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    osascript - "$GHOSTTY_TERM_ID" <<'APPLESCRIPT' 2>/dev/null
on run argv
    tell application "Ghostty" to close terminal id (item 1 of argv)
end run
APPLESCRIPT
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# iterm2: split pane via AppleScript (macOS only)
if [ -n "${ITERM_SESSION_ID:-}" ] && command -v osascript >/dev/null 2>&1; then
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; printf "%s" "\$rc" > "\$1.tmp" && mv -f "\$1.tmp" "\$1"
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    ITERM_UUID="${ITERM_SESSION_ID##*:}"

    ITERM_NEW_SESSION=$(osascript - "$ITERM_UUID" "$LAUNCH_SCRIPT" "$SENTINEL" "$OVERLAY_TITLE" <<'APPLESCRIPT' 2>&1
on run argv
    set targetId to item 1 of argv
    set launchScript to item 2 of argv
    set sentinel to item 3 of argv
    set overlayTitle to item 4 of argv
    set cmd to quoted form of launchScript & " " & quoted form of sentinel
    tell application id "com.googlecode.iterm2"
        repeat with w in windows
            repeat with t in tabs of w
                repeat with s in sessions of t
                    if id of s is targetId then
                        set colCount to columns of s
                        set rowCount to rows of s
                        tell s
                            if colCount >= 160 and colCount > (rowCount * 2) then
                                set newSession to split vertically with same profile command cmd
                            else
                                set newSession to split horizontally with same profile command cmd
                            end if
                        end tell
                        -- the tab label comes from the name of its active
                        -- session, and the split gets none of its own: it
                        -- copies the parent profile but not the session
                        -- variables that the profile name may interpolate.
                        -- keep this comment free of apostrophes: bash 3.2
                        -- scans the enclosing command substitution for quotes
                        -- before it processes the heredoc, so an odd count
                        -- here opens a quote that never closes and the whole
                        -- script fails to parse
                        set name of newSession to overlayTitle
                        return id of newSession
                    end if
                end repeat
            end repeat
        end repeat
    end tell
    error "session not found: " & targetId
end run
APPLESCRIPT
    ) || {
        echo "error: failed to open iTerm2 split via osascript: $ITERM_NEW_SESSION" >&2
        rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
        exit 1
    }

    while [ ! -f "$SENTINEL" ]; do
        sleep 0.3
    done
    rc=$(cat "$SENTINEL" 2>/dev/null || echo 1)
    osascript - "$ITERM_NEW_SESSION" <<'APPLESCRIPT' 2>/dev/null
on run argv
    set sid to item 1 of argv
    tell application id "com.googlecode.iterm2"
        repeat with w in windows
            repeat with t in tabs of w
                repeat with s in sessions of t
                    if id of s is sid then
                        tell s to close
                        return
                    end if
                end repeat
            end repeat
        end repeat
    end tell
end run
APPLESCRIPT
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

# emacs vterm: open revdiff in a new vterm buffer via emacsclient
if [ "${INSIDE_EMACS:-}" = "vterm" ] && command -v emacsclient >/dev/null 2>&1; then
    SENTINEL=$(mktemp "$TMPBASE/plan-review-done-XXXXXX")
    rm -f "$SENTINEL" && mkfifo "$SENTINEL"

    LAUNCH_SCRIPT=$(mktemp "$TMPBASE/plan-review-launch-XXXXXX")
    trap 'rm -f "$OUTPUT_FILE" "$SENTINEL" "$SENTINEL.tmp" "$LAUNCH_SCRIPT"' EXIT
    # FIFO carries revdiff's exit code as its first line so the outer wait
    # can propagate the actual status instead of swallowing it as 0.
    cat > "$LAUNCH_SCRIPT" <<LAUNCHER
#!/bin/sh
$REVDIFF_CMD; rc=\$?; echo "\$rc" > $(sq "$SENTINEL"); exit
LAUNCHER
    chmod +x "$LAUNCH_SCRIPT"

    EMACS_PID=$(emacsclient --eval '(emacs-pid)' 2>/dev/null | tr -d '"')
    VTERM_PID=$$
    if [ -z "$EMACS_PID" ] || ! [ "$EMACS_PID" -gt 0 ] 2>/dev/null; then
        rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
        echo "error: emacs server not reachable" >&2
        exit 1
    fi
    while P=$(ps -o ppid= -p "$VTERM_PID" 2>/dev/null | tr -d ' '); [ "$P" != "$EMACS_PID" ] && [ "$P" != "1" ] && [ -n "$P" ]; do VTERM_PID=$P; done

    # escape backslashes then double quotes for elisp string embedding
    elisp_escape() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'; }
    ESCAPED_TITLE=$(elisp_escape "$OVERLAY_TITLE")
    ESCAPED_SCRIPT=$(elisp_escape "$LAUNCH_SCRIPT")

    emacsclient --eval "(progn (require 'cl-lib)
      (when-let* ((b (cl-find-if (lambda (b) (let ((p (get-buffer-process b))) (and p (= (process-id p) $VTERM_PID)))) (buffer-list)))
                  (w (get-buffer-window b t)))
        (set-frame-parameter (window-frame w) 'revdiff-caller t))
      (let* ((buf (generate-new-buffer \"*revdiff*\"))
             (win (display-buffer buf '((display-buffer-pop-up-frame)
                     (pop-up-frame-parameters . ((name . \"$ESCAPED_TITLE\")))))))
        (set-frame-parameter (window-frame win) 'revdiff-buf (buffer-name buf))))" >/dev/null 2>&1
    emacsclient --no-wait --eval "(progn (require 'cl-lib)
      (when-let* ((f (cl-find-if (lambda (f) (string= (frame-parameter f 'name) \"$ESCAPED_TITLE\")) (frame-list)))
                  (bn (frame-parameter f 'revdiff-buf))
                  (buf (get-buffer bn)))
        (with-current-buffer buf
          (let ((vterm-shell \"$ESCAPED_SCRIPT\"))
            (vterm-mode)))))" >/dev/null 2>&1

    read -r rc < "$SENTINEL"
    rm -f "$SENTINEL" "$LAUNCH_SCRIPT"
    emacsclient --no-wait --eval "(progn (require 'cl-lib)
      (when-let ((f (cl-find-if (lambda (f) (string= (frame-parameter f 'name) \"$ESCAPED_TITLE\")) (frame-list))))
        (let ((bn (frame-parameter f 'revdiff-buf)))
          (delete-frame f)
          (when-let ((b (and bn (get-buffer bn)))) (kill-buffer b))))
      (when-let ((f (cl-find-if (lambda (f) (frame-parameter f 'revdiff-caller)) (frame-list))))
        (set-frame-parameter f 'revdiff-caller nil)
        (select-frame-set-input-focus f)))" >/dev/null 2>&1
    cat "$OUTPUT_FILE"
    exit "${rc:-1}"
fi

echo "error: no overlay terminal available (requires rex, agterm, tmux, zellij, herdr, kitty, wezterm, cmux, Herdr.app, ghostty, iTerm2, or emacs vterm)" >&2
exit 1
