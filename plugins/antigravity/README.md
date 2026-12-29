# Antigravity CLI integration

This directory contains the **Antigravity CLI** (`agy`) plugin for revdiff.

## Contents

- `plugin.json` — Antigravity plugin manifest
- `assets/logo.png` — plugin logo
- `skills/revdiff/SKILL.md` — diff review skill (same workflow as Claude Code and Codex plugins)
- `skills/revdiff/scripts/` — detect-ref.sh, launch-revdiff.sh, read-latest-history.sh, agentdeck-window.sh
- `skills/revdiff/references/` — config.md, install.md, usage.md

## Requirements

- `revdiff` binary — `brew install revdiff` or download from [releases](https://github.com/umputun/revdiff/releases)
- A supported terminal: Rex, agterm, tmux, Zellij, herdr, kitty, wezterm, Kaku, cmux, Herdr.app, ghostty, iTerm2, or Emacs vterm

## Install

Install the plugin directly from GitHub:

```bash
agy plugin install https://github.com/umputun/revdiff/tree/master/plugins/antigravity
```

To test from a local checkout:

```bash
agy plugin install ./plugins/antigravity
```

`agy plugin install` copies the plugin into `~/.gemini/config/plugins/revdiff/`. After editing files in a local checkout, re-run `agy plugin install ./plugins/antigravity` and then run `/skills reload` inside an active session (or start a new session).

Antigravity's terminal sandbox blocks terminal multiplexer sockets and `~/.config/revdiff/history` outside the workspace, so `launch-revdiff.sh` and `read-latest-history.sh` run unsandboxed (`BypassSandbox: true`). Approve them with "Always Allow" on first run, or pre-allow the exact installed paths in `~/.gemini/antigravity-cli/settings.json`:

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

## Skills

### `/revdiff:revdiff`

Interactive diff review with inline annotations (Antigravity namespaces plugin slash commands as `/<plugin>:<skill>`; natural-language prompts like `"revdiff"` or `"revdiff HEAD~3 HEAD"` trigger the same skill).

```text
/revdiff:revdiff              — auto-detect ref (uncommitted, staged, branch vs master, or last commit)
/revdiff:revdiff HEAD~3 HEAD  — review last 3 commits
/revdiff:revdiff main feature — two-ref diff
/revdiff:revdiff all files    — browse all tracked files
/revdiff:revdiff path/to/file — review a single file
```

Annotations are captured on exit. Antigravity classifies them as code-change directives or explanation requests, addresses each, and re-launches revdiff for verification.

## Differences from Claude Code plugin

- Native Antigravity manifest (`plugin.json`) installed from `plugins/antigravity`
- Script paths use literal absolute `<skill-dir>/scripts/...` paths (no `resolve-launcher.sh` subshell or `$VAR` command names) and `--stdin-file=PATH` for piped diffs so a single prefix-matched "Always Allow" or `permissions.allow` rule covers `launch-revdiff.sh`
- Long-running reviews use `WaitMsBeforeAsync: 10000` with Antigravity's reactive background-task wakeup (instead of a 30-minute foreground timeout)
- `AskUserQuestion` replaced with Antigravity's `ask_question` tool; `EnterPlanMode` replaced with inline markdown plan + confirmation prompt

## Notes

This integration is intentionally kept separate from other harnesses:

- Claude Code integration lives in `.claude-plugin/`
- Codex integration lives in `plugins/codex/`
- OpenCode integration lives in `plugins/opencode/`
- Pi integration lives in `plugins/pi/`
- Antigravity CLI integration lives here in `plugins/antigravity/`
