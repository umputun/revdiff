#!/usr/bin/env bash
set -euo pipefail
cmd_name=$(basename "$0")

# a real backend starts the review from a terminal or server process, so the review
# never inherits the launcher's stdin; dropping it here keeps the fakes from passing
# a piped diff through by accident
exec </dev/null

run_after_double_dash() {
    while [ "$#" -gt 0 ]; do
        if [ "$1" = "--" ]; then
            shift
            "$@"
            exit $?
        fi
        shift
    done
    echo "missing command after --" >&2
    exit 1
}

run_sh_c() {
    while [ "$#" -gt 0 ]; do
        if [ "$1" = "sh" ] && [ "${2:-}" = "-c" ]; then
            shift 2
            sh -c "$1"
            exit $?
        fi
        shift
    done
    echo "missing sh -c command" >&2
    exit 1
}

run_cmux_send() {
    local cmd="${*: -1}"
    cmd="${cmd%\\n}"
    cmd="${cmd#exec }"
    # a new cmux pane starts its shell in its own directory, not the launcher's, so the
    # launch script has to change to the review directory itself
    cd /
    eval "$cmd"
}

case "$cmd_name" in
    tmux)
        if [ "${1:-}" = "-V" ]; then
            echo "tmux 3.4"
            exit 0
        fi
        # records each popup title (-T) and window name (-n) exactly as tmux would receive it
        if [ -n "${FAKE_TMUX_TITLE_FILE:-}" ]; then
            prev=""
            for arg in "$@"; do
                case "$prev" in
                    -T|-n) printf '%s\n' "$arg" >> "$FAKE_TMUX_TITLE_FILE" ;;
                esac
                prev="$arg"
            done
        fi
        # records the start directory (popup -d, window -c) exactly as tmux would receive it;
        # new-window's own -d is a flag, so the option is picked by subcommand
        if [ -n "${FAKE_TMUX_CWD_FILE:-}" ]; then
            dir_opt="-c"
            [ "${1:-}" = "display-popup" ] && dir_opt="-d"
            prev=""
            for arg in "$@"; do
                [ "$arg" = "--" ] && break
                [ "$prev" = "$dir_opt" ] && printf '%s\n' "$arg" >> "$FAKE_TMUX_CWD_FILE"
                prev="$arg"
            done
        fi
        if [ -n "${FAKE_TMUX_ARGS_FILE:-}" ]; then
            printf '%s\n' "$*" >> "$FAKE_TMUX_ARGS_FILE"
        fi
        case "${1:-}" in
            display-message)
                # the active window id, saved by window mode for restore
                echo "@1"
                ;;
            new-window)
                if [ "${FAKE_TMUX_WINDOW_KILLED:-}" = "1" ]; then
                    echo "@7"
                    exit 0
                fi
                if [ -n "${FAKE_TMUX_WINDOW_LIVE:-}" ]; then
                    # redirect the child so the window-id capture does not wait for it
                    : > "$FAKE_TMUX_WINDOW_LIVE"
                    ( ( run_after_double_dash "$@" ) || true; rm -f "$FAKE_TMUX_WINDOW_LIVE" ) >/dev/null 2>&1 &
                    echo "@7"
                    exit 0
                fi
                # window mode: run the review to completion, then print the -P window id.
                # the review has finished by the time the launcher polls, so list-windows
                # below reports no windows and the sentinel decides the exit code
                ( run_after_double_dash "$@" ) >/dev/null 2>&1 || true
                echo "@7"
                ;;
            list-windows)
                if [ -n "${FAKE_TMUX_WINDOW_LIVE:-}" ] && [ -f "$FAKE_TMUX_WINDOW_LIVE" ]; then
                    echo "@7"
                fi
                exit 0
                ;;
            select-window)
                exit 0
                ;;
            *)
                run_after_double_dash "$@"
                ;;
        esac
        ;;
    zellij)
        run_after_double_dash "$@"
        ;;
    rex)
        if [ -n "${FAKE_REX_ARGS_FILE:-}" ]; then
            printf '%s\n' "$*" >> "$FAKE_REX_ARGS_FILE"
        fi
        case "${1:-} ${2:-}" in
            "block zoom") exit 0 ;;
        esac
        # FAIL is a block closed under the review: rex's own error, no sentinel.
        # NO_RUN is a split that returns 0 but never ran the command.
        # FAIL_AFTER_RUN is a nonzero return after the review already wrote its sentinel
        [ "${FAKE_REX_SPLIT_FAIL:-}" = "1" ] && { echo "Error: block block:2 closed" >&2; exit 1; }
        [ "${FAKE_REX_NO_RUN:-}" = "1" ] && exit 0
        # --wait prints the creation result before it waits
        echo "block:2"
        # the new block gets its own id, so a zoom aimed at the agent's block is visible
        export REX_BLOCK="block:2"
        if [ "${FAKE_REX_FAIL_AFTER_RUN:-}" = "1" ]; then
            (run_after_double_dash "$@")
            exit 1
        fi
        run_after_double_dash "$@"
        ;;
    kitty|wezterm)
        run_sh_c "$@"
        ;;
    cmux)
        if [ -n "${FAKE_CMUX_ARGS_FILE:-}" ]; then
            printf '%s\n' "$*" >> "$FAKE_CMUX_ARGS_FILE"
        fi
        if [ "${FAKE_CMUX_2:-}" = 1 ]; then
            if [ "${1:-} ${2:-} ${3:-}" != "pane current split" ]; then
                echo "cmux: unknown resource scope \"${1:-}\"." >&2
                exit 2
            fi
            if [ "${FAKE_CMUX_SPLIT_FAIL:-}" = 1 ]; then
                echo "no cmux session is running" >&2
                exit 3
            fi
            echo "pane_id  pane_1"
            cd /
            run_after_double_dash "$@"
        fi
        case "${1:-}" in
            new-split)
                echo "OK surface:1"
                ;;
            send)
                run_cmux_send "$@"
                ;;
            close-surface)
                exit 0
                ;;
            *)
                echo "unexpected cmux command: ${1:-}" >&2
                exit 1
                ;;
        esac
        ;;
    osascript)
        if [ -n "${FAKE_OSASCRIPT_ARGS_FILE:-}" ]; then
            printf '%s\n' "$*" >> "$FAKE_OSASCRIPT_ARGS_FILE"
        fi
        if [ "$#" -ge 5 ] && [ -x "${3:-}" ]; then
            "$3" "$4" "$5"
            echo "session:1"
            exit 0
        fi
        if [ "$#" -ge 4 ] && [ -f "${3:-}" ] && [ -x "${3:-}" ]; then
            "$3" "$4"
            echo "session:1"
            exit 0
        fi
        if [ "$#" -ge 2 ] && [ -x "${2:-}" ]; then
            "$2" >"${FAKE_OSASCRIPT_LAUNCH_OUT:-/dev/null}"
            echo "session:1"
            exit 0
        fi
        exit 0
        ;;
    emacsclient)
        if [ "${1:-}" = "--eval" ] && [ "${2:-}" = "(emacs-pid)" ]; then
            echo '"1"'
            exit 0
        fi
        for arg in "$@"; do
            script=$(printf '%s' "$arg" | sed -n 's/.*vterm-shell "\([^"]*\)".*/\1/p')
            if [ -n "$script" ]; then
                "$script" &
            fi
        done
        exit 0
        ;;
    herdr)
        # record every invocation so tests can assert the exact call sequence
        if [ -n "${FAKE_HERDR_ARGS_FILE:-}" ]; then
            echo "$*" >> "$FAKE_HERDR_ARGS_FILE"
        fi
        case "${1:-} ${2:-}" in
            "tab create")
                # ids satisfy both the jq path (.result.tab.tab_id /
                # .result.root_pane.pane_id) and the grep fallback ("tab_id":"..." /
                # "pane_id":"...")
                echo '{"result":{"tab":{"tab_id":"w1:1"},"root_pane":{"pane_id":"w1-1"}}}'
                ;;
            "tab close")
                exit 0
                ;;
            "pane split")
                # the --direction feature probe; FAKE_HERDR_PANE=1 fakes a CLI new
                # enough to carry pane mode
                if [ "${3:-}" = "--help" ]; then
                    if [ "${FAKE_HERDR_PANE:-}" = "1" ]; then
                        echo "      --direction <DIRECTION>  [possible values: right, down]"
                        exit 0
                    fi
                    exit 1
                fi
                [ "${FAKE_HERDR_SPLIT_FAIL:-}" = "1" ] && { echo "herdr: split refused" >&2; exit 1; }
                # malformed payload: exercises the never-guess bail-out
                if [ -n "${FAKE_HERDR_SPLIT_JSON:-}" ]; then
                    echo "$FAKE_HERDR_SPLIT_JSON"
                    exit 0
                fi
                # HANG wedges the launcher inside the split itself. The call is already
                # recorded above, so a test can signal deterministically while the pane is
                # being created and the launcher cannot yet name it.
                [ -n "${FAKE_HERDR_SPLIT_HANG:-}" ] && sleep "$FAKE_HERDR_SPLIT_HANG"
                echo '{"result":{"pane":{"pane_id":"w1-2"}}}'
                ;;
            "pane get")
                if [ "${3:-}" = "--help" ]; then
                    [ "${FAKE_HERDR_PANE:-}" = "1" ] && exit 0
                    exit 1
                fi
                # GONE is authoritative death; FAIL is a generic/transient error. The
                # launcher must treat these differently, so the fake must too.
                if [ "${FAKE_HERDR_GET_GONE:-}" = "1" ]; then
                    echo '{"error":{"code":"pane_not_found","message":"pane w1-2 not found"},"id":"cli:pane:get"}'
                    exit 1
                fi
                [ "${FAKE_HERDR_GET_FAIL:-}" = "1" ] && { echo "herdr: connection reset" >&2; exit 1; }
                echo '{"result":{"pane":{"pane_id":"w1-2"}}}'
                ;;
            "pane close")
                if [ "${3:-}" = "--help" ]; then
                    [ "${FAKE_HERDR_PANE:-}" = "1" ] && exit 0
                    exit 1
                fi
                exit 0
                ;;
            "pane zoom")
                # HANG wedges the launcher after the pane exists but before anything is
                # dispatched into it -- the window where a signal must reach the trap's
                # close. Seconds, so the SIGTERM (milliseconds away) always lands inside it.
                [ -n "${FAKE_HERDR_ZOOM_HANG:-}" ] && sleep "$FAKE_HERDR_ZOOM_HANG"
                exit 0
                ;;
            "pane run")
                # a real overlay server's env predates the caller's shell rc, so the
                # launcher's own EDITOR/VISUAL must not stand in for what it forwards
                [ "${FAKE_STRIP_EDITOR_ENV:-}" = "1" ] && unset EDITOR VISUAL
                # herdr pane run <pane_id> <command>; run the launch command and
                # report success, mimicking herdr's fire-and-forget (the real rc
                # still arrives via the sentinel the launch script writes)
                # herdr refuses outright: nothing was dispatched, and nothing announced
                [ "${FAKE_HERDR_RUN_FAIL:-}" = "1" ] && exit 1
                # hang and never dispatch, so a test can signal the launcher while the pane
                # exists but holds nothing but a shell. It must NOT fall through to the eval:
                # a trapped TERM is deferred until this foreground call returns, so dispatching
                # afterwards would let the marker appear and turn the case into a
                # finished-review test.
                if [ -n "${FAKE_HERDR_RUN_HANG:-}" ]; then
                    sleep "$FAKE_HERDR_RUN_HANG"
                    exit 0
                fi
                # the review really starts, but the response is lost: a nonzero return that
                # is NOT evidence the review failed to start
                if [ "${FAKE_HERDR_RUN_FAIL_AFTER_START:-}" = "1" ]; then
                    # background it so the review is still RUNNING when the response is
                    # lost: delivered, announced, response lost. The marker beats the
                    # launcher's check because that path waits 0.3s before deciding, which
                    # is far longer than an `sh` spawn -- no head start is needed here.
                    ( eval "${4:-}" || true ) >/dev/null 2>&1 &
                    exit 1
                fi
                if [ "${FAKE_HERDR_NO_SENTINEL:-}" = "1" ]; then
                    # model a pane that dies without ever writing the sentinel
                    exit 0
                fi
                if [ "${FAKE_HERDR_ASYNC:-}" = "1" ]; then
                    # dispatch immediately, like herdr does, and let the review itself take
                    # time (FAKE_REVDIFF_DELAY). That is what makes the wait loop iterate and
                    # leaves a genuine "started but not finished" window for signal tests.
                    ( eval "${4:-}" || true ) >/dev/null 2>&1 &
                    exit 0
                fi
                eval "${4:-}" || true
                exit 0
                ;;
            *)
                echo "unexpected herdr command: ${1:-} ${2:-}" >&2
                exit 1
                ;;
        esac
        ;;
    agtermctl)
        case "${1:-} ${2:-}" in
            "session overlay")
                # the --pane feature probe; FAKE_AGTERM_PANE=1 fakes a CLI new
                # enough to carry the flag
                if [ "${3:-}" = "open" ] && [ "${4:-}" = "--help" ]; then
                    echo "  --size-percent <size-percent>"
                    if [ "${FAKE_AGTERM_PANE:-}" = "1" ]; then
                        echo "  --pane <pane>  Scope the overlay to ONE split pane"
                    fi
                    # write past the pipe buffer to trigger SIGPIPE in the old pipeline
                    if [ "${FAKE_AGTERM_HELP_PAD:-}" = "1" ]; then
                        pad=$(head -c 262144 /dev/zero | tr '\0' x)
                        printf '%s\n' "$pad"
                    fi
                    exit 0
                fi
                # session overlay open <cmd> --target ... --cwd ... --block; run
                # the command string in a shell and propagate its exit code,
                # mirroring agtermctl running the overlay command and returning rc
                if [ "${3:-}" = "open" ]; then
                    if [ -n "${FAKE_AGTERM_ARGS_FILE:-}" ]; then
                        printf '%s\n' "$*" >> "$FAKE_AGTERM_ARGS_FILE"
                    fi
                    # FAKE_AGTERM_PANE_REFUSE=1 mimics agterm rejecting a pane
                    # overlay without running the command, so the launcher's
                    # session-wide retry is exercised
                    if [ "${FAKE_AGTERM_PANE_REFUSE:-}" = "1" ] && grep -q -- '--pane' <<<"$*"; then
                        echo "pane not visible" >&2
                        exit 1
                    fi
                    sh -c "${4:-}"
                    exit $?
                fi
                exit 0
                ;;
            "tree --json")
                # split state for the launcher's pane-overlay gate
                printf '{"result":{"tree":{"workspaces":[{"sessions":[{"id":"%s","split":%s}]}]}}}\n' \
                    "${AGTERM_SESSION_ID:-}" "${FAKE_AGTERM_SPLIT:-false}"
                exit 0
                ;;
            "session status")
                # blocked/active indicator toggles; no-op in the fake
                exit 0
                ;;
            *)
                echo "unexpected agtermctl command: $*" >&2
                exit 1
                ;;
        esac
        ;;
    hc)
        # record every invocation so tests can assert the exact call sequence
        if [ -n "${FAKE_HC_ARGS_FILE:-}" ]; then
            echo "$*" >> "$FAKE_HC_ARGS_FILE"
        fi
        case "${1:-}" in
            run)
                hc_name=""
                prev=""
                for arg in "$@"; do
                    [ "$arg" = "--" ] && break
                    [ "$prev" = "--name" ] && hc_name="$arg"
                    # records --cwd exactly as hc receives it: the args file joins argv with
                    # spaces, so it cannot tell a quoted path from a split one
                    if [ "$prev" = "--cwd" ] && [ -n "${FAKE_HC_CWD_FILE:-}" ]; then
                        printf '%s\n' "$arg" >> "$FAKE_HC_CWD_FILE"
                    fi
                    prev="$arg"
                done
                case "${FAKE_HC_RUN_FAIL:-}" in
                    1)
                        echo '{"error":{"kind":"internal","message":"core unavailable"}}'
                        exit 1
                        ;;
                    name_taken)
                        printf '{"error":{"kind":"name_taken","message":"a live terminal is already named \\"%s\\""}}\n' "$hc_name"
                        exit 1
                        ;;
                    name_taken_spaced)
                        # the same error, pretty-printed: the launcher must not depend on compact JSON
                        printf '{"error": {"kind": "name_taken", "message": "a live terminal is already named \\"%s\\""}}\n' "$hc_name"
                        exit 1
                        ;;
                esac
                while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do shift; done
                [ "$#" -gt 0 ] && shift
                # a real hc terminal starts the program apart from the caller; the
                # synchronous default lets the review finish before the address prints,
                # FAKE_HC_RUN_BG=1 starts it later so the launcher has to peek first
                if [ "${FAKE_HC_RUN_BG:-}" = "1" ]; then
                    (/bin/sleep "${FAKE_HC_RUN_DELAY:-0.5}"; "$@") >/dev/null 2>&1 &
                else
                    "$@" || true
                fi
                if [ -n "${FAKE_HC_RUN_JSON:-}" ]; then
                    echo "$FAKE_HC_RUN_JSON"
                    exit 0
                fi
                printf '{"address":"t42","name":"%s"}\n' "$hc_name"
                ;;
            kill | rm)
                exit 0
                ;;
            *)
                echo "unexpected hc command: $*" >&2
                exit 1
                ;;
        esac
        ;;
    herdr-app)
        if [ -n "${FAKE_HERDR_APP_ARGS_FILE:-}" ]; then
            echo "$*" >> "$FAKE_HERDR_APP_ARGS_FILE"
        fi
        case "${1:-} ${2:-}" in
            "do terminal.peek")
                peek_fail=0
                case "${FAKE_PEEK_FAIL:-}" in
                    always) peek_fail=1 ;;
                    first)
                        if [ ! -f "$TMPDIR/peek-failed-once" ]; then
                            : > "$TMPDIR/peek-failed-once"
                            peek_fail=1
                        fi
                        ;;
                esac
                if [ "$peek_fail" = 1 ]; then
                    echo '{"error":"no running terminal \"t42\""}'
                    exit 1
                fi
                # FAKE_PEEK_KILL=parent|parent-int signals the launcher (TERM, or INT for
                # parent-int) during a peek that succeeds, so the signal is pending when the
                # call returns and before HC_SHOWN is set. The launcher calls peek inside
                # $( ), and bash runs it from a forked copy of itself there: the parent of
                # that copy, with the same command line, is the launcher
                if [ -n "${FAKE_PEEK_KILL:-}" ]; then
                    peek_sig=TERM
                    [ "$FAKE_PEEK_KILL" = parent-int ] && peek_sig=INT
                    peek_target=$PPID
                    peek_grand=$(ps -o ppid= -p "$PPID" | tr -d ' ')
                    if [ "$(ps -o command= -p "$peek_grand")" = "$(ps -o command= -p "$PPID")" ]; then
                        peek_target=$peek_grand
                    fi
                    kill -"$peek_sig" "$peek_target"
                fi
                echo '{"ok":true}'
                ;;
            *)
                echo "unexpected herdr-app command: $*" >&2
                exit 1
                ;;
        esac
        ;;
    *)
        echo "unexpected fake backend: $cmd_name" >&2
        exit 1
        ;;
esac
