package ui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/revdiff/app/annotation"
	"github.com/umputun/revdiff/app/diff"
	"github.com/umputun/revdiff/app/ui/mocks"
	"github.com/umputun/revdiff/app/ui/overlay"
	"github.com/umputun/revdiff/app/ui/style"
	"github.com/umputun/revdiff/app/ui/worddiff"
)

func TestModel_LineNumGutter(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 3

	tests := []struct {
		name string
		dl   diff.DiffLine
		want string // plain text content (ANSI stripped)
	}{
		{
			name: "context line",
			dl:   diff.DiffLine{OldNum: 25, NewNum: 32, ChangeType: diff.ChangeContext},
			want: "  25  32", // " " + " 25" + " " + " 32"
		},
		{
			name: "add line",
			dl:   diff.DiffLine{OldNum: 0, NewNum: 40, ChangeType: diff.ChangeAdd},
			want: "      40", // " " + "   " + " " + " 40"
		},
		{
			name: "remove line",
			dl:   diff.DiffLine{OldNum: 40, NewNum: 0, ChangeType: diff.ChangeRemove},
			want: "  40    ", // " " + " 40" + " " + "   "
		},
		{
			name: "divider",
			dl:   diff.DiffLine{ChangeType: diff.ChangeDivider},
			want: "        ", // " " + "   " + " " + "   "
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.lineNumGutter(tt.dl)
			stripped := ansi.Strip(got)
			assert.Equal(t, tt.want, stripped)
		})
	}
}

func TestModel_LineNumGutter_SingleColumn(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 3
	m.file.singleColLineNum = true

	tests := []struct {
		name string
		dl   diff.DiffLine
		want string // plain text content (ANSI stripped)
	}{
		{
			name: "context line",
			dl:   diff.DiffLine{OldNum: 25, NewNum: 32, ChangeType: diff.ChangeContext},
			want: "  32", // " " + " 32"
		},
		{
			name: "divider",
			dl:   diff.DiffLine{ChangeType: diff.ChangeDivider},
			want: "    ", // " " + "   "
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.lineNumGutter(tt.dl)
			stripped := ansi.Strip(got)
			assert.Equal(t, tt.want, stripped)
		})
	}
}

func TestModel_LineNumGutter_TwoColumnUnchanged(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 3
	m.file.singleColLineNum = false

	tests := []struct {
		name string
		dl   diff.DiffLine
		want string
	}{
		{
			name: "context line",
			dl:   diff.DiffLine{OldNum: 25, NewNum: 32, ChangeType: diff.ChangeContext},
			want: "  25  32",
		},
		{
			name: "add line",
			dl:   diff.DiffLine{OldNum: 0, NewNum: 40, ChangeType: diff.ChangeAdd},
			want: "      40",
		},
		{
			name: "remove line",
			dl:   diff.DiffLine{OldNum: 40, NewNum: 0, ChangeType: diff.ChangeRemove},
			want: "  40    ",
		},
		{
			name: "divider",
			dl:   diff.DiffLine{ChangeType: diff.ChangeDivider},
			want: "        ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.lineNumGutter(tt.dl)
			stripped := ansi.Strip(got)
			assert.Equal(t, tt.want, stripped)
		})
	}
}

func TestModel_LineNumGutter_WidthConsistency(t *testing.T) {
	// width-consistency: runewidth.StringWidth(stripped gutter) == lineNumGutterWidth()
	// for representative DiffLine values in both single-column and two-column modes
	tests := []struct {
		name      string
		singleCol bool
		dl        diff.DiffLine
	}{
		{"single-col context", true, diff.DiffLine{OldNum: 10, NewNum: 10, ChangeType: diff.ChangeContext}},
		{"single-col divider", true, diff.DiffLine{ChangeType: diff.ChangeDivider}},
		{"two-col context", false, diff.DiffLine{OldNum: 10, NewNum: 20, ChangeType: diff.ChangeContext}},
		{"two-col add", false, diff.DiffLine{OldNum: 0, NewNum: 5, ChangeType: diff.ChangeAdd}},
		{"two-col remove", false, diff.DiffLine{OldNum: 5, NewNum: 0, ChangeType: diff.ChangeRemove}},
		{"two-col divider", false, diff.DiffLine{ChangeType: diff.ChangeDivider}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testModel(nil, nil)
			m.file.lineNumWidth = 3
			m.file.singleColLineNum = tt.singleCol
			got := m.lineNumGutter(tt.dl)
			stripped := ansi.Strip(got)
			assert.Equal(t, m.lineNumGutterWidth(), runewidth.StringWidth(stripped),
				"gutter width mismatch: got %q (width %d), want %d",
				stripped, runewidth.StringWidth(stripped), m.lineNumGutterWidth())
		})
	}
}

func TestModel_RenderDiffLineWithLineNumbers(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 2
	m.layout.focus = paneDiff
	m.file.lines = []diff.DiffLine{
		{OldNum: 5, NewNum: 5, Content: "hello", ChangeType: diff.ChangeContext},
		{OldNum: 6, NewNum: 0, Content: "removed", ChangeType: diff.ChangeRemove},
		{OldNum: 0, NewNum: 6, Content: "added", ChangeType: diff.ChangeAdd},
	}
	m.file.highlighted = nil

	rendered := m.renderDiff()
	stripped := ansi.Strip(rendered)

	assert.Contains(t, stripped, " 5  5")
	assert.Contains(t, stripped, " 6    ")
	assert.Contains(t, stripped, "    6")
}

func TestModel_RenderDiffLineWithoutLineNumbers(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = false
	m.file.lines = []diff.DiffLine{
		{OldNum: 5, NewNum: 5, Content: "hello", ChangeType: diff.ChangeContext},
	}

	rendered := m.renderDiff()
	stripped := ansi.Strip(rendered)

	// should NOT contain number gutter, just the prefix
	assert.NotContains(t, stripped, " 5  5")
	assert.Contains(t, stripped, "hello")
}

func TestModel_RenderWrappedDiffLineWithLineNumbers(t *testing.T) {
	m := testModel(nil, nil)
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 2
	m.modes.wrap = true
	m.layout.focus = paneDiff
	m.layout.width = 50
	m.layout.treeWidth = 0
	m.file.singleFile = true
	m.file.lines = []diff.DiffLine{
		{OldNum: 5, NewNum: 5, Content: "short", ChangeType: diff.ChangeContext},
	}

	rendered := m.renderDiff()
	stripped := ansi.Strip(rendered)

	// first line should have numbers
	assert.Contains(t, stripped, " 5  5")
}

func TestModel_LineNumGutterWidth(t *testing.T) {
	m := testModel(nil, nil)
	m.file.lineNumWidth = 3
	// width = 1 (leading space) + 3 (old) + 1 (space) + 3 (new) = 8
	assert.Equal(t, 8, m.lineNumGutterWidth())

	m.file.lineNumWidth = 1
	// width = 1 + 1 + 1 + 1 = 4
	assert.Equal(t, 4, m.lineNumGutterWidth())
}

func TestModel_LineNumGutterWidth_SingleColumn(t *testing.T) {
	m := testModel(nil, nil)
	m.file.singleColLineNum = true

	m.file.lineNumWidth = 3
	// single-column: " " + num(3) = 4
	assert.Equal(t, 4, m.lineNumGutterWidth())

	m.file.lineNumWidth = 1
	// single-column: " " + num(1) = 2
	assert.Equal(t, 2, m.lineNumGutterWidth())
}

func TestModel_LineNumGutterWidth_TwoColumnWhenNotSingleCol(t *testing.T) {
	m := testModel(nil, nil)
	m.file.singleColLineNum = false

	m.file.lineNumWidth = 3
	// two-column: " " + old(3) + " " + new(3) = 8
	assert.Equal(t, 8, m.lineNumGutterWidth())

	m.file.lineNumWidth = 2
	// two-column: " " + old(2) + " " + new(2) = 6
	assert.Equal(t, 6, m.lineNumGutterWidth())
}

func TestModel_RenderDiffEmpty(t *testing.T) {
	m := testModel(nil, nil)
	m.file.lines = nil
	assert.Contains(t, m.renderDiff(), "no changes")
}

func TestModel_RenderDiffLines(t *testing.T) {
	m := testModel(nil, nil)
	m.file.lines = []diff.DiffLine{
		{NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{NewNum: 2, Content: "func foo() {}", ChangeType: diff.ChangeAdd},
		{OldNum: 3, Content: "func bar() {}", ChangeType: diff.ChangeRemove},
		{Content: "~~~", ChangeType: diff.ChangeDivider},
	}

	rendered := m.renderDiff()
	assert.Contains(t, rendered, "package main")
	assert.Contains(t, rendered, "func foo()")
	assert.Contains(t, rendered, "func bar()")
}

func TestModel_ExtendLineBg(t *testing.T) {
	bg := style.Color("\033[48;2;46;52;64m") // pre-resolved ANSI bg sequence

	t.Run("empty bgColor is no-op", func(t *testing.T) {
		m := testModel(nil, nil)
		m.layout.width = 80
		assert.Equal(t, "hello", m.extendLineBg("hello", ""))
	})

	t.Run("pads to content width", func(t *testing.T) {
		m := testModel(nil, nil)
		m.layout.width = 80
		result := m.extendLineBg("hi", bg)
		assert.Contains(t, result, "\033[48;2;46;52;64m")
		assert.Contains(t, result, "\033[49m")
		w := lipgloss.Width(result)
		assert.Greater(t, w, 2, "should be wider than input")
	})

	t.Run("with line numbers subtracts gutter", func(t *testing.T) {
		m := testModel(nil, nil)
		m.layout.width = 80
		m.modes.lineNumbers = true
		m.file.lineNumWidth = 3
		resultWithNums := m.extendLineBg("hi", bg)
		m.modes.lineNumbers = false
		resultWithout := m.extendLineBg("hi", bg)
		assert.Less(t, lipgloss.Width(resultWithNums), lipgloss.Width(resultWithout), "line numbers should reduce target width")
	})
}

func TestModel_RenderDiffLineHighlighted(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{NewNum: 2, Content: "func foo() {}", ChangeType: diff.ChangeAdd},
		{OldNum: 2, Content: "func bar() {}", ChangeType: diff.ChangeRemove},
	}
	m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
	result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
	m = result.(Model)
	m.file.highlighted = []string{"hl-context", "hl-add", "hl-remove"}
	// the load above already rendered and cached with no highlighting; file.highlighted is one
	// of the render inputs that cannot live in globalRenderKey, so assigning it owes an
	// invalidation exactly as handleFileLoaded and refreshDiff do
	m.invalidateRenderCaches()
	m.layout.focus = paneDiff
	output := m.renderDiff()

	assert.Contains(t, output, "hl-context", "highlighted context line should appear")
	assert.Contains(t, output, "hl-add", "highlighted add line should appear")
	assert.Contains(t, output, "hl-remove", "highlighted remove line should appear")
}

func TestModel_RenderDiffLineCursorHighlight(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "line one", ChangeType: diff.ChangeContext},
		{OldNum: 2, NewNum: 2, Content: "line two", ChangeType: diff.ChangeContext},
	}
	m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
	result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
	m = result.(Model)
	m.layout.focus = paneDiff
	m.nav.diffCursor = 0
	output := m.renderDiff()
	assert.Contains(t, output, "▶", "cursor indicator should appear on active line")
	assert.Contains(t, output, "line one", "cursor line content should appear")
}

func TestModel_RenderDiffLineTabReplacement(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "\tfoo", ChangeType: diff.ChangeContext},
	}
	m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
	result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
	m = result.(Model)
	m.cfg.tabSpaces = "    " // 4 spaces
	output := m.renderDiff()
	assert.Contains(t, output, "    foo", "tabs should be replaced with spaces")
	assert.NotContains(t, output, "\t", "no raw tabs should remain")
}

func TestModel_ApplyHorizontalScrollTruncatesLongLines(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0

	// content wider than diffContentWidth should be truncated
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, "")
	// when right overflow is present, output extends 1 col beyond cutWidth into the pane's right
	// padding column so the indicator sits flush against the border
	maxWidth := m.diffContentWidth() - m.gutterExtra() + 1
	resultWidth := lipgloss.Width(result)
	assert.LessOrEqual(t, resultWidth, maxWidth, "long line should be truncated to content width (+1 for flush indicator)")
}

func TestModel_ExtendLineBgAfterScrollFillsWidth(t *testing.T) {
	bg := style.Color("\033[48;2;46;52;64m")
	res := style.PlainResolver()
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 10
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}

	// simulate a styled add line longer than content width
	longContent := strings.Repeat("x", 200)
	scrolled := m.applyHorizontalScroll(longContent, bg)
	extended := m.extendLineBg(scrolled, bg)

	// scrollX > 0 and overflow on both sides: right indicator extends by 1 col into pane padding
	expectedWidth := m.diffContentWidth() - m.gutterExtra() + 1
	resultWidth := lipgloss.Width(extended)
	assert.Equal(t, expectedWidth, resultWidth, "scroll output should fill content width plus the flush right indicator col")
}

func TestModel_ExtendLineBgWithoutOverflowFillsWidth(t *testing.T) {
	bg := style.Color("\033[48;2;46;52;64m")
	res := style.PlainResolver()
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}

	// short content with no overflow gets padded by extendLineBg to full cut width (no indicator extension)
	shortContent := "hello"
	scrolled := m.applyHorizontalScroll(shortContent, bg)
	extended := m.extendLineBg(scrolled, bg)

	expectedWidth := m.diffContentWidth() - m.gutterExtra()
	resultWidth := lipgloss.Width(extended)
	assert.Equal(t, expectedWidth, resultWidth, "without overflow, bg should fill exactly to cut width")
}

func TestModel_ApplyHorizontalScrollShowsRightIndicator(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0

	// content wider than viewport should get a right-pointing indicator with a leading space
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.Contains(t, plain, "»", "right indicator should appear when content overflows right")
	assert.NotContains(t, plain, "«", "left indicator should not appear when scrollX is 0")
	assert.True(t, strings.HasSuffix(plain, " »"), "right indicator should have a leading space separator from content")

	// result extends exactly 1 col beyond cut width to place the arrow flush against the right border
	expectedWidth := m.diffContentWidth() - m.gutterExtra() + 1
	resultWidth := lipgloss.Width(result)
	assert.Equal(t, expectedWidth, resultWidth, "result width should equal cutWidth+1 when right overflow is present")
}

func TestModel_ApplyHorizontalScrollShowsBothIndicators(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 50

	// scrolling right with content longer than scrollX+cutWidth triggers both overflows
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.Contains(t, plain, "«", "left indicator should appear when scrolled right with hidden content on the left")
	assert.Contains(t, plain, "»", "right indicator should still appear when content also overflows right")
}

func TestModel_ApplyHorizontalScrollLeftOnlyOverflow(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 50

	// content of exactly scrollX+cutWidth (126 chars) at scrollX=50: end=126, origWidth=126
	// hasLeftOverflow: 126 > 50 = true; hasRightOverflow: 126 > 126 = false
	// left-only path: total visible width should equal cutWidth (no +1 extension)
	cutWidth := m.diffContentWidth() - m.gutterExtra()
	content := strings.Repeat("x", m.layout.scrollX+cutWidth)
	result := m.applyHorizontalScroll(content, style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.Contains(t, plain, "«", "left indicator should appear when scrolled past hidden content on the left")
	assert.NotContains(t, plain, "»", "right indicator should not appear when content fits within viewport end")
	assert.True(t, strings.HasPrefix(plain, "«"), "left indicator should be the first visible char")

	// total width should equal cutWidth exactly (no +1 extension since no right overflow)
	assert.Equal(t, cutWidth, lipgloss.Width(result), "left-only overflow should not trigger the +1 right padding extension")
}

func TestModel_ApplyHorizontalScrollWithLineNumberGutter(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 3 // gutter width = 2*3 + 2 = 8

	// with gutters enabled, cutWidth = diffContentWidth - gutterExtra = 76 - 8 = 68
	// right-overflow extends by 1 col into pane padding: total = cutWidth + 1 = 69
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.Contains(t, plain, "»", "right indicator should appear with gutters enabled")

	expectedWidth := m.diffContentWidth() - m.gutterExtra() + 1
	assert.Equal(t, expectedWidth, lipgloss.Width(result), "gutter-adjusted cut width + 1 for flush right indicator")
	assert.Equal(t, 8, m.gutterExtra(), "sanity check: gutterExtra computed from lineNumWidth")
}

func TestModel_ApplyHorizontalScrollNarrowViewportFallback(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 14
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 10
	m.modes.lineNumbers = true
	m.file.lineNumWidth = 3 // gutter width = 8, cutWidth = max(10, 14-4) - 8 = 2

	// cutWidth=2 with both overflows: innerStart = start+1 = 11, innerEnd = end-1 = 11
	// innerEnd <= innerStart -> fallback to plain cut (no indicators)
	require.Equal(t, 2, m.diffContentWidth()-m.gutterExtra(), "test precondition: cutWidth=2")
	longContent := strings.Repeat("x", 200)
	assert.NotPanics(t, func() {
		result := m.applyHorizontalScroll(longContent, style.Color("\033[48;2;46;52;64m"))
		plain := ansi.Strip(result)
		// fallback path returns plain cut; no indicators present
		assert.NotContains(t, plain, "«", "narrow viewport fallback should drop indicators")
		assert.NotContains(t, plain, "»", "narrow viewport fallback should drop indicators")
	})
}

func TestModel_ApplyHorizontalScrollNoIndicatorForShortLines(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0

	// short content that fits entirely within the viewport should have no indicators
	result := m.applyHorizontalScroll("short", style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.NotContains(t, plain, "»", "no right indicator for short lines")
	assert.NotContains(t, plain, "«", "no left indicator for short lines")
}

func TestModel_ApplyHorizontalScrollNoLeftIndicatorWhenScrolledPastContent(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 100

	// content shorter than scrollX should not show a left indicator (nothing to the left is visible)
	result := m.applyHorizontalScroll("short", style.Color("\033[48;2;46;52;64m"))
	plain := ansi.Strip(result)
	assert.NotContains(t, plain, "«", "left indicator should not appear when content ends before viewport start")
	assert.NotContains(t, plain, "»", "right indicator should not appear when content ends before viewport")
}

func TestModel_ApplyHorizontalScrollRightGlyphAlwaysOnDiffBg(t *testing.T) {
	colors := style.Colors{DiffBg: "#112233", Muted: "#999999"}
	res := style.NewResolver(colors)
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}

	// right indicator: leading space carries the line bg so the colored content area extends
	// naturally, but the » glyph itself is always drawn on DiffBg so it reads as pane chrome.
	// passing a non-empty line bg should produce both the line bg (for the separator space) and
	// a DiffBg ANSI sequence (for the glyph) in the output, and these must differ.
	lineBg := style.Color("\033[48;2;170;187;204m") // pre-resolved ANSI for #aabbcc
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, lineBg)
	assert.Contains(t, ansi.Strip(result), "»", "right indicator glyph should be present")
	assert.Contains(t, result, string(lineBg), "leading space should carry the passed line bg")
	assert.Contains(t, result, "\033[48;2;17;34;51m", "right glyph should be drawn on DiffBg regardless of line bg")

	// exactly two \033[49m bg resets: one after the space, one after the glyph
	assert.Equal(t, 2, strings.Count(result, "\033[49m"), "one bg reset after the space and one after the glyph")
}

func TestModel_ApplyHorizontalScrollEmptyLineBgSkipsSpaceBg(t *testing.T) {
	colors := style.Colors{DiffBg: "#112233", Muted: "#999999"}
	res := style.NewResolver(colors)
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}

	// empty line bg (defensive test; production callers never pass ""): the leading space must
	// not emit a bg setter so the caller's inherited bg is preserved for that cell. the glyph
	// itself still uses DiffBg, so exactly one bg reset is expected (after the glyph only).
	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, "")
	assert.Contains(t, ansi.Strip(result), "»", "indicator glyph should still render with empty line bg")
	assert.Contains(t, result, "\033[48;2;17;34;51m", "glyph should still be drawn on DiffBg")
	assert.Equal(t, 1, strings.Count(result, "\033[49m"), "empty line bg should skip the space-bg reset but keep the glyph-bg reset")
}

func TestModel_ApplyHorizontalScrollIndicatorInNoColorsMode(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 80
	m.file.singleFile = true
	m.layout.treeWidth = 0
	m.layout.scrollX = 0
	m.cfg.noColors = true

	longContent := strings.Repeat("x", 200)
	result := m.applyHorizontalScroll(longContent, style.Color("\033[48;2;46;52;64m"))
	assert.Contains(t, result, "\033[7m", "no-colors mode should use reverse video for indicator")
	assert.Contains(t, ansi.Strip(result), "»", "indicator glyph should still be visible in no-colors mode")
}

func TestModel_StyledWrapMarker(t *testing.T) {
	colors := style.Colors{DiffBg: "#112233", AddBg: "#1a3320", RemoveBg: "#331a1a", Muted: "#999999"}
	res := style.NewResolver(colors)
	m := testModel(nil, nil)
	m.resolver = res

	mutedFg := "\033[38;2;153;153;153m" // #999999
	diffBg := "\033[48;2;17;34;51m"     // #112233
	addBg := "\033[48;2;26;51;32m"      // #1a3320
	removeBg := "\033[48;2;51;26;26m"   // #331a1a

	tests := []struct {
		name    string
		bg      style.Color
		wantBg  string
		wantStr string // visible glyph
	}{
		{name: "context (empty bg falls back to diff bg)", bg: "", wantBg: diffBg, wantStr: " ↪ "},
		{name: "add line bg", bg: style.Color(addBg), wantBg: addBg, wantStr: " ↪ "},
		{name: "remove line bg", bg: style.Color(removeBg), wantBg: removeBg, wantStr: " ↪ "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.styledWrapMarker(tt.bg, false, "")
			assert.Equal(t, tt.wantStr, ansi.Strip(got), "visible content must be exactly ' ↪ '")
			assert.Contains(t, got, mutedFg, "marker must use muted fg, matching « » indicators")
			assert.Contains(t, got, tt.wantBg, "marker must carry the resolved line bg")
			assert.Contains(t, got, "\033[39m", "marker must reset fg so following content keeps its own color")
			assert.Contains(t, got, "\033[49m", "marker must reset bg so following content keeps its own bg")
		})
	}

	t.Run("no-colors mode degrades to plain marker", func(t *testing.T) {
		plain := testModel(nil, nil)
		plain.resolver = style.PlainResolver()
		plain.cfg.noColors = true
		got := plain.styledWrapMarker("", false, "")
		assert.Equal(t, " ↪ ", got, "without colors the marker should carry no ANSI sequences")
	})

	t.Run("no-colors search-match emits reverse video", func(t *testing.T) {
		plain := testModel(nil, nil)
		plain.resolver = style.PlainResolver()
		plain.cfg.noColors = true
		got := plain.styledWrapMarker("", true, "")
		assert.Contains(t, got, "\033[7m", "search-matched marker must wrap in reverse video so it matches the SearchMatch lipgloss style in plain mode")
		assert.Contains(t, got, "\033[27m", "search-matched marker must close the reverse video")
		assert.Equal(t, " ↪ ", ansi.Strip(got), "visible glyph stays the same")
	})

	t.Run("colored search-match path is identical to non-search (caller already flipped bg)", func(t *testing.T) {
		mc := testModel(nil, nil)
		mc.resolver = res
		searchBg := style.Color("\033[48;2;102;85;34m")
		gotSearch := mc.styledWrapMarker(searchBg, true, "")
		gotNoSearch := mc.styledWrapMarker(searchBg, false, "")
		assert.Equal(t, gotNoSearch, gotSearch, "colored path must not branch on searchMatch — caller controls bg")
	})

	t.Run("wrap indent appends bg-padded spaces", func(t *testing.T) {
		indent := testModel(nil, nil)
		indent.resolver = res
		indent.cfg.wrapIndent = 4
		got := indent.styledWrapMarker(style.Color(addBg), false, "")
		assert.Equal(t, " ↪     ", ansi.Strip(got), "marker plus 4 indent spaces visible")
		assert.Contains(t, got, addBg, "indent padding stays on line bg")
		assert.Equal(t, 1, strings.Count(got, "\033[49m"), "single bg reset at end of marker+indent")
	})

	t.Run("no-colors search-match honors wrap indent", func(t *testing.T) {
		plain := testModel(nil, nil)
		plain.resolver = style.PlainResolver()
		plain.cfg.noColors = true
		plain.cfg.wrapIndent = 3
		got := plain.styledWrapMarker("", true, "")
		assert.Equal(t, " ↪    ", ansi.Strip(got), "reverse-video marker must include the configured indent")
	})

	t.Run("oversized indent on narrow pane clamps to zero", func(t *testing.T) {
		narrow := testModel(nil, nil)
		narrow.resolver = res
		narrow.layout.width = 30
		narrow.layout.treeWidth = 0
		narrow.file.singleFile = true
		narrow.cfg.wrapIndent = 200 // far larger than the available content width
		got := narrow.styledWrapMarker(style.Color(addBg), false, "")
		assert.Equal(t, " ↪ ", ansi.Strip(got), "clamp must drop the indent padding when pane is too narrow")
		assert.Equal(t, 0, narrow.effectiveWrapIndent(), "effectiveWrapIndent should report 0 when clamped")
	})
}

func TestModel_WrapWidthClampsLargeIndent(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 120
	m.layout.treeWidth = 0
	m.file.singleFile = true

	base := m.diffContentWidth() - wrapGutterWidth - m.gutterExtra()

	tests := []struct {
		name      string
		indent    int
		wantWidth int
		wantEff   int
	}{
		{name: "indent 0 returns full base", indent: 0, wantWidth: base, wantEff: 0},
		{name: "indent 4 reserves room", indent: 4, wantWidth: base - 4, wantEff: 4},
		{name: "indent at boundary keeps wrapMinContent", indent: base - wrapMinContent, wantWidth: wrapMinContent, wantEff: base - wrapMinContent},
		{name: "indent past boundary clamps to base", indent: base - wrapMinContent + 1, wantWidth: base, wantEff: 0},
		{name: "indent equal to base clamps to base", indent: base, wantWidth: base, wantEff: 0},
		{name: "indent way past base clamps to base", indent: base * 10, wantWidth: base, wantEff: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.cfg.wrapIndent = tt.indent
			assert.Equal(t, tt.wantWidth, m.wrapWidth(), "wrapWidth must guard against narrow panes")
			assert.Equal(t, tt.wantEff, m.effectiveWrapIndent(), "effectiveWrapIndent stays in sync with wrapWidth's clamp")
		})
	}
}

func TestModel_NewModelClampsNegativeWrapIndent(t *testing.T) {
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) { return nil, nil },
		FileDiffFunc:     func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return nil, nil },
	}
	m := testNewModel(t, renderer, annotation.NewStore(), noopHighlighter(), ModelConfig{WrapIndent: -7})
	assert.Equal(t, 0, m.cfg.wrapIndent, "negative WrapIndent must clamp to 0 at construction")
}

func TestModel_WrappedLineCountReactsToIndent(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 60
	m.layout.treeWidth = 0
	m.file.singleFile = true
	m.modes.wrap = true

	// content sized so it fits in one row at indent=0 but spills to a second row at indent>=8
	contentLen := m.diffContentWidth() - wrapGutterWidth - 1
	textContent := strings.Repeat("x", contentLen)
	m.file.lines = []diff.DiffLine{{ChangeType: diff.ChangeContext, Content: textContent}}
	m.file.highlighted = []string{textContent}
	m.file.intraRanges = make([][]worddiff.Range, 1)

	m.cfg.wrapIndent = 0
	noIndentRows := m.wrappedLineCount(0)

	m.cfg.wrapIndent = 8
	withIndentRows := m.wrappedLineCount(0)

	assert.Greater(t, withIndentRows, noIndentRows, "non-zero wrapIndent must produce more visual rows when content crosses the new wrap boundary")
}

func TestModel_PlainStyles(t *testing.T) {
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) { return []diff.FileEntry{{Path: "a.go"}}, nil },
		FileDiffFunc:     func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return nil, nil },
	}
	m := testNewModel(t, renderer, annotation.NewStore(), noopHighlighter(), ModelConfig{NoColors: true, TreeWidthRatio: 3})
	m.layout.width = 120
	m.layout.height = 40
	m.layout.treeWidth = 36
	m.ready = true
	m.filesLoaded = true
	// plain styles should not panic and should render
	output := m.View()
	assert.NotEmpty(t, output)
}

func TestModel_TabWidthDefault(t *testing.T) {
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) { return nil, nil },
		FileDiffFunc:     func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return nil, nil },
	}
	m := testNewModel(t, renderer, annotation.NewStore(), noopHighlighter(), ModelConfig{TabWidth: 0})
	assert.Equal(t, "    ", m.cfg.tabSpaces, "tab width 0 should default to 4 spaces")

	m2 := testNewModel(t, renderer, annotation.NewStore(), noopHighlighter(), ModelConfig{TabWidth: 2})
	assert.Equal(t, "  ", m2.cfg.tabSpaces, "tab width 2 should produce 2 spaces")
}

func TestModel_StyleDiffContent(t *testing.T) {
	res := style.PlainResolver()
	m := testModel(nil, nil)
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}

	t.Run("add line", func(t *testing.T) {
		result := m.styleDiffContent(diff.ChangeAdd, " + ", "content", false, false)
		assert.Contains(t, result, " + content")
	})

	t.Run("remove line", func(t *testing.T) {
		result := m.styleDiffContent(diff.ChangeRemove, " - ", "content", false, false)
		assert.Contains(t, result, " - content")
	})

	t.Run("context line", func(t *testing.T) {
		result := m.styleDiffContent(diff.ChangeContext, "   ", "content", false, false)
		assert.Contains(t, result, "   content")
	})

	t.Run("highlighted add", func(t *testing.T) {
		result := m.styleDiffContent(diff.ChangeAdd, " + ", "\033[32mgreen\033[0m", true, false)
		assert.Contains(t, result, " + ")
		assert.Contains(t, result, "\033[32m")
	})
}

func TestModel_WrapContent_ANSIStatePreservation(t *testing.T) {
	m := testModel(nil, nil)

	t.Run("fg color carries across wrap boundary", func(t *testing.T) {
		// simulate chroma-highlighted long token: fg set, long text, fg reset
		content := "\033[38;2;100;200;50mthis is a very long green token that must wrap\033[39m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1, "should wrap into multiple lines")
		// continuation lines must start with the active fg sequence
		for i := 1; i < len(lines); i++ {
			assert.Contains(t, lines[i], "\033[38;2;100;200;50m",
				"continuation line %d should have fg color re-emitted", i)
		}
	})

	t.Run("bold carries across wrap boundary", func(t *testing.T) {
		content := "\033[1mthis is a bold token that should wrap at boundary\033[22m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		for i := 1; i < len(lines); i++ {
			assert.Contains(t, lines[i], "\033[1m", "continuation line %d should have bold re-emitted", i)
		}
	})

	t.Run("italic carries across wrap boundary", func(t *testing.T) {
		content := "\033[3mthis is italic text that should wrap properly\033[23m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		for i := 1; i < len(lines); i++ {
			assert.Contains(t, lines[i], "\033[3m", "continuation line %d should have italic re-emitted", i)
		}
	})

	t.Run("fg reset before wrap means no carry", func(t *testing.T) {
		// fg is set and reset on the first segment, second segment should have no fg
		content := "\033[32mshort\033[39m and then some more plain text that wraps here"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		// first line has the color, continuation should NOT re-emit it (already reset)
		assert.NotContains(t, lines[len(lines)-1], "\033[32m", "reset fg should not carry")
	})

	t.Run("multiple fg changes across wrap", func(t *testing.T) {
		// first token green, then red token that wraps
		content := "\033[32mhi\033[39m \033[31mthis red token is long enough to wrap over\033[39m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		// the last line should carry the red fg, not green
		assert.Contains(t, lines[len(lines)-1], "\033[31m", "should carry the last active fg color")
		assert.NotContains(t, lines[len(lines)-1], "\033[32m", "should not carry the first fg color")
	})

	t.Run("full reset clears all state before wrap", func(t *testing.T) {
		content := "\033[38;2;100;200;50m\033[1m\033[3mstyled text\033[0m and then plain text long enough to wrap here"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		// after \033[0m, no state should carry to continuation lines
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[38;2;100;200;50m", "fg should not carry after full reset")
		assert.NotContains(t, last, "\033[1m", "bold should not carry after full reset")
		assert.NotContains(t, last, "\033[3m", "italic should not carry after full reset")
	})

	t.Run("bare reset ESC[m clears all state", func(t *testing.T) {
		content := "\033[38;2;100;200;50m\033[1mstyled text\033[m and then plain wrapping text here"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[38;2;100;200;50m", "fg should not carry after bare reset")
		assert.NotContains(t, last, "\033[1m", "bold should not carry after bare reset")
	})

	t.Run("no ANSI content unchanged", func(t *testing.T) {
		content := "plain text that is long enough to wrap at the boundary"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		// no ANSI codes should appear
		for _, line := range lines {
			assert.NotContains(t, line, "\033[", "plain text should have no ANSI injected")
		}
	})

	t.Run("bg color carries across wrap boundary", func(t *testing.T) {
		content := "\033[48;2;80;40;40mthis is text with a background color that must wrap\033[49m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1, "should wrap into multiple lines")
		for i := 1; i < len(lines); i++ {
			assert.Contains(t, lines[i], "\033[48;2;80;40;40m",
				"continuation line %d should have bg color re-emitted", i)
		}
	})

	t.Run("bg reset clears bg state before wrap", func(t *testing.T) {
		content := "\033[48;2;80;40;40mhighlighted\033[49m and then plain text that is long enough to wrap"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[48;2;80;40;40m", "bg should not carry after bg reset")
	})

	t.Run("full reset clears bg state", func(t *testing.T) {
		content := "\033[48;2;80;40;40m\033[38;2;100;200;50mstyled\033[0m plain text long enough to wrap here"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[48;2;80;40;40m", "bg should not carry after full reset")
		assert.NotContains(t, last, "\033[38;2;100;200;50m", "fg should not carry after full reset")
	})

	t.Run("reverse video carries across wrap boundary", func(t *testing.T) {
		content := "\033[7mthis is reverse video text that should wrap at boundary\033[27m"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		for i := 1; i < len(lines); i++ {
			assert.Contains(t, lines[i], "\033[7m", "continuation line %d should have reverse video re-emitted", i)
		}
	})

	t.Run("reverse video off clears state before wrap", func(t *testing.T) {
		content := "\033[7mhighlighted\033[27m and then plain text that is long enough to wrap"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[7m", "reverse video should not carry after reset")
	})

	t.Run("full reset clears reverse video", func(t *testing.T) {
		content := "\033[7m\033[1mreverse bold\033[0m plain text that is long enough to wrap here"
		lines := m.wrapContent(content, 20)
		require.Greater(t, len(lines), 1)
		last := lines[len(lines)-1]
		assert.NotContains(t, last, "\033[7m", "reverse should not carry after full reset")
		assert.NotContains(t, last, "\033[1m", "bold should not carry after full reset")
	})
}

func TestModel_ApplyIntraLineHighlight(t *testing.T) {
	t.Run("paired add/remove lines get bg markers", func(t *testing.T) {
		res := style.NewResolver(style.Colors{AddBg: "#1a3320", RemoveBg: "#331a1a", WordAddBg: "#2d5a3a", WordRemoveBg: "#5a2d2d"})
		m := testModel(nil, nil)
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.modes.wordDiff = true
		m.file.lines = []diff.DiffLine{
			{OldNum: 1, Content: "hello world", ChangeType: diff.ChangeRemove},
			{NewNum: 1, Content: "hello earth", ChangeType: diff.ChangeAdd},
		}
		m.cfg.tabSpaces = "    "
		m.recomputeIntraRanges()

		// remove line should have word-diff ranges for "world"
		require.NotNil(t, m.file.intraRanges[0], "remove line should have intra-line ranges")
		result := m.applyIntraLineHighlight(0, diff.ChangeRemove, "hello world")
		assert.Contains(t, result, "\033[48;2;", "should contain bg ANSI sequence")

		// add line should have word-diff ranges for "earth"
		require.NotNil(t, m.file.intraRanges[1], "add line should have intra-line ranges")
		result = m.applyIntraLineHighlight(1, diff.ChangeAdd, "hello earth")
		assert.Contains(t, result, "\033[48;2;", "should contain bg ANSI sequence")
	})

	t.Run("pure add block produces no markers", func(t *testing.T) {
		res := style.NewResolver(style.Colors{AddBg: "#1a3320", WordAddBg: "#2d5a3a"})
		m := testModel(nil, nil)
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.modes.wordDiff = true
		m.file.lines = []diff.DiffLine{
			{NewNum: 1, Content: "new line one", ChangeType: diff.ChangeAdd},
			{NewNum: 2, Content: "new line two", ChangeType: diff.ChangeAdd},
		}
		m.cfg.tabSpaces = "    "
		m.recomputeIntraRanges()

		assert.Nil(t, m.file.intraRanges[0], "pure add should have no intra-line ranges")
		assert.Nil(t, m.file.intraRanges[1], "pure add should have no intra-line ranges")

		result := m.applyIntraLineHighlight(0, diff.ChangeAdd, "new line one")
		assert.Equal(t, "new line one", result, "should return unchanged content")
	})

	t.Run("no-color mode uses reverse-video", func(t *testing.T) {
		res := style.PlainResolver()
		m := testModel(nil, nil)
		m.cfg.noColors = true
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.modes.wordDiff = true
		m.file.lines = []diff.DiffLine{
			{OldNum: 1, Content: "hello world", ChangeType: diff.ChangeRemove},
			{NewNum: 1, Content: "hello earth", ChangeType: diff.ChangeAdd},
		}
		m.cfg.tabSpaces = "    "
		m.recomputeIntraRanges()

		require.NotNil(t, m.file.intraRanges[0])
		result := m.applyIntraLineHighlight(0, diff.ChangeRemove, "hello world")
		assert.Contains(t, result, "\033[7m", "no-color should use reverse video on")
		assert.Contains(t, result, "\033[27m", "no-color should use reverse video off")
	})

	t.Run("context lines are not highlighted", func(t *testing.T) {
		m := testModel(nil, nil)
		m.file.lines = []diff.DiffLine{
			{OldNum: 1, NewNum: 1, Content: "context", ChangeType: diff.ChangeContext},
		}
		m.file.intraRanges = [][]worddiff.Range{{worddiff.Range{Start: 0, End: 3}}} // fake ranges

		result := m.applyIntraLineHighlight(0, diff.ChangeContext, "context")
		assert.Equal(t, "context", result, "context lines should not get intra-line markers")
	})

	t.Run("out of range idx returns unchanged", func(t *testing.T) {
		m := testModel(nil, nil)
		m.file.intraRanges = nil
		result := m.applyIntraLineHighlight(5, diff.ChangeAdd, "text")
		assert.Equal(t, "text", result)
	})
}

func TestModel_RenderDiffWithIntraLine(t *testing.T) {
	t.Run("render hunk with paired lines includes bg markers", func(t *testing.T) {
		lines := []diff.DiffLine{
			{OldNum: 1, NewNum: 1, Content: "context line", ChangeType: diff.ChangeContext},
			{OldNum: 2, Content: "old value", ChangeType: diff.ChangeRemove},
			{NewNum: 2, Content: "new value", ChangeType: diff.ChangeAdd},
		}
		res := style.NewResolver(style.Colors{
			AddBg: "#1a3320", RemoveBg: "#331a1a",
			WordAddBg: "#2d5a3a", WordRemoveBg: "#5a2d2d",
			DiffBg: "#1e1e1e",
		})
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.modes.wordDiff = true
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)

		// intraRanges should be computed by handleFileLoaded
		require.NotNil(t, m.file.intraRanges, "intra-line ranges should be computed")

		output := m.renderDiff()
		// "old" vs "new" are the changed words — the bg markers should appear
		assert.Contains(t, output, "\033[48;2;", "rendered output should contain bg color sequences")
	})

	t.Run("tab-containing lines have correct highlights", func(t *testing.T) {
		lines := []diff.DiffLine{
			{OldNum: 1, Content: "\treturn old", ChangeType: diff.ChangeRemove},
			{NewNum: 1, Content: "\treturn new", ChangeType: diff.ChangeAdd},
		}
		res := style.NewResolver(style.Colors{
			AddBg: "#1a3320", RemoveBg: "#331a1a",
			WordAddBg: "#2d5a3a", WordRemoveBg: "#5a2d2d",
		})
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.cfg.tabSpaces = "    "
		m.modes.wordDiff = true
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)

		require.NotNil(t, m.file.intraRanges)
		output := m.renderDiff()
		stripped := ansi.Strip(output)
		// tab should be replaced, and content should be present
		assert.Contains(t, stripped, "    return", "tabs should be replaced with spaces")
		// the word "old"/"new" should be highlighted differently
		assert.Contains(t, output, "\033[48;2;", "tab lines should have word-diff bg markers")
	})
}

func TestModel_WrapModeWithIntraLine(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, Content: "this is a long line with old word in it that needs to wrap because it is very long", ChangeType: diff.ChangeRemove},
		{NewNum: 1, Content: "this is a long line with new word in it that needs to wrap because it is very long", ChangeType: diff.ChangeAdd},
	}
	res := style.NewResolver(style.Colors{
		AddBg: "#1a3320", RemoveBg: "#331a1a",
		WordAddBg: "#2d5a3a", WordRemoveBg: "#5a2d2d",
	})
	m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
	m.resolver = res
	m.renderer = style.NewRenderer(res)
	m.sgr = style.SGR{}
	m.modes.wrap = true
	m.layout.width = 50
	m.layout.treeWidth = 0
	m.file.singleFile = true
	m.modes.wordDiff = true

	result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
	m = result.(Model)

	require.NotNil(t, m.file.intraRanges)
	output := m.renderDiff()
	// verify word-diff markers are present in wrapped output
	assert.Contains(t, output, "\033[48;2;", "wrapped output should contain word-diff bg markers")
}

func TestModel_WordDiffOptIn(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, Content: "old value here", ChangeType: diff.ChangeRemove},
		{NewNum: 1, Content: "new value here", ChangeType: diff.ChangeAdd},
	}
	sc := style.Colors{AddBg: "#1a3320", RemoveBg: "#331a1a", WordAddBg: "#2d5a3a", WordRemoveBg: "#5a2d2d"}

	t.Run("default off: no ranges computed", func(t *testing.T) {
		res := style.NewResolver(sc)
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)

		assert.False(t, m.modes.wordDiff, "wordDiff should default to false")
		assert.Nil(t, m.file.intraRanges, "intraRanges should be nil when wordDiff is off")
	})

	t.Run("enabled: ranges computed on file load and bg markers in render", func(t *testing.T) {
		res := style.NewResolver(sc)
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.modes.wordDiff = true
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)

		require.NotNil(t, m.file.intraRanges, "intraRanges should be computed when wordDiff is on")
		assert.Contains(t, m.renderDiff(), "\033[48;2;", "rendered output should contain word-diff bg markers")
	})

	t.Run("toggleWordDiff flips state and recomputes", func(t *testing.T) {
		res := style.NewResolver(sc)
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.ready = true
		m.layout.width = 200
		m.layout.height = 30
		m.layout.viewport.Width = 196
		m.layout.viewport.Height = 28
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)
		m.layout.focus = paneDiff

		assert.Nil(t, m.file.intraRanges, "initial state: no ranges")

		m.toggleWordDiff()
		assert.True(t, m.modes.wordDiff, "should be enabled after toggle")
		assert.NotNil(t, m.file.intraRanges, "ranges computed after enabling")

		m.toggleWordDiff()
		assert.False(t, m.modes.wordDiff, "should be disabled after second toggle")
		assert.Nil(t, m.file.intraRanges, "ranges cleared after disabling")
	})

	t.Run("toggleWordDiff is no-op when no file loaded", func(t *testing.T) {
		m := testModel(nil, nil)
		m.layout.focus = paneDiff
		m.toggleWordDiff()
		assert.False(t, m.modes.wordDiff, "should stay off with no file")
	})

	t.Run("W key flips wordDiff through Update dispatch", func(t *testing.T) {
		res := style.NewResolver(sc)
		m := testModel([]string{"a.go"}, map[string][]diff.DiffLine{"a.go": lines})
		m.resolver = res
		m.renderer = style.NewRenderer(res)
		m.sgr = style.SGR{}
		m.ready = true
		m.layout.width = 200
		m.layout.height = 30
		m.layout.viewport.Width = 196
		m.layout.viewport.Height = 28
		result, _ := m.Update(fileLoadedMsg{file: "a.go", lines: lines})
		m = result.(Model)
		m.layout.focus = paneDiff

		require.False(t, m.modes.wordDiff, "initial state: off")
		require.Nil(t, m.file.intraRanges, "initial state: no ranges")

		result, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
		m = result.(Model)
		assert.True(t, m.modes.wordDiff, "W key should enable wordDiff")
		assert.NotNil(t, m.file.intraRanges, "ranges should be computed after W")

		result, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'W'}})
		m = result.(Model)
		assert.False(t, m.modes.wordDiff, "second W should disable wordDiff")
		assert.Nil(t, m.file.intraRanges, "ranges should be cleared after second W")
	})
}

func TestModel_RenderWrappedAnnotation_MultiLine(t *testing.T) {
	newModel := func() Model {
		m := testModel(nil, nil)
		m.file.name = "a.go"
		m.layout.width = 120
		m.layout.treeWidth = 20
		m.file.lines = []diff.DiffLine{{NewNum: 1, Content: "line1", ChangeType: diff.ChangeContext}}
		m.layout.focus = paneDiff
		return m
	}

	t.Run("three logical lines: all lines rendered, cursor on first row only", func(t *testing.T) {
		m := newModel()
		var b strings.Builder
		cursor := m.renderer.DiffCursor(m.cfg.noColors)
		m.renderWrappedAnnotation(&b, cursor, "\U0001f4ac ", "first\nsecond\nthird")
		out := b.String()
		assert.Contains(t, out, "first", "first logical line present")
		assert.Contains(t, out, "second", "second logical line present")
		assert.Contains(t, out, "third", "third logical line present")
		rows := strings.Split(strings.TrimRight(out, "\n"), "\n")
		require.Len(t, rows, 3, "three logical lines produce three rows")
		// cursor on first row only
		assert.Equal(t, 1, strings.Count(out, cursor), "cursor appears once on first row")
		// continuation rows begin with leading space+indent (no cursor)
		assert.True(t, strings.HasPrefix(rows[1], " "), "continuation row starts with space cursor column")
		assert.True(t, strings.HasPrefix(rows[2], " "), "continuation row starts with space cursor column")
		// continuation rows indented to align past emoji prefix
		assert.Contains(t, rows[1], "   second", "second row aligned with 3-space indent past emoji")
		assert.Contains(t, rows[2], "   third", "third row aligned with 3-space indent past emoji")
	})

	t.Run("file-level continuation uses 9-space indent", func(t *testing.T) {
		m := newModel()
		var b strings.Builder
		cursor := m.renderer.DiffCursor(m.cfg.noColors)
		m.renderWrappedAnnotation(&b, cursor, "\U0001f4ac file: ", "alpha\nbeta")
		out := b.String()
		rows := strings.Split(strings.TrimRight(out, "\n"), "\n")
		require.Len(t, rows, 2)
		// file-level emoji width = 9; continuation should have 9 spaces of indent
		assert.Contains(t, rows[1], strings.Repeat(" ", 9)+"beta", "continuation indented to align past 💬 file: prefix")
	})

	t.Run("line-level body starting file colon uses line prefix indent", func(t *testing.T) {
		m := newModel()
		var b strings.Builder
		cursor := m.renderer.DiffCursor(m.cfg.noColors)
		m.renderWrappedAnnotation(&b, cursor, "\U0001f4ac ", "file: alpha\nbeta")
		out := b.String()
		rows := strings.Split(strings.TrimRight(out, "\n"), "\n")
		require.Len(t, rows, 2)
		assert.Contains(t, rows[1], strings.Repeat(" ", 3)+"beta", "line-level continuation should align past 💬 prefix")
		assert.NotContains(t, rows[1], strings.Repeat(" ", 9)+"beta", "line-level body must not be treated as file-level prefix")
	})

	t.Run("two logical lines each wrap, counts grow", func(t *testing.T) {
		m := newModel()
		m.layout.width = 40 // narrow pane to force wrap
		m.layout.treeWidth = 8
		first := strings.Repeat("alpha ", 20)  // wraps multiple rows
		second := strings.Repeat("bravo ", 20) // wraps multiple rows
		body := first + "\n" + second
		var b strings.Builder
		cursor := m.renderer.DiffCursor(m.cfg.noColors)
		m.renderWrappedAnnotation(&b, cursor, "\U0001f4ac ", body)
		out := b.String()
		rows := strings.Split(strings.TrimRight(out, "\n"), "\n")
		assert.Greater(t, len(rows), 3, "both logical lines wrap beyond one row")
		assert.Equal(t, 1, strings.Count(out, cursor), "cursor only on very first visual row")
		assert.Contains(t, out, "alpha", "first logical line content present")
		assert.Contains(t, out, "bravo", "second logical line content present")
	})
}

// benchDiffLines builds a realistic mixed diff: context, added, and removed lines
// in roughly the proportions a review diff has, with source-like content.
func benchDiffLines(n int) []diff.DiffLine {
	lines := make([]diff.DiffLine, n)
	bodies := []string{
		"func (s *Store) Get(key string) (Value, error) {",
		"\tif v, ok := s.cache[key]; ok { return v, nil }",
		"\treturn Value{}, fmt.Errorf(\"lookup %q: %w\", key, ErrMissing)",
		"",
		"// resolve walks the chain until a terminal node is reached",
	}
	oldNum, newNum := 1, 1
	for i := range lines {
		content := bodies[i%len(bodies)]
		switch i % 7 {
		case 3:
			lines[i] = diff.DiffLine{OldNum: oldNum, Content: content, ChangeType: diff.ChangeRemove}
			oldNum++
		case 4:
			lines[i] = diff.DiffLine{NewNum: newNum, Content: content, ChangeType: diff.ChangeAdd}
			newNum++
		default:
			lines[i] = diff.DiffLine{OldNum: oldNum, NewNum: newNum, Content: content, ChangeType: diff.ChangeContext}
			oldNum++
			newNum++
		}
	}
	return lines
}

// benchModel builds a Model with the production color palette and pre-computed
// highlight strings, loaded with an n-line diff and sized to a typical terminal.
func benchModel(b *testing.B, n int) Model {
	b.Helper()
	lines := benchDiffLines(n)
	res := style.NewResolver(style.Colors{
		Accent: "#D5895F", Border: "#585858", Normal: "#d0d0d0", Muted: "#585858",
		SelectedFg: "#ffffaf", SelectedBg: "#D5895F", Annotation: "#ffd700", CursorFg: "#bbbb44",
		AddFg: "#87d787", AddBg: "#123800", RemoveFg: "#ff8787", RemoveBg: "#4D1100",
		ModifyFg: "#f5c542", ModifyBg: "#3D2E00", StatusFg: "#202020", StatusBg: "#C5794F",
		SearchFg: "#1a1a1a", SearchBg: "#4a4a00",
	})
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) {
			return []diff.FileEntry{{Path: "large.go"}}, nil
		},
		FileDiffFunc: func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return lines, nil },
	}
	m, err := NewModel(ModelConfig{
		Renderer: renderer, Store: annotation.NewStore(), Highlighter: noopHighlighter(),
		StyleResolver: res, StyleRenderer: style.NewRenderer(res), SGR: style.SGR{},
		WordDiffer: worddiff.New(), Overlay: overlay.NewManager(), Themes: fakeThemeCatalog{},
		TreeWidthRatio: 3, AnnotationMarker: "\U0001f4ac",
		NewFileTree: testFileTreeFactory(), ParseTOC: testParseTOCFactory(),
	})
	require.NoError(b, err)

	res2, _ := m.Update(tea.WindowSizeMsg{Width: 160, Height: 44})
	m = res2.(Model)
	res2, _ = m.Update(filesLoadedMsg{entries: []diff.FileEntry{{Path: "large.go"}}})
	m = res2.(Model)
	// seq must match the load the file list just issued, or handleFileLoaded drops it as stale
	res2, _ = m.Update(fileLoadedMsg{file: "large.go", seq: m.file.loadSeq, lines: lines})
	m = res2.(Model)
	require.True(b, m.ready && m.filesLoaded, "View must render the real layout, not a loading placeholder")
	require.Len(b, m.file.lines, n, "renderDiff must walk the loaded diff, not the empty-file shortcut")

	// syntax highlighting is pre-computed per file load in production; mirror that
	// so renderDiff walks the highlighted path rather than the plain one.
	highlighted := make([]string, len(lines))
	for i, dl := range lines {
		highlighted[i] = "\033[38;5;114m" + dl.Content + "\033[39m"
	}
	m.file.highlighted = highlighted
	// handleFileLoaded already rendered and filled the cache while the highlighter returned
	// nothing; without this the benchmark measures cached unhighlighted blocks
	m.invalidateRenderCaches()
	m.layout.focus = paneDiff
	m.nav.diffCursor = len(lines) / 2
	m.layout.viewport.SetContent(m.renderDiff())
	m.layout.viewport.SetYOffset(m.nav.diffCursor)
	return m
}

var benchDiffSizes = []int{500, 2_000, 10_000, 50_000}

// BenchmarkModel_RenderDiff measures the full-diff re-render that every keystroke
// during annotation triggers (annotate.go handleAnnotateKey).
func BenchmarkModel_RenderDiff(b *testing.B) {
	for _, n := range benchDiffSizes {
		b.Run(fmt.Sprintf("lines=%d", n), func(b *testing.B) {
			m := benchModel(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				sink = m.renderDiff()
			}
		})
	}
}

// BenchmarkModel_View measures the per-frame cost that does NOT include a
// full re-render: viewport slicing plus lipgloss pane assembly. Compare against
// BenchmarkModel_RenderDiff to see how much of a keystroke is the re-render.
func BenchmarkModel_View(b *testing.B) {
	for _, n := range benchDiffSizes {
		b.Run(fmt.Sprintf("lines=%d", n), func(b *testing.B) {
			m := benchModel(b, n)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				sink = m.View()
			}
		})
	}
}

// sink prevents the compiler from eliminating benchmark render calls.
var sink string

var updateGolden = flag.Bool("update-golden", false, "rewrite testdata goldens from current output")

// goldenModel builds a deterministic model for the render golden. The content mixes change types,
// tabs, wide runes and lines long enough to force horizontal scroll and wrapping, so the golden
// exercises the gutter, styling, cut and pad paths rather than only the happy one.
func goldenModel(t *testing.T) Model {
	t.Helper()
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package store", ChangeType: diff.ChangeContext},
		{OldNum: 2, NewNum: 2, Content: "", ChangeType: diff.ChangeContext},
		{Content: "⋯ 12 lines ⋯", ChangeType: diff.ChangeDivider},
		{OldNum: 15, Content: "\tif v, ok := s.cache[key]; ok {", ChangeType: diff.ChangeRemove},
		{NewNum: 15, Content: "\tif v, ok := s.cache[key]; ok && !v.stale {", ChangeType: diff.ChangeAdd},
		{OldNum: 16, NewNum: 16, Content: "\t\treturn v, nil", ChangeType: diff.ChangeContext},
		{NewNum: 17, Content: "\t// ленивая инвалидация — 日本語 mixed width", ChangeType: diff.ChangeAdd},
		{OldNum: 17, NewNum: 18, Content: strings.Repeat("long tail content that overflows the pane width ", 6), ChangeType: diff.ChangeContext},
		{OldNum: 18, Content: "\treturn Value{}, ErrMissing", ChangeType: diff.ChangeRemove},
		{NewNum: 19, Content: "\treturn Value{}, fmt.Errorf(\"lookup %q: %w\", key, ErrMissing)", ChangeType: diff.ChangeAdd},
		{OldNum: 19, NewNum: 20, Content: "}", ChangeType: diff.ChangeContext},
	}
	res := style.NewResolver(style.Colors{
		Accent: "#D5895F", Border: "#585858", Normal: "#d0d0d0", Muted: "#585858",
		SelectedFg: "#ffffaf", SelectedBg: "#D5895F", Annotation: "#ffd700", CursorFg: "#bbbb44",
		AddFg: "#87d787", AddBg: "#123800", RemoveFg: "#ff8787", RemoveBg: "#4D1100",
		ModifyFg: "#f5c542", ModifyBg: "#3D2E00", StatusFg: "#202020", StatusBg: "#C5794F",
		SearchFg: "#1a1a1a", SearchBg: "#4a4a00", DiffBg: "#1c1c1c",
	})
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) {
			return []diff.FileEntry{{Path: "store.go"}}, nil
		},
		FileDiffFunc: func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return lines, nil },
	}
	m, err := NewModel(ModelConfig{
		Renderer: renderer, Store: annotation.NewStore(), Highlighter: noopHighlighter(),
		StyleResolver: res, StyleRenderer: style.NewRenderer(res), SGR: style.SGR{},
		WordDiffer: worddiff.New(), Overlay: overlay.NewManager(), Themes: fakeThemeCatalog{},
		TreeWidthRatio: 3, AnnotationMarker: "\U0001f4ac",
		NewFileTree: testFileTreeFactory(), ParseTOC: testParseTOCFactory(),
	})
	require.NoError(t, err)

	res2, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = res2.(Model)
	res2, _ = m.Update(filesLoadedMsg{entries: []diff.FileEntry{{Path: "store.go"}}})
	m = res2.(Model)
	res2, _ = m.Update(fileLoadedMsg{file: "store.go", seq: m.file.loadSeq, lines: lines})
	m = res2.(Model)
	require.Len(t, m.file.lines, len(lines))

	highlighted := make([]string, len(lines))
	for i, dl := range lines {
		highlighted[i] = "\033[38;5;114m" + dl.Content + "\033[39m"
	}
	m.file.highlighted = highlighted
	m.file.lineNumWidth = 2
	m.layout.focus = paneDiff
	m.nav.diffCursor = 0
	return m
}

// goldenStates enumerates the render states the golden covers. Each mutator receives a fresh
// model from goldenModel, so states never leak into each other.
func goldenStates() []struct {
	name  string
	apply func(t *testing.T, m *Model)
} {
	return []struct {
		name  string
		apply func(t *testing.T, m *Model)
	}{
		{"baseline-cursor-first", func(t *testing.T, m *Model) {}},
		{"cursor-mid", func(t *testing.T, m *Model) { m.nav.diffCursor = 5 }},
		{"cursor-last", func(t *testing.T, m *Model) { m.nav.diffCursor = len(m.file.lines) - 1 }},
		{"cursor-on-divider", func(t *testing.T, m *Model) { m.nav.diffCursor = 2 }},
		{"tree-pane-focused", func(t *testing.T, m *Model) { m.layout.focus = paneTree }},
		{"line-numbers", func(t *testing.T, m *Model) { m.modes.lineNumbers = true }},
		{"wrap", func(t *testing.T, m *Model) { m.modes.wrap = true }},
		{"wrap-and-line-numbers", func(t *testing.T, m *Model) { m.modes.wrap = true; m.modes.lineNumbers = true }},
		{"blame", func(t *testing.T, m *Model) {
			m.modes.showBlame = true
			m.file.blameAuthorLen = 6
			// relative, not absolute: RelativeAge buckets by whole hours under 24h, so a
			// hardcoded instant bakes the hour-of-generation into the golden and goes red at
			// the next bucket boundary. an offset from now always renders "3h".
			blameAt := time.Now().Add(-3*time.Hour - 30*time.Minute)
			m.file.blameData = map[int]diff.BlameLine{
				1: {Author: "eugene", Time: blameAt}, 15: {Author: "paskal", Time: blameAt},
				16: {Author: "eugene", Time: blameAt}, 20: {Author: "quetz", Time: blameAt},
			}
		}},
		{"scrolled-right", func(t *testing.T, m *Model) { m.layout.scrollX = 24 }},
		{"narrow-pane", func(t *testing.T, m *Model) { m.layout.width = 46; m.layout.treeWidth = 12 }},
		{"tree-hidden", func(t *testing.T, m *Model) {
			// isolates contentWidth via the treePaneHidden branch: width and treeWidth are
			// untouched, but diffContentWidth switches from width-treeWidth-6 to width-4
			m.layout.treeHidden = true
		}},
		{"search-matches", func(t *testing.T, m *Model) {
			m.search.term = "return"
			m.search.matches = []int{5, 8, 9}
		}},
		{"search-other-term", func(t *testing.T, m *Model) {
			// same match set as search-matches, different term: the only shape that catches a
			// term missing from globalRenderKey, since searchMatch stays true on every row
			m.search.term = "eturn"
			m.search.matches = []int{5, 8, 9}
		}},
		{"word-diff", func(t *testing.T, m *Model) {
			m.modes.wordDiff = true
			m.file.intraRanges = make([][]worddiff.Range, len(m.file.lines))
			m.file.intraRanges[3] = []worddiff.Range{{Start: 20, End: 23}}
			m.file.intraRanges[4] = []worddiff.Range{{Start: 20, End: 34}}
		}},
		{"empty-body-annotation", func(t *testing.T, m *Model) {
			// reachable via --annotations; must still reserve and paint a prefix-only row
			m.store.Add(annotation.Annotation{File: "store.go", Line: 16, Type: " ", Comment: ""})
		}},
		{"annotations", func(t *testing.T, m *Model) {
			m.store.Add(annotation.Annotation{File: "store.go", Line: 15, Type: "+", Comment: "use errors.Is here"})
			m.store.Add(annotation.Annotation{File: "store.go", Line: 20, Type: " ", Comment: "multi\nline\nannotation body"})
		}},
		{"annotation-cursor", func(t *testing.T, m *Model) {
			m.store.Add(annotation.Annotation{File: "store.go", Line: 15, Type: "+", Comment: "use errors.Is here"})
			m.nav.diffCursor = 4
			m.annot.cursorOnAnnotation = true
		}},
		{"file-annotation", func(t *testing.T, m *Model) {
			m.store.Add(annotation.Annotation{File: "store.go", Line: 0, Comment: "file-level note"})
			m.nav.diffCursor = -1
		}},
		{"live-input", func(t *testing.T, m *Model) {
			m.nav.diffCursor = 4
			m.startAnnotation()
			m.annot.input.SetValue("typed so far")
		}},
		{"live-file-input", func(t *testing.T, m *Model) {
			m.startFileAnnotation()
			m.annot.input.SetValue("file note in progress")
		}},
		{"collapsed", func(t *testing.T, m *Model) { m.modes.collapsed.enabled = true }},
		{"no-colors", func(t *testing.T, m *Model) { m.cfg.noColors = true }},
	}
}

// renderGolden renders every state and returns one labeled document.
func renderGolden(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	for _, st := range goldenStates() {
		m := goldenModel(t)
		st.apply(t, &m)
		b.WriteString("===== " + st.name + " =====\n")
		b.WriteString(m.renderDiff())
		b.WriteString("\n")
	}
	return b.String()
}

// TestModel_RenderDiffGolden pins renderDiff's exact bytes across the render states that the
// per-line cache has to reproduce. It is an equivalence harness, not a description of correct
// output: regenerate with -update-golden only after confirming a diff is an intended change.
func TestModel_RenderDiffGolden(t *testing.T) {
	got := renderGolden(t)
	path := filepath.Join("testdata", "renderdiff.golden")

	if *updateGolden {
		require.NoError(t, os.MkdirAll("testdata", 0o750))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o600))
		t.Log("golden updated:", path)
		return
	}

	want, err := os.ReadFile(path) //nolint:gosec // fixed test path
	require.NoError(t, err, "golden missing — regenerate with: go test ./app/ui/ -run RenderDiffGolden -update-golden")
	assert.Equal(t, string(want), got, "renderDiff output changed; if intended, regenerate with -update-golden")
}

// TestModel_RenderDiffCacheMatchesColdRender catches stale cached blocks, which the golden
// structurally cannot: the golden always renders on a fresh model, so it only sees a wrong
// render, never a leftover one. Here each state is reached on a model whose cache was filled
// under a different state, so a render input missing from globalRenderKey shows up as a block
// from the previous state.
//
// Its reach is exactly goldenStates: a field is covered only when two states differ in it AND
// still hit the cache. A state pair that changes something already in the key just misses and
// proves nothing. searchTerm was missing from the key and this test passed anyway, because the
// only search state made every pair flip searchMatch. Adding a field to the key means adding a
// state that isolates it.
func TestModel_RenderDiffCacheMatchesColdRender(t *testing.T) {
	states := goldenStates()
	for _, prev := range states {
		for _, next := range states {
			if prev.name == next.name {
				continue
			}
			t.Run(prev.name+"_then_"+next.name, func(t *testing.T) {
				cold := goldenModel(t)
				next.apply(t, &cold)
				want := cold.renderDiff()

				warmer := goldenModel(t)
				prev.apply(t, &warmer)
				warmer.renderDiff() // fills the cache with blocks rendered under prev

				// carry only the dirty cache into a model that is otherwise clean, so the two
				// states' mutations never stack — this is a stale cache, not a merged state
				got := goldenModel(t)
				got.renderCache = warmer.renderCache
				next.apply(t, &got)
				assert.Equal(t, want, got.renderDiff(), "cached render differs from a cold one")
			})
		}
	}
}

func TestDiffRenderCache(t *testing.T) {
	flags := func(cursor bool) lineRenderFlags { return lineRenderFlags{cursor: cursor} }
	key := func(w int) globalRenderKey { return globalRenderKey{contentWidth: w} }

	t.Run("serves a block rendered under identical flags", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.put(1, flags(false), "block")
		got, ok := c.get(1, flags(false))
		assert.True(t, ok)
		assert.Equal(t, "block", got)
	})

	t.Run("misses when per-line flags differ", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.put(1, flags(false), "block")
		_, ok := c.get(1, flags(true))
		assert.False(t, ok)
	})

	t.Run("rebase drops entries when the global key changes", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.put(1, flags(false), "block")
		c.rebase(key(120), 3)
		_, ok := c.get(1, flags(false))
		assert.False(t, ok)
	})

	t.Run("rebase drops entries when the line count changes", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.put(1, flags(false), "block")
		c.rebase(key(80), 9)
		_, ok := c.get(1, flags(false))
		assert.False(t, ok)
		assert.Len(t, c.blocks, 9)
	})

	t.Run("live input row is never stored or served", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		live := lineRenderFlags{liveInput: true}
		c.put(1, live, "typed")
		_, ok := c.get(1, live)
		assert.False(t, ok, "must not serve the live input row")
		assert.False(t, c.filled[1], "must not store the live input row")
	})

	t.Run("out of range indices are ignored", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 2)
		assert.NotPanics(t, func() { c.put(5, flags(false), "x"); c.put(-1, flags(false), "x") })
		_, ok := c.get(5, flags(false))
		assert.False(t, ok)
		_, ok = c.get(-1, flags(false))
		assert.False(t, ok)
	})

	t.Run("clear resets lastLen so a small file does not pre-size from a large one", func(t *testing.T) {
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.put(1, flags(false), "block")
		c.lastLen = 5_000_000
		c.clear()
		assert.Zero(t, c.lastLen, "estimate belongs to content that is gone")
		_, ok := c.get(1, flags(false))
		assert.False(t, ok)
	})

	t.Run("rebase keeps lastLen so the rebuilt render is still pre-sized", func(t *testing.T) {
		// the render that follows a key change misses on every line and is the expensive
		// one; zeroing the estimate here would skip Grow on exactly that render
		c := &diffRenderCache{}
		c.rebase(key(80), 3)
		c.lastLen = 4096
		c.rebase(key(120), 3)
		assert.Equal(t, 4096, c.lastLen)
	})
}

// BenchmarkModel_AnnotatedKeystroke covers the workflow the cache exists for and that the
// other benchmarks miss: a file that already carries annotations, where every render still
// has to resolve each line against the annotation map.
func BenchmarkModel_AnnotatedKeystroke(b *testing.B) {
	for _, n := range benchDiffSizes {
		b.Run(fmt.Sprintf("lines=%d", n), func(b *testing.B) {
			m := benchModel(b, n)
			for i := 4; i < n; i += n/4 + 1 {
				m.store.Add(annotation.Annotation{File: "large.go", Line: i, Type: " ", Comment: "note"})
			}
			m.invalidateRenderCaches()
			m.startAnnotation()
			key := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				res, _ := m.Update(key)
				m = res.(Model)
				sink = m.View()
			}
		})
	}
}

func TestModel_InvalidateRenderCaches(t *testing.T) {
	m := testModel(nil, nil)
	m.file.name = "a.go"
	m.layout.width = 120
	m.layout.treeWidth = 20

	m.annotationVisualRows("\U0001f4ac ", "one")
	m.annotationVisualRows("\U0001f4ac ", "two")
	require.Len(t, m.annot.rowCache, 2)

	m.file.lines = []diff.DiffLine{{NewNum: 1, Content: "ctx", ChangeType: diff.ChangeContext}}
	m.renderCache.rebase(globalRenderKey{contentWidth: 120}, 1)
	m.renderCache.put(0, lineRenderFlags{}, "cached block")
	m.renderCache.lastLen = 4096

	m.invalidateRenderCaches()
	assert.Empty(t, m.annot.rowCache)
	_, ok := m.renderCache.get(0, lineRenderFlags{})
	assert.False(t, ok, "diff render blocks must be dropped too, not just annotation rows")
	assert.Zero(t, m.renderCache.lastLen, "size estimate belongs to content that is gone")

	// cache must be usable after invalidation (not nil-mapped into a no-op)
	m.annotationVisualRows("\U0001f4ac ", "after")
	assert.Len(t, m.annot.rowCache, 1)
}

// TestModel_HandleFileLoaded_InvalidatesRenderCaches pins the file-load
// invalidation hook. handleFileLoaded must call invalidateRenderCaches so neither
// per-file annotation rows nor cached diff blocks leak across files.
func TestModel_HandleFileLoaded_InvalidatesRenderCaches(t *testing.T) {
	m := testModel([]string{"a.go", "b.go"}, nil)
	m.tree = testNewFileTree([]string{"a.go", "b.go"})
	m.file.name = "a.go"
	m.layout.width = 120
	m.layout.treeWidth = 20

	// populate the cache from the "current file" state
	m.annotationVisualRows("\U0001f4ac ", "one")
	m.annotationVisualRows("\U0001f4ac ", "two")
	require.Len(t, m.annot.rowCache, 2)
	m.renderCache.rebase(globalRenderKey{contentWidth: 120}, 1)
	m.renderCache.put(0, lineRenderFlags{}, "block from a.go")

	lines := []diff.DiffLine{{NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext}}
	result, _ := m.Update(fileLoadedMsg{file: "b.go", lines: lines})
	model := result.(Model)

	assert.Empty(t, model.annot.rowCache, "annotation rows must be cleared after file load")
	// handleFileLoaded re-renders after invalidating, so the cache is legitimately warm
	// again for b.go; what must not survive is a block belonging to a.go
	block, _ := model.renderCache.get(0, lineRenderFlags{})
	assert.NotEqual(t, "block from a.go", block, "a block from the previous file must not survive the switch")
}

// TestModel_ApplyTheme_InvalidatesRenderCaches pins the theme-apply
// invalidation hook. both memos bake in resolver styling and the resolver is not
// comparable so it cannot live in globalRenderKey, making this call the only thing
// standing between a theme change and stale colors.
func TestModel_ApplyTheme_InvalidatesRenderCaches(t *testing.T) {
	renderer := &mocks.RendererMock{
		ChangedFilesFunc: func(string, bool) ([]diff.FileEntry, error) { return nil, nil },
		FileDiffFunc:     func(diff.FileDiffRequest) ([]diff.DiffLine, error) { return nil, nil },
	}
	highlighter := &mocks.SyntaxHighlighterMock{
		HighlightLinesFunc: func(string, []diff.DiffLine) []string { return nil },
		SetStyleFunc:       func(string) bool { return true },
		StyleNameFunc:      func() string { return "orig-style" },
	}
	m := testNewModel(t, renderer, annotation.NewStore(), highlighter, ModelConfig{
		TreeWidthRatio: 3, Overlay: overlay.NewManager(),
	})
	m.file.name = "a.go"
	m.layout.width = 120
	m.layout.treeWidth = 20

	m.annotationVisualRows("\U0001f4ac ", "one")
	m.annotationVisualRows("\U0001f4ac ", "two")
	require.Len(t, m.annot.rowCache, 2)
	m.renderCache.rebase(globalRenderKey{contentWidth: 120}, 1)
	m.renderCache.put(0, lineRenderFlags{}, "block under the old theme")

	m.applyTheme(ThemeSpec{
		Colors: style.Colors{
			Accent: "#bd93f9", Border: "#6272a4", Normal: "#f8f8f2", Muted: "#6272a4",
			SelectedFg: "#f8f8f2", SelectedBg: "#44475a", Annotation: "#f1fa8c",
			CursorFg: "#282a36", CursorBg: "#f8f8f2",
			AddFg: "#50fa7b", AddBg: "#2a4a2a", RemoveFg: "#ff5555", RemoveBg: "#4a2a2a",
			ModifyFg: "#ffb86c", ModifyBg: "#3a3a2a",
			TreeBg: "#21222c", DiffBg: "#282a36",
			StatusFg: "#f8f8f2", StatusBg: "#44475a",
			SearchFg: "#282a36", SearchBg: "#f1fa8c",
		},
		ChromaStyle: "dracula",
	})

	assert.Empty(t, m.annot.rowCache, "annotation rows must be cleared after applyTheme")
	_, ok := m.renderCache.get(0, lineRenderFlags{})
	assert.False(t, ok, "diff blocks bake in resolver colors and must not survive a theme change")
}

func TestModel_WrapLead(t *testing.T) {
	m := testModel(nil, nil)
	m.cfg.wrapHang = true
	tests := []struct {
		name, file, raw string
		width           int
		hang            string
	}{
		{name: "plain prose", file: "plan.md", raw: "Some text", width: 0, hang: ""},
		{name: "bullet", file: "plan.md", raw: "- item text", width: 2, hang: "  "},
		{name: "nested bullet", file: "plan.md", raw: "   - item text", width: 5, hang: "     "},
		{name: "ordered", file: "plan.md", raw: "12. item text", width: 4, hang: "    "},
		{name: "task box", file: "plan.md", raw: "- [ ] todo text", width: 6, hang: "      "},
		{name: "blockquote keeps marker", file: "plan.md", raw: "> quoted text", width: 2, hang: "> "},
		{name: "list in quote", file: "plan.md", raw: "> - item", width: 4, hang: ">   "},
		{name: "code files get no lead", file: "main.go", raw: "    - x", width: 0, hang: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m.file.name = tc.file
			w, hang := m.wrapLead(0, tc.raw)
			assert.Equal(t, tc.width, w)
			assert.Equal(t, tc.hang, hang)
		})
	}

	t.Run("off without --wrap-hang", func(t *testing.T) {
		off := testModel(nil, nil)
		off.file.name = "plan.md"
		w, hang := off.wrapLead(0, "- item text")
		assert.Zero(t, w)
		assert.Empty(t, hang)
	})

	t.Run("fenced lines get no lead", func(t *testing.T) {
		m.file.name = "plan.md"
		m.file.fenced = []bool{false, true}
		w, _ := m.wrapLead(0, "> quoted")
		assert.Equal(t, 2, w)
		w, hang := m.wrapLead(1, "> echo $HOME")
		assert.Zero(t, w, "a > line inside a fence is code, not a quote")
		assert.Empty(t, hang)
	})
}

func TestMarkdownFences(t *testing.T) {
	ctx := func(s string) diff.DiffLine { return diff.DiffLine{Content: s, ChangeType: diff.ChangeContext} }
	add := func(s string) diff.DiffLine { return diff.DiffLine{Content: s, ChangeType: diff.ChangeAdd} }
	rm := func(s string) diff.DiffLine { return diff.DiffLine{Content: s, ChangeType: diff.ChangeRemove} }
	tests := []struct {
		name  string
		lines []diff.DiffLine
		want  []bool
	}{
		{name: "backticks", lines: []diff.DiffLine{ctx("> quote"), ctx("```sh"), ctx("> prompt"), ctx("```"), ctx("> quote")},
			want: []bool{false, true, true, true, false}},
		{name: "tildes", lines: []diff.DiffLine{ctx("~~~"), ctx("- item"), ctx("~~~"), ctx("- item")},
			want: []bool{true, true, true, false}},
		{name: "closing fence needs the same character", lines: []diff.DiffLine{ctx("```"), ctx("~~~"), ctx("x"), ctx("```"), ctx("after")},
			want: []bool{true, true, true, true, false}},
		{name: "closing fence must be at least as long", lines: []diff.DiffLine{ctx("````"), ctx("```"), ctx("x"), ctx("````"), ctx("after")},
			want: []bool{true, true, true, true, false}},
		{name: "text after a fence does not close it", lines: []diff.DiffLine{ctx("```"), ctx("``` not a close"), ctx("```"), ctx("after")},
			want: []bool{true, true, true, false}},
		{name: "changed fence line in a diff does not flip the state twice",
			lines: []diff.DiffLine{rm("```sh"), add("```bash"), ctx("> prompt"), ctx("```"), ctx("> quote")},
			want:  []bool{true, true, true, true, false}},
		{name: "context follows the new side", lines: []diff.DiffLine{rm("```"), ctx("> now a quote"), rm("```")},
			want: []bool{true, false, true}},
		{name: "dividers are skipped", lines: []diff.DiffLine{ctx("```"), {ChangeType: diff.ChangeDivider}, ctx("x")},
			want: []bool{true, false, true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := testModel(nil, nil)
			m.file.lines = tc.lines
			assert.Equal(t, tc.want, m.markdownFences())
		})
	}
}

// wrapHangModel returns a single-file wrap-mode model for plan.md with --wrap-hang on.
func wrapHangModel(lines []diff.DiffLine, indent int, collapsed bool) Model {
	m := testModel([]string{"plan.md"}, map[string][]diff.DiffLine{"plan.md": lines})
	m.cfg.wrapHang = true
	m.cfg.wrapIndent = indent
	m.modes.wrap = true
	m.modes.collapsed.enabled = collapsed
	m.layout.width = 50
	m.layout.treeWidth = 0
	m.file.singleFile = true
	result, _ := m.Update(fileLoadedMsg{file: "plan.md", lines: lines})
	return result.(Model)
}

// textCol returns the visible column where a wrapped row's text starts: after the
// ↪ marker and its padding on continuation rows, at sub on the first row.
func textCol(t *testing.T, row, sub string) int {
	t.Helper()
	if before, rest, ok := strings.Cut(row, "↪"); ok {
		return ansi.StringWidth(before) + 1 + len(rest) - len(strings.TrimLeft(rest, " "))
	}
	before, _, ok := strings.Cut(row, sub)
	require.True(t, ok, "%q not found in row %q", sub, row)
	return ansi.StringWidth(before)
}

func TestModel_WrapRowsHangsListContinuations(t *testing.T) {
	raw := "- keep the old implementation behind a feature flag so we can roll back"
	m := wrapHangModel([]diff.DiffLine{{NewNum: 1, Content: raw, ChangeType: diff.ChangeContext}}, 0, false)
	rows, hang := m.wrapRows(0, raw, raw)
	require.Greater(t, len(rows), 1)
	assert.Equal(t, "  ", hang)
	assert.True(t, strings.HasPrefix(rows[0], "- keep"), "first row keeps the marker")
	for _, r := range rows[1:] {
		assert.LessOrEqual(t, ansi.StringWidth(r)+len(hang), m.wrapBaseWidth(), "continuation plus hang fits the width")
		assert.False(t, strings.HasPrefix(r, " "), "continuation starts with text, the hang supplies the indent")
	}
}

// TestModel_WrapHangRenderMatchesRowCount renders through renderDiff in normal and
// collapsed wrap mode, with --wrap-indent 0 and 2, and checks that every line draws
// exactly wrappedLineCount rows, that the hang changes some lines' row count, and
// that continuation rows start under the item text instead of stacking the indent.
func TestModel_WrapHangRenderMatchesRowCount(t *testing.T) {
	lines := []diff.DiffLine{
		{NewNum: 1, Content: "- keep the old implementation behind a feature flag so we can roll back quickly", ChangeType: diff.ChangeContext},
		{NewNum: 2, Content: "   - [ ] add metrics for lock wait time per shard so we can verify that the contention went away after the rollout", ChangeType: diff.ChangeAdd},
		{NewNum: 3, Content: "> the migration must not change the serialized session format for existing clients", ChangeType: diff.ChangeContext},
		{NewNum: 4, Content: "plain prose has no lead, so it wraps the same way with or without the hang option", ChangeType: diff.ChangeContext},
		{NewNum: 5, Content: "```sh", ChangeType: diff.ChangeContext},
		{NewNum: 6, Content: "> echo this shell prompt inside a fence is long enough to wrap onto another row", ChangeType: diff.ChangeContext},
		{NewNum: 7, Content: "```", ChangeType: diff.ChangeContext},
	}
	for _, collapsed := range []bool{false, true} {
		for _, indent := range []int{0, 2} {
			t.Run(fmt.Sprintf("collapsed=%v/indent=%d", collapsed, indent), func(t *testing.T) {
				m := wrapHangModel(lines, indent, collapsed)
				rows := strings.Split(strings.TrimSuffix(ansi.Strip(m.renderDiff()), "\n"), "\n")

				var drawn [][]string // rendered rows per line; a row without ↪ starts the next line
				for _, r := range rows {
					if strings.Contains(r, "↪") && len(drawn) > 0 {
						drawn[len(drawn)-1] = append(drawn[len(drawn)-1], r)
						continue
					}
					drawn = append(drawn, []string{r})
				}
				require.Len(t, drawn, len(lines))

				off := m
				off.cfg.wrapHang = false
				changed := false
				for i := range lines {
					assert.Len(t, drawn[i], m.wrappedLineCount(i), "line %d draws wrappedLineCount rows", i)
					changed = changed || off.wrappedLineCount(i) != m.wrappedLineCount(i)
				}
				assert.True(t, changed, "the hang changes the row count of at least one line")

				require.Greater(t, len(drawn[0]), 1)
				assert.Equal(t, textCol(t, drawn[0][0], "keep"), textCol(t, drawn[0][1], ""),
					"bullet continuation starts under the item text, --wrap-indent does not stack on the hang")
				// the added line is the one collapsed mode draws through renderWrappedCollapsedLine
				require.Greater(t, len(drawn[1]), 1)
				assert.Equal(t, textCol(t, drawn[1][0], "add"), textCol(t, drawn[1][1], ""),
					"task item continuation starts under the item text")
				assert.Contains(t, drawn[2][1], "↪ > ", "quote continuation repeats the > marker")
				require.Greater(t, len(drawn[5]), 1)
				assert.NotContains(t, drawn[5][1], "↪ >", "a > line inside a fence is code, not a quote")
			})
		}
	}
}

func TestModel_StyledWrapMarkerHang(t *testing.T) {
	m := testModel(nil, nil)
	m.layout.width = 60
	m.layout.treeWidth = 0
	m.file.singleFile = true
	m.cfg.wrapIndent = 2

	assert.Equal(t, " ↪ >   ", ansi.Strip(m.styledWrapMarker("", false, ">   ")), "hang replaces the indent padding")
	assert.Equal(t, " ↪   ", ansi.Strip(m.styledWrapMarker("", false, "")), "no hang keeps the indent padding")

	m.cfg.noColors = true
	assert.Equal(t, "\033[7m ↪ >   \033[27m", m.styledWrapMarker("", true, ">   "),
		"no-colors search match reverses the hang with the marker")
}

var cursorLineColors = style.Colors{
	Accent: "#5f87ff", Border: "#585858", Normal: "#ffffff", Muted: "#6c6c6c", Annotation: "#ffd700",
	SelectedFg: "#ffffaf", SelectedBg: "#303030", CursorFg: "#bbbb44", CursorBg: "#010101", CursorLineBg: "#3c3836",
	AddFg: "#87d787", AddBg: "#003200", RemoveFg: "#ff8787", RemoveBg: "#320000", ModifyFg: "#f5c542", ModifyBg: "#323200",
	WordAddBg: "#006400", WordRemoveBg: "#640000", TreeBg: "#020202", DiffBg: "#030303",
	SearchFg: "#1a1a1a", SearchBg: "#d7d700",
}

func colorModel(t *testing.T, colors style.Colors, lines []diff.DiffLine, idx int) Model {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	m := loadFileIntoModel(t, []string{"a.go", "b.go"}, map[string][]diff.DiffLine{"a.go": lines, "b.go": lines})
	res := style.NewResolver(colors)
	m.resolver, m.renderer = res, style.NewRenderer(res)
	m.layout.focus = paneDiff
	m.nav.diffCursor = idx
	m.invalidateRenderCaches()
	return m
}

func rowBackgrounds(t *testing.T, row string) []string {
	t.Helper()
	var res []string
	bg := ""
	for row != "" {
		if !strings.HasPrefix(row, "\x1b[") {
			_, size := utf8.DecodeRuneInString(row)
			for range ansi.StringWidth(row[:size]) {
				res = append(res, bg)
			}
			row = row[size:]
			continue
		}
		end := strings.IndexByte(row, 'm')
		require.Positive(t, end)
		params := strings.Split(row[2:end], ";")
		row = row[end+1:]
		for i := 0; i < len(params); i++ {
			switch params[i] {
			case "", "0", "49":
				bg = ""
			case "38", "48":
				require.Greater(t, len(params), i+4)
				if params[i] == "48" {
					var rgb [3]int
					for j := range rgb {
						n, err := strconv.Atoi(params[i+2+j])
						require.NoError(t, err)
						rgb[j] = n
					}
					bg = fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2])
				}
				i += 4
			}
		}
	}
	return res
}

func TestModel_CursorLineBackground(t *testing.T) {
	const pane, codeCol, codeEnd = "#030303", 11, 79
	long := " " + strings.Repeat("word ", 40)
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "ctx" + long, ChangeType: diff.ChangeContext},
		{OldNum: 2, Content: "old" + long, ChangeType: diff.ChangeRemove},
		{NewNum: 2, Content: "new" + long, ChangeType: diff.ChangeAdd},
		{Content: "⋯ 5 lines ⋯", ChangeType: diff.ChangeDivider},
		{OldNum: 8, Content: "gone" + long, ChangeType: diff.ChangeRemove},
	}
	wrap := func(m *Model) { m.modes.wrap = true }
	scroll := func(m *Model) { m.layout.scrollX = 4 }
	collapsed := func(m *Model) { m.modes.collapsed.enabled = true }
	collapsedWrap := func(m *Model) { collapsed(m); wrap(m) }
	search := func(m *Model) { m.search.term = "word"; m.search.matches = []int{2} }

	tests := []struct {
		name string
		idx  int
		set  func(m *Model)
		want string
	}{
		{name: "context", idx: 0, want: "#3c3836"},
		{name: "context wrapped", idx: 0, set: wrap, want: "#3c3836"},
		{name: "context scrolled", idx: 0, set: scroll, want: "#3c3836"},
		{name: "remove", idx: 1, want: "#471a1a"},
		{name: "remove wrapped", idx: 1, set: wrap, want: "#471a1a"},
		{name: "add", idx: 2, want: "#1a471a"},
		{name: "add wrapped", idx: 2, set: wrap, want: "#1a471a"},
		{name: "add scrolled", idx: 2, set: scroll, want: "#1a471a"},
		{name: "divider keeps the pane background", idx: 3, want: pane},
		{name: "collapsed modify", idx: 2, set: collapsed, want: "#47471a"},
		{name: "collapsed modify wrapped", idx: 2, set: collapsedWrap, want: "#47471a"},
		{name: "collapsed delete placeholder", idx: 4, set: collapsed, want: "#471a1a"},
		{name: "collapsed delete placeholder in wrap mode", idx: 4, set: collapsedWrap, want: "#471a1a"},
		{name: "collapsed search match keeps the search color", idx: 2,
			set: func(m *Model) { collapsed(m); search(m) }, want: "#d7d700"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			render := func(colors style.Colors) (Model, []string) {
				m := colorModel(t, colors, lines, tc.idx)
				m.modes.lineNumbers = true
				m.file.lineNumWidth = 4
				if tc.set != nil {
					tc.set(&m)
				}
				return m, strings.Split(m.renderDiff(), "\n")
			}
			m, rows := render(cursorLineColors)
			unset := cursorLineColors
			unset.CursorLineBg = ""
			_, plain := render(unset)
			require.Len(t, rows, len(plain))

			first := slices.IndexFunc(rows, func(r string) bool { return strings.HasPrefix(ansi.Strip(r), "▶") })
			require.GreaterOrEqual(t, first, 0)
			height := m.hunkLineHeight(tc.idx, m.findHunks(), m.buildAnnotationSet())
			for i, row := range rows {
				if i < first || i >= first+height {
					assert.Equal(t, plain[i], row, "row %d is not the cursor row", i)
					continue
				}
				assert.Equal(t, strings.TrimRight(ansi.Strip(plain[i]), " "), strings.TrimRight(ansi.Strip(row), " "))
				got, was := rowBackgrounds(t, row), rowBackgrounds(t, plain[i])
				assert.Equal(t, was[:codeCol], got[:codeCol], "gutters keep their background")
				if lines[tc.idx].ChangeType != diff.ChangeDivider {
					require.GreaterOrEqual(t, len(got), codeEnd, "the background covers the full width")
				}
				if len(got) > codeEnd {
					assert.Equal(t, []string{pane}, got[codeEnd:], "the overflow marker keeps the pane background")
				}
				for col, bg := range got[codeCol:min(len(got), codeEnd)] {
					require.Equal(t, tc.want, bg, "row %d col %d", i, codeCol+col)
				}
			}
		})
	}
}

func TestModel_CursorLineKeepsWordDiffAndSearch(t *testing.T) {
	lines := []diff.DiffLine{
		{OldNum: 1, Content: "value one here", ChangeType: diff.ChangeRemove},
		{NewNum: 1, Content: "value two here", ChangeType: diff.ChangeAdd},
		{OldNum: 2, NewNum: 2, Content: "value three here", ChangeType: diff.ChangeContext},
	}
	tests := []struct {
		name string
		idx  int
		set  func(m *Model)
		want []string
	}{
		{name: "word-diff on add", idx: 1, set: func(m *Model) { m.modes.wordDiff = true; m.recomputeIntraRanges() },
			want: []string{"#1a471a", "#1a741a", "#1a471a"}},
		{name: "word-diff on remove", idx: 0, set: func(m *Model) { m.modes.wordDiff = true; m.recomputeIntraRanges() },
			want: []string{"#471a1a", "#741a1a", "#471a1a"}},
		{name: "search on add", idx: 1,
			set:  func(m *Model) { m.search.term = "two"; m.search.matches = []int{1} },
			want: []string{"#1a471a", "#d7d700", "#1a471a"}},
		{name: "search on context", idx: 2,
			set:  func(m *Model) { m.search.term = "three"; m.search.matches = []int{2} },
			want: []string{"#3c3836", "#d7d700", "#3c3836"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := colorModel(t, cursorLineColors, lines, tc.idx)
			tc.set(&m)
			row := strings.Split(m.renderDiff(), "\n")[tc.idx]
			assert.Equal(t, tc.want, slices.Compact(rowBackgrounds(t, row)[1:]))
		})
	}
}

func TestModel_CursorLineFollowsThemeChange(t *testing.T) {
	lines := []diff.DiffLine{{OldNum: 1, NewNum: 1, Content: "ctx", ChangeType: diff.ChangeContext}}
	unset := cursorLineColors
	unset.CursorLineBg = ""
	m := colorModel(t, unset, lines, 0)
	codeBg := func() string { return rowBackgrounds(t, strings.Split(m.renderDiff(), "\n")[0])[5] }
	require.Equal(t, "#030303", codeBg())

	m.applyTheme(ThemeSpec{Colors: cursorLineColors})
	assert.Equal(t, "#3c3836", codeBg())

	m.applyTheme(ThemeSpec{Colors: unset})
	assert.Equal(t, "#030303", codeBg())
}
