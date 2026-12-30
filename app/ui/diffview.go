package ui

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"github.com/umputun/revdiff/app/diff"
	"github.com/umputun/revdiff/app/ui/sidepane"
	"github.com/umputun/revdiff/app/ui/style"
	"github.com/umputun/revdiff/app/ui/worddiff"
)

// lineNumGutterWidth returns the total character width of the line number gutter.
// two-column layout: " " + oldNum(W) + " " + newNum(W) = 2*W + 2
// single-column layout: " " + num(W) = W + 1
func (m Model) lineNumGutterWidth() int {
	if m.file.singleColLineNum {
		return m.file.lineNumWidth + 1
	}
	return m.file.lineNumWidth*2 + 2
}

// lineNumGutter returns the formatted line number gutter string for a diff line.
// uses muted color via lipgloss style (StyleKeyLineNumber); safe here because the gutter
// is concatenated before content, so the lipgloss reset doesn't break outer backgrounds.
// two-column layout: " OOO NNN" where OOO is right-aligned old num, NNN is right-aligned new num.
// blank columns for adds (no old), removes (no new), and dividers (both blank).
// single-column layout: " NNN" — used for full-context files where OldNum == NewNum.
func (m Model) lineNumGutter(dl diff.DiffLine) string {
	w := m.file.lineNumWidth
	blank := strings.Repeat(" ", w)

	if m.file.singleColLineNum {
		var col string
		if dl.ChangeType == diff.ChangeDivider {
			col = blank
		} else {
			col = fmt.Sprintf("%*d", w, dl.NewNum)
		}
		return m.resolver.Style(style.StyleKeyLineNumber).Render(" " + col)
	}

	var oldCol, newCol string
	switch dl.ChangeType {
	case diff.ChangeDivider:
		oldCol, newCol = blank, blank
	case diff.ChangeAdd:
		oldCol = blank
		newCol = fmt.Sprintf("%*d", w, dl.NewNum)
	case diff.ChangeRemove:
		oldCol = fmt.Sprintf("%*d", w, dl.OldNum)
		newCol = blank
	default: // context
		oldCol = fmt.Sprintf("%*d", w, dl.OldNum)
		newCol = fmt.Sprintf("%*d", w, dl.NewNum)
	}

	gutter := " " + oldCol + " " + newCol
	return m.resolver.Style(style.StyleKeyLineNumber).Render(gutter)
}

// blameGutterWidth returns the total character width of the blame gutter.
// layout: " " + author(W) + " " + age(3) = W + 5
func (m Model) blameGutterWidth() int {
	return m.file.blameAuthorLen + 5
}

// blameGutter returns the formatted blame gutter string for a diff line.
// shows author name (truncated) and relative age for lines with NewNum; blank for removed lines and dividers.
// now is the reference time for computing relative age, passed from the render entry point.
func (m Model) blameGutter(dl diff.DiffLine, now time.Time) string {
	w := m.file.blameAuthorLen
	totalW := m.blameGutterWidth()
	blank := strings.Repeat(" ", totalW)

	lineNum := dl.NewNum
	if lineNum == 0 || dl.ChangeType == diff.ChangeDivider {
		return m.resolver.Style(style.StyleKeyLineNumber).Render(blank)
	}

	bl, ok := m.file.blameData[lineNum]
	if !ok {
		return m.resolver.Style(style.StyleKeyLineNumber).Render(blank)
	}

	author := runewidth.Truncate(bl.Author, w, "…")
	pad := w - runewidth.StringWidth(author)
	if pad > 0 {
		author += strings.Repeat(" ", pad)
	}

	age := diff.RelativeAge(bl.Time, now)
	gutter := " " + author + " " + age
	return m.resolver.Style(style.StyleKeyLineNumber).Render(gutter)
}

// hasBlameGutter returns true when the blame gutter should be rendered.
func (m Model) hasBlameGutter() bool {
	return m.modes.showBlame && len(m.file.blameData) > 0
}

// lineGutters returns the formatted line number and blame gutter strings for a diff line.
// returns empty strings for disabled gutters.
func (m Model) lineGutters(dl diff.DiffLine) (numGutter, blameGutter string) {
	if m.modes.lineNumbers {
		numGutter = m.lineNumGutter(dl)
	}
	if m.hasBlameGutter() {
		blameGutter = m.blameGutter(dl, m.blameNow)
	}
	return numGutter, blameGutter
}

// gutterExtra returns the total character width consumed by enabled gutters (line numbers + blame).
func (m Model) gutterExtra() int {
	w := 0
	if m.modes.lineNumbers {
		w += m.lineNumGutterWidth()
	}
	if m.hasBlameGutter() {
		w += m.blameGutterWidth()
	}
	return w
}

// gutterBlanks returns blank strings matching the widths of enabled gutters,
// used as padding for wrap continuation lines.
func (m Model) gutterBlanks() (numBlank, blameBlank string) {
	if m.modes.lineNumbers {
		numBlank = strings.Repeat(" ", m.lineNumGutterWidth())
	}
	if m.hasBlameGutter() {
		blameBlank = strings.Repeat(" ", m.blameGutterWidth())
	}
	return numBlank, blameBlank
}

// applyHorizontalScroll truncates content to the diff content width and applies horizontal scroll offset.
// when content overflows the viewport, shows double-angle overflow indicators («/») at the edges so
// the user can see more content exists in that direction. the left indicator replaces the first
// visible column; the right indicator reserves the last content column for a space separator and
// extends one column beyond cutWidth into the pane's right padding so the glyph sits flush against
// the right border. when the viewport is too narrow to fit both indicators plus inner content
// (cutWidth ≤ 2 with dual overflow, cutWidth ≤ 1 with single-side overflow), falls back to a plain
// cut without indicators. indicatorBg is the line background used for the left glyph and for the
// right indicator's leading space separator (so the colored line extends naturally through the
// content area); the right glyph itself is always drawn on DiffBg by rightScrollIndicator so it
// reads as pane chrome, not as part of the line. the returned width may equal cutWidth+1 when
// right overflow is present, which extendLineBg treats as a no-op (current > target).
// truncates whenever the viewport has room (cutWidth > 0), even when scroll offset is zero, to
// prevent long lines from overflowing the right padding. when cutWidth ≤ 0 (pathologically narrow
// terminal with wide gutters), returns the content unchanged.
func (m Model) applyHorizontalScroll(content string, indicatorBg style.Color) string {
	cutWidth := m.diffContentWidth() - m.gutterExtra()
	if cutWidth <= 0 {
		return content
	}
	origWidth := lipgloss.Width(content)
	start := m.layout.scrollX
	end := m.layout.scrollX + cutWidth

	hasLeftOverflow := start > 0 && origWidth > start
	hasRightOverflow := origWidth > end

	if !hasLeftOverflow && !hasRightOverflow {
		return ansi.Cut(content, start, end)
	}

	// reserve columns for indicators: left takes 1 visible col (replaces first col),
	// right reserves 1 col for a space separator and then extends 1 col beyond cutWidth
	// into the pane's right padding so the arrow sits flush against the border.
	innerStart := start
	innerEnd := end
	if hasLeftOverflow {
		innerStart++
	}
	if hasRightOverflow {
		innerEnd--
	}
	if innerEnd <= innerStart {
		// viewport too narrow to fit inner content plus indicators; fall back to plain cut
		return ansi.Cut(content, start, end)
	}

	var b strings.Builder
	if hasLeftOverflow {
		b.WriteString(m.leftScrollIndicator(indicatorBg))
	}
	b.WriteString(ansi.Cut(content, innerStart, innerEnd))
	if hasRightOverflow {
		b.WriteString(m.rightScrollIndicator(indicatorBg))
	}
	return b.String()
}

// plainHorizontalCut truncates content to the diff content width and applies horizontal scroll
// offset without emitting any overflow indicators. used for wrap-mode divider lines where
// indicators would contradict the "unwrapped mode only" design intent.
func (m Model) plainHorizontalCut(content string) string {
	cutWidth := m.diffContentWidth() - m.gutterExtra()
	if cutWidth <= 0 {
		return content
	}
	return ansi.Cut(content, m.layout.scrollX, m.layout.scrollX+cutWidth)
}

// leftScrollIndicator renders the left-side scroll overflow glyph («) using raw ANSI sequences
// so it doesn't break outer lipgloss backgrounds. the « replaces the first visible content column,
// so it belongs to the line and uses lineBg for its background; empty string emits foreground only.
// in no-colors mode, falls back to reverse video.
func (m Model) leftScrollIndicator(lineBg style.Color) string {
	return m.scrollIndicatorANSI("«", lineBg, lineBg, false)
}

// rightScrollIndicator renders the right-side scroll overflow glyph (») prefixed with a space
// separator so the glyph doesn't touch the last content character. uses raw ANSI sequences so it
// doesn't break outer lipgloss backgrounds. the leading space carries lineBg so the colored line
// extends contiguously through the content area, while the » glyph itself is drawn on DiffBg so it
// visually sits on pane chrome (matching the surrounding right-padding column) rather than on the
// line's colored bg. in no-colors mode, falls back to reverse video.
func (m Model) rightScrollIndicator(lineBg style.Color) string {
	return m.scrollIndicatorANSI("»", lineBg, m.resolver.Color(style.ColorKeyDiffPaneBg), true)
}

// scrollIndicatorANSI builds the ANSI-encoded indicator string shared by left and right variants.
// leadingSpace controls whether a separator space is emitted before the glyph (drawn on spaceBg);
// glyphBg is the background for the glyph itself. the two can differ so the right indicator can
// keep its separator on the line bg (letting the colored content area extend naturally) while
// drawing its glyph on DiffBg to read as pane chrome. only emits the fg/bg reset sequences we
// actually set, so callers that pass an empty bg (or a theme with empty Muted) don't accidentally
// trash inherited pane background or foreground.
func (m Model) scrollIndicatorANSI(glyph string, spaceBg, glyphBg style.Color, leadingSpace bool) string {
	if m.cfg.noColors {
		prefix := ""
		if leadingSpace {
			prefix = " "
		}
		return prefix + "\033[7m" + glyph + "\033[27m"
	}
	var b strings.Builder
	if leadingSpace {
		if spaceBg != "" {
			b.WriteString(string(spaceBg))
		}
		b.WriteString(" ")
		if spaceBg != "" {
			b.WriteString("\033[49m")
		}
	}
	if glyphBg != "" {
		b.WriteString(string(glyphBg))
	}
	fg := m.resolver.Color(style.ColorKeyMutedFg)
	if fg != "" {
		b.WriteString(string(fg))
	}
	b.WriteString(glyph)
	if fg != "" {
		b.WriteString("\033[39m")
	}
	if glyphBg != "" {
		b.WriteString("\033[49m")
	}
	return b.String()
}

// renderDiff renders the current file's diff lines with styling, cursor highlight,
// and injected annotation lines.
func (m Model) renderDiff() string {
	if m.file.loadErr != nil {
		return fmt.Sprintf("error loading diff: %v", m.file.loadErr)
	}
	if len(m.file.lines) == 0 {
		return "  no changes"
	}

	m.blameNow = time.Now()

	if m.modes.collapsed.enabled {
		return m.renderCollapsedDiff()
	}

	m.search.matchSet = m.buildSearchMatchSet()

	annotationMap, fileComment := m.buildAnnotationMap()
	var b strings.Builder
	m.renderFileAnnotationHeader(&b, fileComment)

	m.renderCache.rebase(m.globalRenderKey(), len(m.file.lines))
	// a large diff assembles into megabytes; without this the builder reallocates its way
	// there on every render. the previous render's size is the right estimate because
	// consecutive renders differ by a line or two.
	if n := m.renderCache.lastLen; n > 0 {
		b.Grow(n)
	}
	for i, dl := range m.file.lines {
		flags := m.lineRenderFlags(i, annotationMap)
		if block, ok := m.renderCache.get(i, flags); ok {
			b.WriteString(block)
			continue
		}
		var lb strings.Builder
		m.renderDiffLine(&lb, i, dl)
		m.renderAnnotationOrInput(&lb, i, annotationMap)
		block := lb.String()
		m.renderCache.put(i, flags, block)
		b.WriteString(block)
	}
	m.renderCache.lastLen = b.Len()
	return b.String()
}

// globalRenderKey captures every comparable input to a line's rendered block that
// is not per-line. A change to any field invalidates the whole cache, so the key
// must list everything renderDiffLine and renderAnnotationOrInput read beyond the
// line itself — a missing field means stale rows painted after that state moves.
// TestModel_RenderDiffCacheMatchesColdRender exercises the list, but only as far as
// goldenStates reaches: a field is covered only when some pair of states differs in it
// while still producing a cache hit. searchTerm was missing here and the matrix could not
// see it, because its single search state made every pair flip searchMatch and miss. Add a
// state alongside any field added here, or the gap moves with you.
//
// Five inputs are absent because they are not comparable, and all five invalidate
// through invalidateRenderCaches instead — see its doc for the contract: the style
// resolver, file.blameData, file.highlighted, file.intraRanges and file.fenced. The
// last three are additionally covered today by loadSeq/fileName (handleFileLoaded)
// and the wordDiff key field, but that is a property of their current mutation sites,
// not a guarantee: any new path that re-highlights, recomputes intra-line ranges or
// recomputes fence state owes an explicit invalidation.
func (m Model) globalRenderKey() globalRenderKey {
	k := globalRenderKey{
		contentWidth: m.diffContentWidth(), scrollX: m.layout.scrollX,
		wrap: m.modes.wrap, lineNumbers: m.modes.lineNumbers,
		showBlame: m.modes.showBlame, wordDiff: m.modes.wordDiff,
		noColors: m.cfg.noColors, tabSpaces: m.cfg.tabSpaces, searchTerm: m.search.term,
		annotPrefix: m.cfg.annotPrefix, annotFilePrefix: m.cfg.annotFilePrefix,
		fileName: m.file.name, loadSeq: m.file.loadSeq,
		lineNumWidth: m.file.lineNumWidth, singleColLineNum: m.file.singleColLineNum,
		blameAuthorLen: m.file.blameAuthorLen,
		annotating:     m.annot.annotating, fileAnnotating: m.annot.fileAnnotating,
	}
	// the blame gutter renders a relative age, so its text drifts with wall time even
	// when nothing else moves. bucket to the minute: blame-off sessions never pay, and
	// a blame-on session rebuilds at most once a minute instead of showing frozen ages.
	if m.modes.showBlame {
		k.blameMinute = m.blameNow.Truncate(time.Minute).Unix()
	}
	return k
}

// lineRenderFlags captures the per-line state a cached block was rendered under.
func (m Model) lineRenderFlags(idx int, annotationMap map[annotLineKey]string) lineRenderFlags {
	f := lineRenderFlags{
		cursor:      m.isCursorLine(idx),
		searchMatch: m.search.matchSet[idx],
	}
	// the live input row carries textinput's own state (value, cursor position), which is
	// not reducible to a comparable key — mark it uncacheable rather than key on it.
	if m.annot.annotating && !m.annot.fileAnnotating && idx == m.nav.diffCursor {
		f.liveInput = true
		return f
	}
	if len(annotationMap) == 0 {
		return f
	}
	dl := m.file.lines[idx]
	if dl.ChangeType != diff.ChangeDivider {
		if comment, ok := annotationMap[annotLineKey{line: m.diffLineNum(dl), changeType: dl.ChangeType}]; ok {
			f.comment = comment
			f.hasComment = true
			f.annotCursor = idx == m.nav.diffCursor && m.annot.cursorOnAnnotation && m.layout.focus == paneDiff
		}
	}
	return f
}

// buildAnnotationMap creates a lookup map of line annotations for the current file.
// returns the annotation map and the file-level comment (empty if none).
func (m Model) buildAnnotationMap() (annotations map[annotLineKey]string, fileComment string) {
	all := m.store.Get(m.file.name)
	annotations = make(map[annotLineKey]string, len(all))
	for _, a := range all {
		if a.Line == 0 {
			fileComment = a.Comment
			continue
		}
		annotations[annotLineKey{line: a.Line, changeType: diff.ChangeType(a.Type)}] = a.Comment
	}
	return annotations, fileComment
}

// renderFileAnnotationHeader writes the file-level annotation or input to the builder.
func (m Model) renderFileAnnotationHeader(b *strings.Builder, fileComment string) {
	// when actively editing a file-level annotation, always show the input widget
	if m.annot.annotating && m.annot.fileAnnotating {
		line := " " + m.renderer.AnnotationInline(m.annotRule()+m.annotFilePrefix()) + m.annot.input.View()
		// strip textinput's unstyled trailing padding so extendLineBg can re-pad with DiffBg
		line = strings.TrimRight(line, " ")
		b.WriteString(m.extendLineBg(line, m.resolver.Color(style.ColorKeyDiffPaneBg)) + "\n")
		return
	}

	// gate on hasFileAnnotation, not fileComment != "": an empty-body file-level
	// annotation loaded via --annotations still reserves a viewport row via
	// hasFileAnnotation+wrappedAnnotationLineCount, and the chokepoint emits a
	// single prefix-only row when body is empty. routing through fileComment != ""
	// would skip paint while the height query still reserves the row.
	if m.hasFileAnnotation() {
		cursor := " "
		if m.nav.diffCursor == -1 && m.layout.focus == paneDiff {
			cursor = m.renderer.DiffCursor(m.cfg.noColors)
		}
		m.renderWrappedAnnotation(b, cursor, m.annotFilePrefix(), fileComment)
	}
}

// renderDiffLine writes a single styled diff line (with cursor highlight) to the builder.
// when wrap mode is active, long lines are broken at word boundaries with ↪ continuation markers.
func (m Model) renderDiffLine(b *strings.Builder, idx int, dl diff.DiffLine) {
	isCursor := m.isCursorLine(idx)
	if isCursor {
		m.resolver = m.resolver.CursorLine()
	}

	lineContent, textContent, hasHighlight := m.prepareLineContent(idx, dl)
	textContent = m.applyIntraLineHighlight(idx, dl.ChangeType, textContent)
	isSearchMatch := m.search.matchSet[idx]

	// wrap mode: break long lines at word boundaries (dividers are short, skip them)
	if m.modes.wrap && dl.ChangeType != diff.ChangeDivider {
		m.renderWrappedDiffLine(b, idx, dl, lineContent, textContent, hasHighlight, isCursor, isSearchMatch)
		return
	}

	numGutter, blGutter := m.lineGutters(dl)

	var content string
	if dl.ChangeType == diff.ChangeDivider {
		content = m.resolver.Style(style.StyleKeyLineNumber).Render(" " + lineContent)
	} else {
		content = m.styleDiffContent(dl.ChangeType, m.linePrefix(dl.ChangeType), textContent, hasHighlight, isSearchMatch)
	}

	lineBg := m.resolver.LineBg(dl.ChangeType)
	// wrap mode divider fallthrough: dividers are unwrapped even in wrap mode, but indicators
	// only belong in unwrapped mode globally, so skip them for this edge case.
	if m.modes.wrap && dl.ChangeType == diff.ChangeDivider {
		content = m.plainHorizontalCut(content)
	} else {
		content = m.applyHorizontalScroll(content, m.resolver.IndicatorBg(dl.ChangeType))
	}
	content = m.extendLineBg(content, lineBg)

	cursor := " "
	if isCursor {
		cursor = m.renderer.DiffCursor(m.cfg.noColors)
	}
	b.WriteString(cursor + numGutter + blGutter + content + "\n")
}

// renderWrappedDiffLine renders a diff line with word wrapping, producing continuation lines with ↪ markers.
// raw is the plain line text from prepareLineContent, the same text wrappedLineCount
// wraps, so drawing and counting can't drift apart.
func (m Model) renderWrappedDiffLine(b *strings.Builder, idx int, dl diff.DiffLine, raw, textContent string, hasHighlight, isCursor, isSearchMatch bool) {
	numGutter, blGutter := m.lineGutters(dl)
	numBlank, blBlank := m.gutterBlanks()

	visualLines, hang := m.wrapRows(idx, raw, textContent)
	for i, vl := range visualLines {
		ng := numBlank
		bg := blBlank
		var styled string
		if i == 0 {
			ng = numGutter
			bg = blGutter
			styled = m.styleDiffContent(dl.ChangeType, m.linePrefix(dl.ChangeType), vl, hasHighlight, isSearchMatch)
		} else {
			// non-collapsed wrap path applies search highlight per-word via
			// highlightSearchMatches inside styleDiffContent (the surrounding lipgloss
			// LineStyle stays add/remove/context, never SearchMatch), so the marker
			// does not need the no-colors reverse-video fallback even on a search-matched
			// row — pass false.
			styled = m.styledWrapMarker(m.resolver.LineBg(dl.ChangeType), false, hang) + m.styleDiffContent(dl.ChangeType, "", vl, hasHighlight, isSearchMatch)
		}
		styled = m.extendLineBg(styled, m.resolver.LineBg(dl.ChangeType))

		cursor := " "
		if i == 0 && isCursor {
			cursor = m.renderer.DiffCursor(m.cfg.noColors)
		}
		b.WriteString(cursor + ng + bg + styled + "\n")
	}
}

// wrappedLineCount returns the number of visual rows a diff line occupies.
// returns 1 when wrap mode is off or for divider lines.
// stays in sync with both renderers (renderWrappedDiffLine and renderWrappedCollapsedLine)
// because all three split lines with the same wrapRows call.
func (m Model) wrappedLineCount(idx int) int {
	if !m.modes.wrap || idx < 0 || idx >= len(m.file.lines) {
		return 1
	}
	dl := m.file.lines[idx]
	if dl.ChangeType == diff.ChangeDivider {
		return 1
	}

	raw, textContent, _ := m.prepareLineContent(idx, dl)
	rows, _ := m.wrapRows(idx, raw, textContent)
	return len(rows)
}

// mdLeadRe captures the structural lead of a markdown line: indentation and
// blockquote markers (group 1), then an optional bullet or ordered-list marker
// with an optional task box (group 2).
var mdLeadRe = regexp.MustCompile(`^((?:[ ]*>[ ]?)*[ ]*)((?:[-*+]|\d{1,9}[.)])[ ]+(?:\[[ xX]\][ ]+)?)?`)

// wrapLead returns the visible width of a markdown line's lead and the hanging
// prefix its continuation rows carry so they line up under the first row's text:
// list markers and task boxes hang, blockquote markers repeat so a wrapped quote
// still reads as a quote. only with --wrap-hang, only for markdown files, and
// not for fence lines or fenced code, whose text is not markdown structure.
// fence state comes from markdownFences, which is best effort across hidden gaps.
func (m Model) wrapLead(idx int, raw string) (width int, hang string) {
	if !m.cfg.wrapHang || !m.isMarkdownFile(m.file.name) {
		return 0, ""
	}
	if idx >= 0 && idx < len(m.file.fenced) && m.file.fenced[idx] {
		return 0, ""
	}
	sm := mdLeadRe.FindStringSubmatch(raw)
	if sm == nil {
		return 0, ""
	}
	quote, list := sm[1], sm[2]
	return len(quote) + len(list), quote + strings.Repeat(" ", len(list))
}

// markdownFences marks the lines of a markdown file that are fence lines or sit
// inside fenced code, with the TOC's rules: an opening fence is 3+ backticks or
// tildes, a closing fence uses the same character, is at least as long and has
// nothing else on the line. in a diff the old side (context and removed lines)
// and the new side (context and added lines) are tracked separately, so a
// changed fence line does not flip the state twice; context lines follow the
// new side. tracking is best effort across hidden gaps: a hunk that starts
// inside a fence after a divider (compact mode, multi-file stdin) is read as
// outside it, because the opening fence is not among the loaded lines.
func (m Model) markdownFences() []bool {
	fenced := make([]bool, len(m.file.lines))
	var oldSide, newSide fenceState
	for i, dl := range m.file.lines {
		switch dl.ChangeType {
		case diff.ChangeDivider:
		case diff.ChangeRemove:
			fenced[i] = oldSide.step(dl.Content)
		case diff.ChangeAdd:
			fenced[i] = newSide.step(dl.Content)
		default:
			oldSide.step(dl.Content)
			fenced[i] = newSide.step(dl.Content)
		}
	}
	return fenced
}

// fenceState tracks one side of a markdown file through fenced code blocks.
type fenceState struct {
	char rune // '`' or '~' while inside a fenced block, 0 outside
	size int  // length of the opening fence
}

// step advances the state over one line and reports whether the line is a
// fence line or inside fenced code.
func (f *fenceState) step(content string) bool {
	trimmed := strings.TrimSpace(content)
	ch, n := sidepane.FencePrefix(trimmed)
	switch {
	case f.char == 0 && n >= 3:
		f.char, f.size = ch, n
		return true
	case f.char != 0 && ch == f.char && n >= f.size && strings.TrimSpace(trimmed[n:]) == "":
		f.char, f.size = 0, 0
		return true
	}
	return f.char != 0
}

// wrapRows splits line idx into visual rows. raw is the plain line text and
// content the same text with ANSI styling (identical visible columns). a line
// with a hanging lead keeps the lead on its first row and wraps the rest at the
// width left after it; its continuation rows draw the returned hang in place of
// the --wrap-indent padding, so it wraps against wrapBaseWidth with no indent
// reserved. other lines wrap at wrapWidth as before.
func (m Model) wrapRows(idx int, raw, content string) (rows []string, hang string) {
	base := m.wrapBaseWidth()
	leadW, hang := m.wrapLead(idx, raw)
	if leadW == 0 || leadW >= len(raw) || base-leadW < wrapMinContent {
		return m.wrapContent(content, m.wrapWidth()), ""
	}
	if ansi.StringWidth(content) <= base {
		return []string{content}, ""
	}
	head := ansi.Truncate(content, leadW, "")
	rows = m.wrapContent(ansi.TruncateLeft(content, leadW, ""), base-leadW)
	rows[0] = head + rows[0]
	return rows, hang
}

// wrapContent wraps text content at the given width using word boundaries.
// returns a slice of visual lines (at least one). handles ANSI escape sequences.
// re-emits active SGR state (foreground, bold, italic) at the start of each continuation line
// because ansi.Wrap does not preserve ANSI state across inserted newlines.
func (m Model) wrapContent(content string, width int) []string {
	if width <= 0 {
		return []string{content}
	}
	wrapped := ansi.Wrap(content, width, "")
	lines := strings.Split(wrapped, "\n")
	if len(lines) <= 1 {
		return lines
	}
	return m.sgr.Reemit(lines)
}

// prepareLineContent returns the display-ready content for a diff line with tabs replaced.
// returns the raw line content, the best available content (highlighted if available), and whether highlight was used.
func (m Model) prepareLineContent(idx int, dl diff.DiffLine) (lineContent, textContent string, hasHighlight bool) {
	lineContent = strings.ReplaceAll(dl.Content, "\t", m.cfg.tabSpaces)
	hasHighlight = idx < len(m.file.highlighted)
	textContent = lineContent
	if hasHighlight {
		textContent = strings.ReplaceAll(m.file.highlighted[idx], "\t", m.cfg.tabSpaces)
	}
	return lineContent, textContent, hasHighlight
}

// applyIntraLineHighlight inserts ANSI background markers for intra-line word-diff ranges.
// returns textContent unchanged when no intra-line ranges are available for the given line.
// uses WordAddBg/WordRemoveBg for color mode and reverse-video for no-color mode.
func (m Model) applyIntraLineHighlight(idx int, changeType diff.ChangeType, textContent string) string {
	if idx >= len(m.file.intraRanges) || m.file.intraRanges[idx] == nil {
		return textContent
	}
	if changeType != diff.ChangeAdd && changeType != diff.ChangeRemove {
		return textContent
	}

	ranges := m.file.intraRanges[idx]
	if len(ranges) == 0 {
		return textContent
	}

	var hlOn, hlOff string
	if m.cfg.noColors {
		hlOn = "\033[7m"   // reverse video
		hlOff = "\033[27m" // reverse video off
	} else {
		switch changeType { //nolint:exhaustive // only add/remove relevant
		case diff.ChangeAdd:
			hlOn = string(m.resolver.WordDiffBg(diff.ChangeAdd))
			hlOff = string(m.resolver.LineBg(diff.ChangeAdd)) // restore line bg
		case diff.ChangeRemove:
			hlOn = string(m.resolver.WordDiffBg(diff.ChangeRemove))
			hlOff = string(m.resolver.LineBg(diff.ChangeRemove)) // restore line bg
		}
	}

	if hlOn == "" {
		return textContent
	}

	return m.differ.InsertHighlightMarkers(textContent, ranges, hlOn, hlOff)
}

// linePrefix returns the 3-character gutter prefix for a given change type.
func (m Model) linePrefix(changeType diff.ChangeType) string {
	switch changeType {
	case diff.ChangeAdd:
		return " + "
	case diff.ChangeRemove:
		return " - "
	default:
		return "   "
	}
}

// wrapPrefixForHighlight wraps the +/-/~ prefix in explicit raw ANSI fg when
// chroma highlighting is on. Highlighted line styles intentionally set only
// background (chroma owns per-token fg for content), so the prefix would
// otherwise inherit the terminal default fg and may render invisibly on
// light theme backgrounds. An empty prefix is returned unchanged so callers
// passing "" (e.g. wrap-mode continuation rows that style the marker themselves)
// don't pay for an empty fg-set + fg-reset SGR pair on every row.
func (m Model) wrapPrefixForHighlight(prefix string, fg style.Color, hasHighlight bool) string {
	if !hasHighlight || fg == "" || prefix == "" {
		return prefix
	}
	return string(fg) + prefix + string(style.ResetFg)
}

// styledWrapMarker returns the " ↪ " continuation marker styled with MutedFg
// on the given line background via raw ANSI, optionally followed by N bg-padded
// spaces (where N is m.effectiveWrapIndent — the configured wrapIndent unless
// the pane is too narrow to keep enough content width, see wrapWidth) so
// continuation content visually hangs under the first row's content rather than
// aligning with new bullets/items at the same column. A non-empty hang (the
// --wrap-hang prefix from wrapRows) replaces that padding: it is drawn in the
// marker's muted color right after the marker, and the indent is not added. Matches the muted treatment
// of «/» horizontal scroll indicators (see scrollIndicatorANSI) — both gutter-chrome
// glyphs use ColorKeyMutedFg via raw ANSI rather than going through lipgloss so
// they do not inherit chroma syntax color or change-line foreground. The two
// helpers stay separate because scrollIndicatorANSI also handles split bg semantics
// (line-bg space + DiffBg glyph) that the wrap marker does not need (the wrap
// marker is gutter-only chrome, never overlaid on content). An empty bg here
// falls back to DiffPaneBg so context rows (which have no LineBg unless they are
// a tinted cursor line) still match the surrounding pane.
//
// searchMatch toggles the no-colors behavior: when true and --no-colors is on,
// the marker emits a reverse-video wrap to match the SearchMatch lipgloss style
// (which renders as Reverse in plain mode), preventing a plain ↪ marker from
// sitting on a reverse-video content row. In colored mode the caller already
// flipped bg to SearchBg, so searchMatch is a no-op on the colored path.
//
// In --no-colors mode without search match, all color lookups return empty and
// the marker degrades to plain " ↪ " plus the hang or the indent spaces; with a
// search match the reverse-video wrap covers the hang too.
func (m Model) styledWrapMarker(bg style.Color, searchMatch bool, hang string) string {
	if m.cfg.noColors && searchMatch {
		pad := hang // a hang replaces the --wrap-indent padding
		if pad == "" {
			pad = strings.Repeat(" ", m.effectiveWrapIndent())
		}
		return "\033[7m ↪ " + pad + "\033[27m"
	}
	if bg == "" {
		bg = m.resolver.Color(style.ColorKeyDiffPaneBg)
	}
	muted := m.resolver.Color(style.ColorKeyMutedFg)
	indent := m.effectiveWrapIndent()
	var b strings.Builder
	if bg != "" {
		b.WriteString(string(bg))
	}
	if muted != "" {
		b.WriteString(string(muted))
	}
	b.WriteString(" ↪ " + hang) // the hang (blockquote markers included) stays in the marker's muted color
	if muted != "" {
		b.WriteString("\033[39m")
	}
	if hang == "" && indent > 0 {
		b.WriteString(strings.Repeat(" ", indent))
	}
	if bg != "" {
		b.WriteString("\033[49m")
	}
	return b.String()
}

// highlightSearchMatches wraps each occurrence of the search term in the visible text
// with ANSI background color sequence (preserving syntax foreground within matches).
// works with both plain text and ANSI-coded content by stripping ANSI to find match positions.
// changeType is used to restore the correct line background after each match
// instead of resetting to terminal default, which would break word-diff and line bg overlays.
func (m Model) highlightSearchMatches(s string, changeType diff.ChangeType) string {
	if m.search.term == "" {
		return s
	}

	// find match positions in visible (ANSI-stripped) text
	plain := ansi.Strip(s)
	plainLower := strings.ToLower(plain)
	term := strings.ToLower(m.search.term)
	if !strings.Contains(plainLower, term) {
		return s
	}

	// collect all match ranges as byte offsets in ANSI-stripped text
	var matches []worddiff.Range
	offset := 0
	for {
		idx := strings.Index(plainLower[offset:], term)
		if idx < 0 {
			break
		}
		start := offset + idx
		matches = append(matches, worddiff.Range{Start: start, End: start + len(term)})
		offset = start + len(term)
	}
	if len(matches) == 0 {
		return s
	}

	// background-only highlight preserves syntax foreground colors within matches.
	// restore to line bg after each match instead of terminal default (\033[49m]),
	// so word-diff and line bg overlays are not broken by search highlights.
	searchBg := m.resolver.Color(style.ColorKeySearchBg)
	hlOn := string(searchBg)
	hlOff := "\033[49m"
	if hlOn == "" {
		// no-colors mode: fall back to reverse video so matches remain visible
		hlOn = "\033[7m"
		hlOff = "\033[27m"
	} else if bg := m.resolver.LineBg(changeType); bg != "" {
		hlOff = string(bg)
	}

	return m.differ.InsertHighlightMarkers(s, matches, hlOn, hlOff)
}

// styleDiffContent applies the appropriate line style based on change type.
// does NOT extend backgrounds — callers must apply extendLineBg after applyHorizontalScroll
// (non-wrap paths) or directly after styling (wrap paths where scroll is not used).
func (m Model) styleDiffContent(changeType diff.ChangeType, prefix, content string, hasHighlight, isSearchMatch bool) string {
	if isSearchMatch && m.search.term != "" {
		content = m.highlightSearchMatches(content, changeType)
	}
	prefix = m.wrapPrefixForHighlight(prefix, m.resolver.LineFg(changeType), hasHighlight)
	return m.resolver.LineStyle(changeType, hasHighlight).Render(prefix + content)
}

// extendLineBg extends a styled line's background to the full diff content width
// using raw ANSI sequences. this ensures add/remove/modify backgrounds fill the entire line.
// subtracts line number gutter width when line numbers are enabled.
func (m Model) extendLineBg(styled string, bg style.Color) string {
	if bg == "" {
		return styled
	}
	// target = content area minus cursor bar (1) minus gutters (if on)
	// diffContentWidth() already excludes cursor bar; subtract gutters if enabled
	// diffContentWidth() already includes right padding, just subtract gutters
	targetWidth := m.diffContentWidth() - m.gutterExtra()
	currentWidth := lipgloss.Width(styled)
	if pad := targetWidth - currentWidth; pad > 0 {
		return styled + string(bg) + strings.Repeat(" ", pad) + "\033[49m"
	}
	return styled
}

// renderAnnotationOrInput writes the annotation input or existing annotation below a diff line.
func (m Model) renderAnnotationOrInput(b *strings.Builder, idx int, annotationMap map[annotLineKey]string) {
	if m.annot.annotating && !m.annot.fileAnnotating && idx == m.nav.diffCursor {
		line := " " + m.renderer.AnnotationInline(m.annotRule()+m.annotPrefix()) + m.annot.input.View()
		// strip textinput's unstyled trailing padding so extendLineBg can re-pad with DiffBg
		line = strings.TrimRight(line, " ")
		b.WriteString(m.extendLineBg(line, m.resolver.Color(style.ColorKeyDiffPaneBg)) + "\n")
		return
	}
	dl := m.file.lines[idx]
	if dl.ChangeType != diff.ChangeDivider {
		key := annotLineKey{line: m.diffLineNum(dl), changeType: dl.ChangeType}
		if comment, ok := annotationMap[key]; ok {
			cursor := " "
			if idx == m.nav.diffCursor && m.annot.cursorOnAnnotation && m.layout.focus == paneDiff {
				cursor = m.renderer.DiffCursor(m.cfg.noColors)
			}
			m.renderWrappedAnnotation(b, cursor, m.annotPrefix(), comment)
		}
	}
}

// renderWrappedAnnotation writes an annotation line with word wrapping.
// annotations always wrap regardless of wrapMode since they contain prose.
// delegates all wrap+style logic to annotationVisualRows (the chokepoint); this
// painter only prepends the cursor cell on row 0 and pads each visual row with
// DiffPaneBg via extendLineBg so themed pane backgrounds extend across the full
// width rather than falling back to terminal default on the right portion.
func (m Model) renderWrappedAnnotation(b *strings.Builder, cursor, prefix, body string) {
	rows := m.annotationVisualRows(prefix, body)
	if len(rows) == 0 {
		return
	}
	paneBg := m.resolver.Color(style.ColorKeyDiffPaneBg)
	for i, row := range rows {
		c := " "
		if i == 0 {
			c = cursor
		}
		b.WriteString(m.extendLineBg(c+row, paneBg) + "\n")
	}
}

const (
	wrapGutterWidth = 3  // wrap gutter prefix width: " + ", " - ", "   ", " ↪ "
	wrapMinContent  = 10 // minimum content width per visual row when wrap-indent is active
)

// wrapWidth returns the available width for wrapped content (diff content minus
// gutter prefix and extra gutters). when wrapIndent > 0, an additional indent is
// reserved so continuation rows can prepend that many spaces after the ↪ marker
// without overflowing the pane. as a side effect, the first visual row also
// wraps at the indent-reduced width — content that would otherwise fit edge-to-edge
// can wrap one row earlier than necessary. acceptable trade-off vs. the complexity
// of asymmetric wrapping (different widths per visual row).
//
// guards against pathologically large wrapIndent values (or narrow terminals) that
// would push content below wrapMinContent: in that case the indent is silently
// disabled for this render so wrap mode stays usable. wrap mode skips horizontal
// scroll, so a sub-zero return here would let long lines overflow the pane.
func (m Model) wrapWidth() int {
	base := m.wrapBaseWidth()
	if base-m.cfg.wrapIndent < wrapMinContent {
		return base
	}
	return base - m.cfg.wrapIndent
}

// wrapBaseWidth returns the width wrapped content gets before any --wrap-indent
// reservation: diff content width minus the gutter prefix and extra gutters.
func (m Model) wrapBaseWidth() int {
	return m.diffContentWidth() - wrapGutterWidth - m.gutterExtra()
}

// effectiveWrapIndent returns the wrap-indent that is actually applied for the
// current pane width. mirrors the clamp in wrapWidth so the styledWrapMarker's
// indent padding stays in sync — when wrapWidth disables the indent due to a
// narrow pane, the marker likewise emits no indent padding.
func (m Model) effectiveWrapIndent() int {
	base := m.wrapBaseWidth()
	if base-m.cfg.wrapIndent < wrapMinContent {
		return 0
	}
	return m.cfg.wrapIndent
}

// diffContentWidth returns the available width for diff line content.
// accounts for borders, cursor bar, and 1 char right padding to prevent text from touching the pane border.
func (m Model) diffContentWidth() int {
	if m.treePaneHidden() {
		// tree hidden or single-file without TOC: diff pane borders (2) + cursor bar (1) + right padding (1)
		return max(10, m.layout.width-4)
	}
	// multi-file or single-file with TOC: diff pane width minus borders (4) minus tree width, minus bar (1), minus right padding (1)
	return max(10, m.layout.width-m.layout.treeWidth-4-2)
}

// annotLineKey identifies a line annotation for render-path lookups. Comparable on
// purpose: lineRenderFlags builds one per line on every render, including renders that
// are entirely cache hits, so the string form (annotationKey's Sprintf) allocated per
// line for any file carrying at least one annotation.
type annotLineKey struct {
	line       int
	changeType diff.ChangeType
}

// globalRenderKey is the comparable fingerprint of non-per-line render state.
// It is compared by value, so every field must stay comparable.
type globalRenderKey struct {
	// contentWidth is the resolved diffContentWidth(), not the raw layout.width and
	// treeWidth it is computed from. Every width consumer in the render path
	// (applyHorizontalScroll, plainHorizontalCut, extendLineBg, wrapWidth,
	// annotationVisualRows) goes through diffContentWidth, and that branches on
	// treePaneHidden() = treeHidden || (singleFile && mdTOC == nil). Keying the raw
	// inputs missed those three: a change to any of them that leaves width and treeWidth
	// untouched moves no key field yet changes the width every line is cut and padded
	// to. Keying the resolved value cannot drift from what is consumed,
	// and matches how annotCacheKey already keys on the resolved wrapW.
	contentWidth int
	scrollX      int
	// layout.focus is deliberately NOT here. Every focus read inside the cached loop is the
	// `focus == paneDiff` term of isCursorLine and of the annotCursor condition, both captured
	// per line by lineRenderFlags, and both can only differ on the cursor line — so a focus
	// change dirties one line, not the file. Having it here made Tab and every click into the
	// tree drop the whole cache and pay a cold rebuild. The one remaining read, in
	// renderFileAnnotationHeader, is outside the loop and never cached.
	// layout.viewport.Width is likewise absent: nothing in the render path reads it at all.
	wrap        bool
	lineNumbers bool
	showBlame   bool
	wordDiff    bool
	noColors    bool
	annotating  bool
	// searchTerm, not just the per-line match bool: highlightSearchMatches locates the
	// highlighted byte range from the term, so two different terms matching the same set
	// of lines still paint differently.
	searchTerm       string
	fileAnnotating   bool
	singleColLineNum bool
	lineNumWidth     int
	blameAuthorLen   int
	blameMinute      int64
	loadSeq          uint64
	tabSpaces        string
	annotPrefix      string
	annotFilePrefix  string
	fileName         string
}

// lineRenderFlags is the per-line state a cached block was rendered under.
// hasComment distinguishes "no annotation" from "annotation with an empty body",
// which render differently.
type lineRenderFlags struct {
	cursor      bool
	searchMatch bool
	annotCursor bool
	hasComment  bool
	liveInput   bool
	comment     string
}

// diffRenderCache memoizes each diff line's rendered block (the line plus any
// annotation rows below it). renderDiff has a value receiver, so the cache is
// held behind a pointer: every Model copy shares one instance, which is what
// lets a render populated by one copy serve the next.
//
// Sharing across copies is safe because entries are keyed by the state they were
// rendered under — identical inputs produce identical bytes, so a block written
// by a Model copy that was later discarded is still correct for any copy whose
// key matches.
type diffRenderCache struct {
	key     globalRenderKey
	blocks  []string
	flags   []lineRenderFlags
	filled  []bool
	lastLen int // byte length of the previous assembled render, used to pre-size the builder
}

// rebase drops everything when the global state or the line count changed, so a
// stale generation is never consulted.
func (c *diffRenderCache) rebase(key globalRenderKey, lines int) {
	if c.key == key && len(c.blocks) == lines {
		return
	}
	c.key = key
	c.blocks = make([]string, lines)
	c.flags = make([]lineRenderFlags, lines)
	c.filled = make([]bool, lines)
}

// get returns the cached block for a line when it was rendered under the same
// per-line state. The live annotation input row is never served from cache.
func (c *diffRenderCache) get(idx int, flags lineRenderFlags) (string, bool) {
	if flags.liveInput || idx < 0 || idx >= len(c.blocks) || !c.filled[idx] {
		return "", false
	}
	if c.flags[idx] != flags {
		return "", false
	}
	return c.blocks[idx], true
}

// put stores a rendered block. The live annotation input row is never stored.
func (c *diffRenderCache) put(idx int, flags lineRenderFlags, block string) {
	if flags.liveInput || idx < 0 || idx >= len(c.blocks) {
		return
	}
	c.blocks[idx] = block
	c.flags[idx] = flags
	c.filled[idx] = true
}

// invalidateRenderCaches clears both render memos: the annotation visual-row
// slices and the per-line diff render blocks. callers: handleFileLoaded (per-file
// annotation set changes), applyTheme (resolver colors change), cancelThemeSelect
// (preview theme rebuilt the resolver), and handleBlameLoaded (blame data feeds
// the gutter). Width and the other comparable render inputs self-invalidate via
// the respective cache keys, so no call is needed on resize.
//
// This is the invalidation chokepoint for anything the caches read that a key cannot
// capture. Five render inputs are not comparable and so cannot live in
// globalRenderKey: the style resolver, file.blameData, file.highlighted,
// file.intraRanges and file.fenced. A change to any of them is reflected only by
// calling this. The last three are also covered today by loadSeq/fileName and the
// wordDiff key field because of where they happen to be mutated, which is not
// something to rely on — any new path that rebuilds the resolver, loads blame,
// re-highlights, recomputes intra-line ranges or recomputes fence state MUST call this.
func (m *Model) invalidateRenderCaches() {
	clear(m.annot.rowCache)
	m.renderCache.clear()
}

// clear drops every cached block, keeping the allocated slices.
func (c *diffRenderCache) clear() {
	clear(c.blocks)
	clear(c.filled)
	clear(c.flags)
	// the estimate belongs to content that is now gone; keeping it would pre-size the
	// builder for a 50k-line diff while rendering the 20-line file that replaced it
	c.lastLen = 0
}
