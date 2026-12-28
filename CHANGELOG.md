# Changelog

## v1.16.0 - 2026-12-27

### New Features

- add a Rex backend to the plugin launchers, Rex 1.0 included #455 #496 @belaytzev @umputun
- open plugin reviews as an overlay in Herdr.app instead of a split in Ghostty.app #439 @besolov
- add `--dir`/`-C` to the Claude and Codex plugin launchers to review another directory #413 @DanieleSassoli
- `--wrap-hang` to keep wrapped rows of markdown lists and quotes under their text, off by default #492 @3mrfouad
- load custom chroma styles from `~/.config/revdiff/styles` #505 @umputun

### Improvements

- cut the time per keystroke on large diffs, by about half from 10k lines up #449 @krus210
- mark annotations with a vertical rule and indent their wrapped rows under the text #447 @chris-peterson
- show the review title on the Ghostty split #476 @jparise
- switch the Homebrew install command to `brew install revdiff` #477 @duc-mt
- make VCS detection and staged blame tests pass outside a git checkout and on older git #493 @umputun
- bump github.com/dlclark/regexp2/v2 to 2.15.0 #441 #459 #470 #481 #508 @app/dependabot
- bump github.com/charmbracelet/x/ansi to 0.12.1 #460 #469 #507 @app/dependabot
- bump github.com/charmbracelet/bubbletea to 1.3.11 #479 @app/dependabot
- bump github.com/charmbracelet/bubbles to 1.0.1 #480 @app/dependabot
- bump github.com/charmbracelet/lipgloss to 1.1.1 #478 @app/dependabot
- bump github.com/mattn/go-runewidth to 0.0.33 #498 @app/dependabot
- bump golang.org/x/sys to 0.51.0 #442 #499 @app/dependabot
- update OpenCode v2 plugin dependencies #443 #452 #461 #471 #472 #482 #500 #501 #509 #510 @app/dependabot
- drop the unused solid-js dependency from the OpenCode v2 plugin #514 @umputun

### Bug Fixes

- stop a freeze at 100% CPU on files whose syntax lexer stops advancing, such as `.jsonata` #458 @umputun
- open the review split on cmux 2.0 #513 @umputun
- give the cmux review split keyboard focus #489 @umputun
- split the agent's own Ghostty terminal instead of the front tab, needs Ghostty 1.4.0 #450 @jparise
- fix the pi extension on omp 19.2 and later #487 #490 @Alex616 @umputun
- load jj `A...B` ranges when the two sides share more than one commit #467 @umputun
- show a jj rename as one renamed file instead of a delete and an add #464 @umputun
- show files jj reports as copied, they were missing from the file tree #465 @umputun
- reload the diff after `e` in single-ref reviews, and refuse `e` on files with line annotations there #444 @umputun
- empty the `-o` file when every annotation flushed with `O` is deleted before quitting #446 @umputun
- toggle word wrap, collapsed mode, line numbers, blame and word diff while the tree or TOC pane has focus #474 #475 @umputun
- stop showing the previous file, and annotating it by mistake, after a diff fails to load #475 @umputun
- stop word diff from marking unchanged words on re-aligned lines #485 @umputun
- keep the piped `--stdin` diff for a herdr review that outlives the launcher #511 @umputun
- stop launchers from missing an open tmux review window or a supported terminal option #483 @umputun

## v1.15.0 - 2026-11-08

This release fixes code execution through blame in Mercurial repositories and adds a `toggle_mouse` action.

### New Features

- add toggle_mouse action to suspend mouse tracking at runtime #435 @mikhail-angelov

### Bug Fixes

- fix option injection through file names in hg and jj blame #437 @umputun
- keep a cross-file hunk jump tied to the load it was queued for #434 @umputun
- ignore the compact toggle while another file is loading #434 @umputun
- write the OpenCode v1 plan review file to a private temp directory #434 @umputun

### Improvements

- teach the agent skills when to pass `--word-diff` #434 @umputun
- name Kaku and agterm in the plugin install references and skill descriptions #434 @umputun
- drop the unreachable delete-only guards in hunk navigation #434 @umputun
- bump github.com/dlclark/regexp2/v2 to 2.12.0 #430 @app/dependabot
- update OpenCode v2 plugin dependencies #431 #432 #433 @app/dependabot
- bump golangci-lint to v2.15.0 792600e

**Blame in Mercurial repositories.** hg reads options anywhere on its command line, so a tracked file named like an option, such as `--config=extensions.x=evil.py`, reached `hg annotate` as an option. Turning blame on for that file made hg load `evil.py` from the repository and run it. Under jj the same kind of name became its own `--config`. Both now get `--` before the file name.

## v1.14.0 - 2026-11-03

### New Features

- `--cross-file-motion` to continue cursor motion into adjacent files #371 @noguespi
- `--filter-unreviewed` to start with the unreviewed file filter on #366 @umputun
- scroll the diff pane with the horizontal wheel #411 @umputun
- page through tall hunks and add optional annotation stops #407 @umputun
- allow opt-in floating agterm overlays #404 @umputun
- add CLI-only OpenCode v2 integration #370 @LerikP
- add page-sized scroll_diff actions #358 @umputun
- show status bar icons beside their toggle keys in help #352 @umputun
- honor `REVDIFF_TMUX_WINDOW` in the plan-review launcher #421 @omarkhan

### Improvements

- move main package to app/revdiff so `go install` yields revdiff #360 @umputun
- correct the clean-exit contract in the agent skills #415 @umputun
- correct the coexistence claim for revdiff-planning and cc-thingz planning #362 @umputun
- run launcher matrix tests in parallel #356 @umputun
- list --annotations as a --stdin conflict, fix dot-dot example placement 76870a1
- point OpenCode links at opencode.ai b873a9f
- bump github.com/dlclark/regexp2/v2 to 2.10.0 #419 @app/dependabot
- bump github.com/charmbracelet/x/ansi to 0.11.9 #391 @app/dependabot
- bump github.com/mattn/go-runewidth to 0.0.31 #390 @app/dependabot
- bump golang.org/x/sys to 0.49.0 #387 @app/dependabot
- update OpenCode v2 plugin dependencies #420 @app/dependabot
- bump actions/setup-node from 6 to 7 #376 @app/dependabot

### Bug Fixes

- empty the -o file when every preloaded annotation is deleted #422 @umputun
- exit with an error when the changed-file list fails to load #416 @umputun
- report blocked to herdr while a revdiff review is open #410 @umputun
- answer question annotations instead of editing code #409 @umputun
- keep hunk framing when ] or [ crosses into another file #406 @umputun
- show submodules as a summary row and never mark them reviewed #403 @umputun
- keep review artifacts from crossing checkouts #402 @umputun
- detect Codex Plan mode from the transcript #399 @umputun
- restore tree pane when a one-file review grows #386 @umputun
- deliver piped --stdin to revdiff; correct the sandbox settings key in docs #378 @umputun
- fall back to substitution-free launch when sandbox blocks osascript #373 @omarkhan
- install v1 when opencode.json has comments #372 @umputun
- open hx and helix at the cursor line #368 @umputun
- escape # in the tmux popup and window start directory fe90d0f
- escape # in tmux popup titles and window names 6bdab2b
- mark pi-bundled peer dependencies optional c796dcb

## v1.13.0 - 2026-09-04

### New Features

- herdr pane-scoped overlay via `REVDIFF_HERDR_PANE` #344 @rayslava
- Codex marketplace packaging for the revdiff skills #349 @paskal
- run the post-flush command without an output file #339 @umputun
- `--start-at-change` to open files on the first changed line #329 @umputun
- `--page-overlap` to keep N lines across a page scroll #313 @umputun
- `--no-tree` to start with the file tree pane hidden #308 @umputun

### Improvements

- name the iTerm2 overlay pane so the tab keeps its label #309 @chris-peterson
- use exact ranges for last-commit reviews in the review skills #347 @umputun
- list agterm alongside the other supported terminals #342 @paskal
- add marketplace install instructions for Claude #322 @nicdumz
- document the `??` explain mode for annotations 2b10cb7
- update go modules #327 @paskal
- bump github.com/stretchr/testify from 1.11.1 to 1.12.0 #321 @app/dependabot
- bump github.com/charmbracelet/x/ansi from 0.11.7 to 0.11.8 #320 @app/dependabot

### Bug Fixes

- quote jj file paths so punctuated filenames diff correctly #346 @umputun
- run git in literal-pathspec mode #326 @paskal
- paint the annotation input with the annotation color #345 @umputun
- render the TUI on the tty when stdout is piped #338 @umputun
- bound horizontal scroll to the widest rendered line #337 @umputun
- keep long tokens colored after the regexp2 2.7.1 bump #330 @umputun
- guard intra-line diff cost by LCS table size, not line length #328 @umputun
- keep the nested AppleScript heredocs parsable under bash 3.2 #315 @umputun
- bound page scroll so paging cannot skip unrendered rows #312 @umputun
- clamp and scroll the help overlay so it fits the terminal #306 @umputun

## v1.12.0 - 2026-08-04

### New Features

- optional pane-scoped agterm overlay via `REVDIFF_AGTERM_PANE` #303 @umputun
- filterable file jump picker (P) #285 @kalifg
- post-flush command hook #277 @mishamsk
- preserve cursor position across compact diff toggle #274 @umputun
- automatic Codex plan review #268 @stevensuna
- signal-safe annotation save and tmux window mode #266 @umputun

### Improvements

- memoize per-line diff render blocks #299 @umputun
- stop full-diff re-render on annotation cursor blink #298 @umputun
- relay revdiff's stderr when an overlay review fails #292 @kylesnowschwartz
- index visual rows for page navigation #287 @stevensuna
- harden revdiff timeout fallback in review skills #264 @umputun
- drop redundant pre-flight tool checks in review skills #291 @kylesnowschwartz
- document ghostty text selection while mouse capture is on 170263a
- bump github.com/mattn/go-runewidth from 0.0.24 to 0.0.27 #293 @app/dependabot
- bump actions/setup-go from 6 to 7 #283 @app/dependabot

### Bug Fixes

- rebind file picker from ctrl+p to P #300 @umputun
- terminate page-down walk on an annotated last line #288 @umputun
- resolve --theme auto from tmux client list instead of current client #286 @kylesnowschwartz
- restore mouse after source editor return #276 @phewitt
- agterm overlay branch for plan-review launcher #273 @umputun
- detect terminal background inside tmux for --theme auto #261 @kylesnowschwartz
- preserve unreviewed tree scroll #259 @mishamsk

## v1.11.1 - 2026-07-13

### Improvements

- record agterm pane so blocked-status navigation returns to the reviewing pane
- codex: document agterm backend and approval-escalation handling

### Bug Fixes

- restore output-file cleanup in the agterm overlay launcher

## v1.11.0 - 2026-07-12

### New Features

- filter unreviewed files (F key) #257 @melonamin

### Improvements

- reset reviewed files when their diffs change #256 @melonamin

## v1.10.0 - 2026-07-03

### New Features

- flush annotations to output file without exiting (O key) #249 @umputun
- add a Nix flake #247 @mvanhorn

## v1.9.1 - 2026-06-30

### Bug Fixes

- detect renames when the new file is untracked #246 @umputun

## v1.9.0 - 2026-06-29

### New Features

- add automatic light/dark theme selection #237 @jrpat

### Improvements

- bump github.com/alecthomas/chroma/v2 from 2.26.1 to 2.27.0 #240 @dependabot
- bump actions/checkout from 6 to 7 #239 @dependabot

### Bug Fixes

- use percentage pane size for zellij plan review #245 @max-two

## v1.8.1 - 2026-06-24

### Improvements

- pi: add cwd support to revdiff_review #241 @terrorobe

### Bug Fixes

- agterm overlay: open in the launcher's working directory and flag blocked status #242 @umputun

## v1.8.0 - 2026-06-23

### New Features

- add agterm overlay backend #238 @umputun
- open focused source in editor #233 @abhinav

### Bug Fixes

- restore mouse after editor return #235 @abhinav

## v1.7.1 - 2026-06-19

### Bug Fixes

- open herd review tab in the agent's (caller's) workspace #232 @aldobrynin

## v1.7.0 - 2026-06-14

### New Features

- render revdiff in a tmux window under agent-deck #229 @paskal
- add herdr terminal-multiplexer launcher backend #228 @umputun

### Bug Fixes

- apply --include/--exclude prefixes to untracked files #228 @umputun

## v1.6.1 - 2026-06-07

### Improvements

- add shell completions for bash, zsh, and fish #226 @umputun

## v1.6.0 - 2026-06-07

### New Features

- scroll the diff view with J/K hotkeys #224 @steve-mackinnon
- add H/M/L screen-position motions to vim-motion preset #205 @andykog

### Bug Fixes

- drop redundant cmux close-surface to avoid killing the caller tab #225 @umputun

### Improvements

- don't fail the build when coverage submit fails bdfd5b8 @umputun

## v1.5.1 - 2026-06-06

### Bug Fixes

- show rename origin and render rename-aware diffs #223 @umputun

### Improvements

- bump github.com/mattn/go-runewidth from 0.0.23 to 0.0.24 #219 @dependabot
- bump github.com/alecthomas/chroma/v2 from 2.25.0 to 2.26.1 #218 @dependabot

### Other

- bump claude plugin to 0.8.13 and pi package to 0.3.1 4843785 @umputun

## v1.5.0 - 2026-05-31

### New Features

- parse multi-file git diffs piped to stdin #216 @asek-ll

### Improvements

- bump github.com/alecthomas/chroma/v2 from 2.24.1 to 2.25.0 #214 @dependabot

### Bug Fixes

- route popups to originating tab via pane tracking #210 @danruto

### Other

- Align Pi revdiff workflow with Claude review loop #213 @umputun

## v1.4.1 - 2026-05-22

### Bug Fixes

- detect cmux sessions with ghostty env #209 @umputun

## v1.4.0 - 2026-05-21

### New Features

- add annotation exit code for automation #206 @umputun

### Bug Fixes

- fix Zellij popup size handling #204 @umputun
- narrow revdiff review trigger #196 @umputun

## v1.3.0 - 2026-05-13

### New Features

- configurable annotation marker #185 @jknlsn
- make open-editor binding configurable via keymap (#190) #192 @umputun

### Improvements

- scale annot_list popup width up to 140 cols on wide terminals (#191) #195 @umputun

### Bug Fixes

- fix note about sandbox `excludedCommands` #189 @plasticine

### Other

- cleanup: drop dead annotationMarker field, broaden marker error message 572de2a

## v1.2.1 - 2026-05-12

### Improvements

- annotation visual-row chokepoint with row cache #183 @umputun

### Other

- pi revdiff review agent tool #182 @melonamin

## v1.2.0 - 2026-05-11

### New Features

- add --untracked flag to show untracked files in the tree #178 @umputun

### Bug Fixes

- tree/TOC wheel scrolls one entry per notch (not three) #181 @umputun
- coalesce diff-pane wheel events to unblock reverse scroll (#179) #180 @umputun

## v1.1.1 - 2026-05-08

### Improvements

- decouple mouse wheel from diff cursor #173 @umputun

## v1.1.0 - 2026-05-07

### New Features

- in-session search history recall (Up/Ctrl+P, Down/Ctrl+N) #171 @umputun

### Improvements

- bump github.com/alecthomas/chroma/v2 from 2.23.1 to 2.24.1 #168 @dependabot
- bump indirect deps (go-isatty, x/sys, x/text) to latest patch versions 86b530c

## v1.0.0 - 2026-05-01

First stable release. CLI flags, env vars, config file format, theme format, keybindings format, annotation output format, and plugin contracts (Claude Code, Codex, pi) are now considered stable — SemVer applies going forward, no breaking changes without a major version bump.

### New Features

- `--compare-old=<path> --compare-new=<path>` — two-file diff for rolling agent reviews #163 @rashpile
- `--wrap-indent` for hanging-indent wrap continuations on long markdown bullets #166 @umputun

### Improvements

- mute the `↪` wrap continuation marker with MutedFg #166 @umputun

## v0.28.0 - 2026-05-01

### New Features

- navigate annotations across files with }/{ keys #162 @umputun

## v0.27.1 - 2026-04-29

### Improvements

- colorblind-friendly gallery themes (light + dark) #157 @krajcik

### Bug Fixes

- render +/-/~ prefix with explicit fg on highlighted lines c406355
- force lipgloss truecolor profile to match raw-ANSI helpers 5d729f6
- wrap theme list non-selected names in normal fg ANSI 752138b
- widen border luminance on colorblind-light fe52088
- use search-match fg for prefix on collapsed search-match lines 37f1fea
- marketplace install command in plugin install instructions #159 @umputun

## v0.27.0 - 2026-04-27

### New Features

- --annotations flag preloads annotations from FormatOutput markdown #156 @tushkanin
- review info popup (i) with --description and aggregate stats #155 @melonamin

### Improvements

- shorten style.css cache TTL to 5 minutes 8425200
- optimize images, self-host fonts, fix CLS a663ef5

### Bug Fixes

- restore sticky sidebar by scoping mobile-only overflow 643aafa

## v0.26.1 - 2026-04-26

### New Features

- vertical scrollbar thumb on navigation pane right border #152 @umputun

## v0.26.0 - 2026-04-25

### New Features

- vertical scrollbar thumb on diff pane right border #151 @umputun

### Improvements

- fix canonical/sitemap mismatch and tighten meta tags 0de948e
- teach revdiff skill to recognize single-file review args 8016864

## v0.25.1 - 2026-04-24

### Improvements

- inline vim-motion mention in themes & keybindings card 29aa0f6
- add Vim motions feature card to site landing page b7465f0

### Bug Fixes

- persist theme into Application Options section #149 @umputun

## v0.25.0 - 2026-04-23

### New Features

- vim-motion preset (--vim-motion, off by default) #147 @umputun
- line-count labels on compact-mode dividers (⋯ N lines ⋯) #146 @umputun

### Bug Fixes

- avoid silent death and destructive fallback in cmux launcher a978f21

## v0.24.0 - 2026-04-23

### New Features

- leader-based chord keybindings (kitty-style ctrl+w>x) #143 @umputun
- mouse wheel and click support in overlay popups #144 @umputun

## v0.23.0 - 2026-04-22

### New Features

- add mouse support (scroll-wheel and left-click for pane and file selection) #142 @umputun

## v0.22.0 - 2026-04-21

### New Features

- add compact diff mode with `--compact` flag and `C` keybinding #135 @umputun
- add kitty ssh support #136 @kovstas

## v0.21.0 - 2026-04-20

### New Features

- add `R` keybinding to reload diff from VCS #123 @rashpile

### Bug Fixes

- eager commit-log fetch — fixes #122 (stale commit overlay vs current diff) #129 @umputun

## v0.20.0 - 2026-04-20

### New Features

- launcher override chain for Claude plugins #126 @umputun
- commit-info popup (i hotkey) for git, hg, and jj #119 @umputun

### Bug Fixes

- match --only patterns with ./ prefix and absolute entries #128 @umputun
- keep cursor on same screen row when paging #125 @umputun

## v0.19.2 - 2026-04-17

### Improvements

- add "??" shortcut for explanation requests, bump to 0.7.6 56067de
- add Claude Code integration card and group integration tiles 7225082

### Bug Fixes

- keep wrap and annotation rows visible at viewport bottom #118 @umputun
- suppress initial loading flash and drop stale file-list responses #117 @umputun
- propagate EDITOR/VISUAL through overlay backends 34e0989

## v0.19.1 - 2026-04-16

### Improvements

- add basic bundled theme 926c1b3
- add hg + jj support to skill helper scripts #116 @paskal
- convert jj helpers to methods and drop test-only hook 5c2bfd4

## v0.19.0 - 2026-04-16

### New Features

- Ctrl+E editor handoff for multi-line annotations #115 @umputun
- raise annotation char limit to 8000 6395e6d
- Add Jujutsu (jj) support #112 @nvahalik

### Improvements

- fix stale godoc comments in jj diff and directory readers fc5a15d
- replace manual ExternalEditor fake with moq-generated mock 25b3c16

## v0.18.1 - 2026-04-16

### Improvements

- structural refactor: split main.go, theme boundary cleanup, UI state consolidation #107 @umputun
- bump github.com/mattn/go-runewidth from 0.0.22 to 0.0.23 #106 @app/dependabot
- bump github.com/charmbracelet/x/ansi from 0.11.6 to 0.11.7 #105 @app/dependabot
- bump plugin versions (claude 0.7.4, planning 0.2.3, pi 0.1.1) 5555d85
- clean up dependencies and update Go version to 1.26 a98c168
- add ARCHITECTURE.md and slim CLAUDE.md 2efe306

### Bug Fixes

- fix mktemp file/path.XXXX.suffix bug #108 @tsimoshka
- fix exhaustive linter errors in action switch statements f714138

## v0.18.0 - 2026-04-13

### New Features

- add `--include` prefix filter flag #103 @rashpile
- opencode config docs #41 @hackmajoris

### Improvements

- add AUR install instructions #101 @kovstas
- extract overlay sub-package from model #99 @umputun
- add sandbox workaround for Ghostty and iTerm2 launchers ea38082
- add deb, rpm, and AUR install instructions to readme and site 6663e80
- improve opencode integration and add docs 4e8cda7

### Bug Fixes

- show single-column line numbers for full-context files #98 @rashpile

## v0.17.0 - 2026-04-12

### New Features

- add Mercurial VCS support #90 @paskal
- add history fallback to revdiff skill #95 @umputun

### Improvements

- extract style sub-package with Resolver/Renderer/SGR #92 @umputun
- extract sidepane sub-package with FileTree and TOC #93 @umputun
- extract worddiff sub-package with Differ type #96 @umputun
- add lint-scripts CI job, fix SC2181 shellcheck warnings #91 @paskal
- harden ci.yml caching and pin golangci-lint version 3b6559b
- pin hunk-centering test expectations to literals e50fade
- add status bar icons reference table f4421f3

### Bug Fixes

- center entire hunk in viewport during hunk navigation #83 @p4elkin

## v0.16.1 - 2026-04-10

### Improvements

- add revdiff review tasks to local zed config 215df34

### Bug Fixes

- soften auto-derived word-diff bg shift for better contrast 8ec62e5
- draw right scroll overflow glyph on DiffBg instead of line bg 282f174

## v0.16.0 - 2026-04-10

### New Features

- add horizontal scroll overflow indicators #89 @umputun
- make intra-line word-diff highlighting opt-in #88 @umputun
- add intra-line word-diff highlighting #87 @umputun
- add Codex CLI plugin for revdiff #86 @umputun
- add Zed integration task for running revdiff #77 @rashpile
- show explanations in revdiff TUI via --only e70c9c4

### Improvements

- wrap Zed tasks in JSON array and quote shell vars d84767a
- add clone step and symlink alternative to codex plugin install 7e1ea68
- add contribution guidelines for issues, PRs, and scope evaluation 7f45727

### Bug Fixes

- preserve syntax highlight foreground on wrapped lines #85 @umputun
- correct codex skill install path and remove dead plugin manifest f16be04
- use window_id instead of id in kitty overlay matcher aa83b55
- auto-detect staged-only changes and pass --staged to revdiff 249abf9

## v0.15.3 - 2026-04-09

### Bug Fixes

- suppress cmux send stdout to prevent output leak #81 @jimmyn
- load staged diff content for staged-only files in default mode #80 @sanchesfree

## v0.15.2 - 2026-04-09

### New Features

- add screenshot gallery with auto-rotating crossfade to site

### Improvements

- comprehensive code smells cleanup #76 @umputun

### Bug Fixes

- use raw ANSI for cursor and annotation to preserve DiffBg theme background
- change untracked files status icon from ? to ∅ to avoid conflict with help key
- set cursor-bg to match diff-bg in all bundled themes

## v0.15.1 - 2026-04-08

### Bug Fixes

- exclude file with no changes from file list #75 @daulet

## v0.15.0 - 2026-04-08

### New Features

- review history auto-save on quit #72 @umputun
- community themes, gallery, CLI install, and interactive selector #69 @melonamin
- pause review loop on explanation annotations

### Improvements

- layout-agnostic key bindings for non-Latin keyboards #71 @sanchesfree
- use CLAUDE_SKILL_DIR instead of CLAUDE_PLUGIN_ROOT #70 @rashpile
- handle long-running launcher on harnesses with short bash timeouts #51 @rashpile

### Bug Fixes

- shell-quote arguments in overlay launcher scripts #58 @melonamin
- add fsutil tests and handle SetStyle error in theme cancel

## v0.14.1 - 2026-04-08

### Bug Fixes

- truncate long diff lines to prevent overflow past right padding
- extend line bg after scroll so colored backgrounds fill at any offset

## v0.14.0 - 2026-04-08

### New Features

- show untracked and staged-only files in file tree (u toggle) (#62)
- reviewed file marks and A/M/D status indicators in file tree (#54)
- global hunk navigation (#59)
- zellij.dev support (#53)
- pi package integration (#52)

### Improvements

- split large files by concern (#65)
- move source packages into app/ directory (#49)
- consolidate assets into site/assets, remove root assets/
- bump revdiff plugin version to 0.5.0

### Bug Fixes

- annotation on last row of the view (#60)
- lowercase zellij name to match other terminal entries
- add missing feature cards and center install grid
- restore correct two-color logo in site/assets
- handle no-commits repo in detect-ref script
- use TMPDIR for temp files in launch script to avoid macOS sandbox restriction

## v0.13.0 - 2026-04-06

### New Features

- --stdin scratch-buffer review mode for piped content (#46)
- hunk keyword expansion in annotation output (#47)
- binary file detection with size delta and IsBinary flag (#44)
- two-column help overlay with colored section headers and keys
- zellij terminal support for floating pane overlay launcher

### Bug Fixes

- add right padding to prevent wrapped text from touching pane border (#45)
- enable word wrap by default for plan review

## v0.12.0 - 2026-04-06

### New Features

- git blame gutter toggle (B key) (#38)
- --line-numbers config option (#37)
- kaku terminal support for wezterm-based terminals (#42)
- cmux terminal support for overlay launcher (#35)
- Emacs vterm support (#33)
- project website and branding

### Improvements

- "beyond code review" section with use cases for --only flag

### Bug Fixes

- skip tmux -T title flag on versions older than 3.3 (#40)
- Safari iOS mobile layout issues (#39)
- improve site readability by lifting dark theme palette
- increase docs page font sizes

## v0.11.0 - 2026-04-05

### New Features

- custom keybindings via ~/.config/revdiff/keymap
- color theme system with 5 bundled themes (dracula, nord, gruvbox, solarized-dark, catppuccin-mocha)
- Ghostty terminal support
- line numbers gutter toggle (L key)

## v0.10.0 - 2026-04-05

### New Features

- add --all-files and --exclude modes (#19)
- add t hotkey to toggle tree/TOC pane visibility (#18)
- pass REVDIFF_CONFIG to overlay and add configurable popup size (#17)
- add revdiff-planning plugin for automatic plan review

### Bug Fixes

- fix TOC highlighted entry wrapping to two lines

## v0.9.0 - 2026-04-04

### New Features

- markdown TOC navigation pane for single-file full-context mode (#16)

### Improvements

- track vendor directory and update dependencies

## v0.8.0 - 2026-04-04

### New Features

- annotation list popup (`@` key) to view, navigate, and jump to any annotation across all files (#15)

## v0.7.2 - 2026-04-04

### Bug Fixes

- add `--collapsed` flag to start in collapsed diff mode, allowing users to persist preference via CLI, config file, or `REVDIFF_COLLAPSED` env var (#14)

## v0.7.1 - 2026-04-04

### New Features

- two-ref positional args: `revdiff base against` (e.g. `revdiff main feature`) for diffing between arbitrary refs (#13)
- `..` and `...` syntax supported in single arg (e.g. `revdiff main..feature`)
- validation: `--staged` rejected with two-ref or range diffs

## v0.7.0 - 2026-04-04

### New Features

- no-git file review mode: `--only` files without git changes shown as context-only with full annotation and syntax highlighting support (#12)
- standalone file review outside a git repo via `--only` (reads files directly from disk)

### Improvements

- plugin skill updated with file review mode guidance (v0.2.3)

## v0.6.0 - 2026-04-03

### New Features

- `--only`/`-F` flag to filter files by exact path or suffix, may be repeated (#11)
- shows "no files match --only filter" message when filter has no matches

## v0.5.0 - 2026-04-03

### New Features

- single-file auto-detection: when diff has exactly one file, hides the tree pane and gives full terminal width to the diff view (#10)

### Bug Fixes

- correct annotation input width to fit within diff pane, preventing cursor overflow

## v0.4.2 - 2026-04-03

### Bug Fixes

- wrap long annotations at pane width regardless of wrap mode

## v0.4.1 - 2026-04-03

### Bug Fixes

- center viewport on search match navigation (matches hunk navigation centering behavior)

### Improvements

- add project logo and move assets to `assets/` directory

## v0.4.0 - 2026-04-02

### New Features

- collapsed diff mode — toggle with `v`, shows final text with change markers, expand individual hunks with `.`
- status line with filename, diff stats, hunk position, and always-visible mode indicators (▼ ◉ ↩ ≋)
- help overlay — press `?` for organized keybinding reference, composited on top of content
- word wrap mode — toggle with `w`, wraps long lines with `↪` continuation markers, `--wrap` CLI flag
- vim-style `/` search in diff pane with `n`/`N` match navigation, `esc` to clear
- configurable search highlight colors (`--color-search-fg`, `--color-search-bg`)

### Improvements

- search highlighting uses background-only ANSI to preserve syntax colors within matches
- reverse video fallback for search highlights in `--no-colors` mode
- mode indicators always visible (muted when inactive, active foreground when on)
- muted pipe separators in status line using raw ANSI to preserve background
- truncate long filenames in tree pane to prevent selection highlight wrapping
- extract collapsed diff mode into separate file for maintainability

### Fixed

- help overlay renders on top of content instead of replacing it
- hunk count always shown in status line (not just when cursor is on changed line)
- singular/plural handling for "1 hunk" vs "N hunks"
- launch script flag parsing hardened for short flags and `-o`/`--output`

## v0.3.0 - 2026-04-02

### New Features

- add Q hotkey to discard annotations and quit without output (#4)
- update default color scheme to catppuccin-macchiato with warm accent colors

### Improvements

- expand Claude Code plugin section with usage examples and smart detection

## v0.2.4 - 2026-04-01

### New Features

- smart ref detection in Claude Code plugin — auto-detects branch and uncommitted state

### Fixed

- change hunk navigation hint from `[/]` to `[ ]` in status bar to avoid confusion with key grouping

## v0.2.3 - 2026-04-01

### Fixed

- resolve git repo root so revdiff works from subdirectories (#2)

### Improvements

- document supported terminal overlays for Claude Code plugin

## v0.2.2 - 2026-04-01

### Fixed

- remove default cursor background so triangle uses terminal default
- truncate long directory names from the left with ellipsis in file tree

## v0.2.1 - 2026-04-01

### Improvements

- replace diff cursor bar (▎) with solid triangle (▶)
- add `--color-cursor-fg` flag to customize cursor indicator color

## v0.2.0 - 2026-04-01

### New Features

- add reference docs for revdiff plugin skill (install, config, usage)

### Fixed

- remove spurious `colors=` line from `--dump-config` output
- add trigger words to plugin skill description
- isolate tests from user's real config file

## v0.1.1 - 2026-04-01

### New Features

- add `--output` flag to write annotations to file instead of stdout
- Claude Code plugin with terminal overlay launcher (tmux, kitty, wezterm)
- goreleaser config and GitHub Actions release workflow
- homebrew tap via `umputun/homebrew-apps`

### Fixed

- fix plugin launcher: resolve binary to absolute path, set cwd for overlay
- fix shell quoting in `--output` path argument
- add trigger words to plugin skill description

## v0.1.0 - 2026-04-01

Initial release.

### New Features

- two-pane TUI with file tree and colorized diff viewport
- syntax highlighting via Chroma with configurable themes (`--chroma-style`)
- inline annotations on any diff line (added, removed, or context)
- file-level annotations
- hunk navigation with `[` / `]` keys
- horizontal scrolling for long lines with left/right arrows
- filter file tree to show only annotated files
- structured annotation output to stdout
- config file support (`~/.config/revdiff/config`, INI format)
- fully customizable colors via CLI flags, env vars, or config file
- configurable pane backgrounds (tree, diff, status bar)
- `--no-colors` flag to disable all colors
- `--no-status-bar` flag to hide status bar
- `--tab-width` flag for tab-to-spaces conversion
- `--dump-config` to generate default config
