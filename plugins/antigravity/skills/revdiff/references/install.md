# Installation

**Homebrew (macOS/Linux):**
```bash
brew install revdiff
```

**Go:**

```bash
go install github.com/umputun/revdiff/app/revdiff@latest
```

Installs the `revdiff` binary into `GOBIN` (defaults to `$(go env GOPATH)/bin`). Add that directory to your `PATH`.

**Binary releases:** download from [GitHub Releases](https://github.com/umputun/revdiff/releases) (deb, rpm, archives for linux/darwin amd64/arm64).

## Antigravity CLI Plugin

Install the revdiff Antigravity CLI plugin:

```bash
agy plugin install https://github.com/umputun/revdiff/tree/master/plugins/antigravity
```

Verify the install with `agy plugin list`, or run `/skills reload` inside an active session. Because `agy plugin install` copies the plugin into `~/.gemini/config/plugins/revdiff/`, after editing files in a local checkout re-run `agy plugin install ./plugins/antigravity` before `/skills reload` (or start a new session).

Use: `/revdiff:revdiff [base] [against]` (or ask in plain text, e.g. `"revdiff HEAD~1"`) — opens review session in a terminal overlay (Rex, agterm, tmux, Zellij, herdr, kitty, wezterm, Kaku, cmux, Herdr.app, ghostty, iTerm2, or Emacs vterm). The bundled launcher sets `REVDIFF_EXIT_CODE_ON_ANNOTATIONS`; exit `10` is success-with-annotations, not launcher failure.

cmux is detected before ghostty when `$CMUX_SURFACE_ID` is set, `__CFBundleIdentifier=com.cmuxterm.app`, or `GHOSTTY_RESOURCES_DIR` / `GHOSTTY_BIN_DIR` contains `cmux.app`, so cmux uses the cmux CLI instead of Ghostty AppleScript.

Herdr.app is detected by `$HC_TERMINAL_ID`. revdiff opens as an overlay over the Herdr.app window and closes when you quit revdiff. If you hide the overlay, the review keeps running: reopen the `revdiff-…` terminal from the Agents list in the sidebar. The agent waits until you quit revdiff. Herdr.app is not the herdr multiplexer, so `REVDIFF_HERDR_PANE` does not apply to it.

**Sandbox note:** Antigravity's terminal sandbox blocks terminal multiplexer sockets and `~/.config/revdiff/history` outside the workspace on both Linux and macOS, so `launch-revdiff.sh` and `read-latest-history.sh` run with `BypassSandbox: true` using literal, prefix-matchable paths. Approve them once with "Always Allow", or pre-allow the exact installed paths in `~/.gemini/antigravity-cli/settings.json`:

```json
{
  "permissions": {
    "allow": [
      "command(/home/<you>/.gemini/config/plugins/revdiff/skills/revdiff/scripts/launch-revdiff.sh)",
      "command(/home/<you>/.gemini/config/plugins/revdiff/skills/revdiff/scripts/read-latest-history.sh)"
    ]
  }
}
```

Replace `/home/<you>` with your home directory (e.g. `/Users/<you>` on macOS). Business and enterprise accounts use `unsandboxed(...)` with the same paths; personal accounts ignore `unsandboxed` rules.

In Antigravity App or IDE sidebars where no overlay terminal is available, run `revdiff` in a standalone terminal and ask the agent to load your latest revdiff annotations via `read-latest-history.sh`.
