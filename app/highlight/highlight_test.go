package highlight

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/umputun/revdiff/app/diff"
)

func TestHighlighter_HighlightLines(t *testing.T) {
	h := New("monokai", true)

	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{OldNum: 2, NewNum: 2, Content: "", ChangeType: diff.ChangeContext},
		{OldNum: 3, NewNum: 3, Content: `import "fmt"`, ChangeType: diff.ChangeContext},
		{OldNum: 4, NewNum: 4, Content: "", ChangeType: diff.ChangeContext},
		{NewNum: 5, Content: "func main() {", ChangeType: diff.ChangeAdd},
		{NewNum: 6, Content: `	fmt.Println("hello")`, ChangeType: diff.ChangeAdd},
		{NewNum: 7, Content: "}", ChangeType: diff.ChangeAdd},
	}

	result := h.HighlightLines("main.go", lines)
	require.NotNil(t, result)
	assert.Len(t, result, len(lines))

	// context lines should have ANSI codes
	assert.Contains(t, result[0], "\033[", "context line should contain ANSI escape")
	assert.Contains(t, result[0], "package")

	// added lines should have ANSI codes
	assert.Contains(t, result[4], "\033[", "added line should contain ANSI escape")
	assert.Contains(t, result[4], "func")
}

func TestHighlighter_HighlightLinesWithRemoved(t *testing.T) {
	h := New("monokai", true)

	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{OldNum: 2, Content: `var x = "old"`, ChangeType: diff.ChangeRemove},
		{NewNum: 2, Content: `var x = "new"`, ChangeType: diff.ChangeAdd},
		{OldNum: 3, NewNum: 3, Content: "", ChangeType: diff.ChangeContext},
	}

	result := h.HighlightLines("main.go", lines)
	require.NotNil(t, result)
	assert.Len(t, result, len(lines))

	// removed line should have ANSI codes
	assert.Contains(t, result[1], "\033[", "removed line should contain ANSI escape")
	assert.Contains(t, result[1], "old")

	// added line should have ANSI codes
	assert.Contains(t, result[2], "\033[", "added line should contain ANSI escape")
	assert.Contains(t, result[2], "new")
}

func TestHighlighter_HighlightLinesWithDivider(t *testing.T) {
	h := New("monokai", true)

	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{Content: "~~~", ChangeType: diff.ChangeDivider},
		{OldNum: 10, NewNum: 10, Content: `func foo() {}`, ChangeType: diff.ChangeContext},
	}

	result := h.HighlightLines("main.go", lines)
	require.NotNil(t, result)
	assert.Len(t, result, len(lines))
	assert.Empty(t, result[1], "divider should have empty highlighted content")
}

func TestHighlighter_DisabledReturnsNil(t *testing.T) {
	h := New("monokai", false)
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
	}
	assert.Nil(t, h.HighlightLines("main.go", lines))
}

func TestHighlighter_UnknownFileReturnsNil(t *testing.T) {
	h := New("monokai", true)
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "some data", ChangeType: diff.ChangeContext},
	}
	assert.Nil(t, h.HighlightLines("data.unknownext12345", lines))
}

func TestHighlighter_EmptyLinesReturnsNil(t *testing.T) {
	h := New("monokai", true)
	assert.Nil(t, h.HighlightLines("main.go", nil))
	assert.Nil(t, h.HighlightLines("main.go", []diff.DiffLine{}))
}

func TestHighlighter_DefaultStyle(t *testing.T) {
	h := New("", true)
	assert.Equal(t, "monokai", h.styleName)
}

func TestHighlighter_EnabledState(t *testing.T) {
	h := New("monokai", false)
	assert.False(t, h.enabled)
	h2 := New("monokai", true)
	assert.True(t, h2.enabled)
}

// verifies that syntax highlighting works correctly on files where all lines
// are ChangeContext (no-git file review mode).
func TestHighlighter_ContextOnlyFile(t *testing.T) {
	h := New("monokai", true)

	// simulate a Go file viewed in context-only mode (all lines are ChangeContext)
	lines := []diff.DiffLine{
		{OldNum: 1, NewNum: 1, Content: "package main", ChangeType: diff.ChangeContext},
		{OldNum: 2, NewNum: 2, Content: "", ChangeType: diff.ChangeContext},
		{OldNum: 3, NewNum: 3, Content: `import "fmt"`, ChangeType: diff.ChangeContext},
		{OldNum: 4, NewNum: 4, Content: "", ChangeType: diff.ChangeContext},
		{OldNum: 5, NewNum: 5, Content: "func main() {", ChangeType: diff.ChangeContext},
		{OldNum: 6, NewNum: 6, Content: `	fmt.Println("hello")`, ChangeType: diff.ChangeContext},
		{OldNum: 7, NewNum: 7, Content: "}", ChangeType: diff.ChangeContext},
	}

	result := h.HighlightLines("main.go", lines)
	require.NotNil(t, result, "should produce highlighted output for context-only file")
	assert.Len(t, result, len(lines))

	// all non-empty lines should contain ANSI escape codes for syntax highlighting
	for i, hl := range result {
		if lines[i].Content != "" {
			assert.Contains(t, hl, "\033[", "line %d (%q) should have ANSI highlighting", i+1, lines[i].Content)
		}
	}

	// verify keywords are highlighted
	assert.Contains(t, result[0], "package", "should preserve keyword text")
	assert.Contains(t, result[4], "func", "should preserve keyword text")
}

func TestReconstructFiles(t *testing.T) {
	lines := []diff.DiffLine{
		{Content: "line1", ChangeType: diff.ChangeContext},
		{Content: "removed", ChangeType: diff.ChangeRemove},
		{Content: "added", ChangeType: diff.ChangeAdd},
		{Content: "~~~", ChangeType: diff.ChangeDivider},
		{Content: "line2", ChangeType: diff.ChangeContext},
	}

	h := New("monokai", true)
	newFile, oldFile := h.reconstructFiles(lines)

	assert.Equal(t, "line1\nadded\nline2\n", newFile)
	assert.Equal(t, "line1\nremoved\nline2\n", oldFile)
}

func TestWriteTokenANSI_PlainText(t *testing.T) {
	var b strings.Builder
	style := styles.Get("monokai")
	writeTokenANSI(&b, chroma.None, "hello", style)
	assert.Contains(t, b.String(), "hello")
}

func TestWriteTokenANSI_WithAttributes(t *testing.T) {
	style := styles.Get("monokai")

	t.Run("foreground color", func(t *testing.T) {
		var b strings.Builder
		// keyword tokens typically have foreground color in monokai
		writeTokenANSI(&b, chroma.Keyword, "func", style)
		result := b.String()
		assert.Contains(t, result, "\033[38;2;", "should contain RGB foreground")
		assert.Contains(t, result, "func")
		assert.Contains(t, result, "\033[39m", "should reset foreground")
	})

	t.Run("bold attribute", func(t *testing.T) {
		var b strings.Builder
		// use NameBuiltin which is typically bold in monokai
		writeTokenANSI(&b, chroma.GenericStrong, "strong", style)
		result := b.String()
		assert.Contains(t, result, "strong")
		// GenericStrong should be bold
		if strings.Contains(result, "\033[1m") {
			assert.Contains(t, result, "\033[22m", "bold should be reset")
		}
	})
}

func TestSetStyle(t *testing.T) {
	h := New("monokai", true)
	assert.Equal(t, "monokai", h.StyleName())

	ok := h.SetStyle("dracula")
	assert.True(t, ok)
	assert.Equal(t, "dracula", h.StyleName())
}

func TestSetStyle_unknownStyle(t *testing.T) {
	h := New("monokai", true)
	ok := h.SetStyle("nonexistent-style-xyz")
	assert.False(t, ok)
	assert.Equal(t, "monokai", h.StyleName(), "style should not change on failure")
}

func TestHighlighter_LongQuotedStringUsesStringColor(t *testing.T) {
	// pins the regexp2 v2.7.1 regression that repainted a long Go quoted string as an error
	// 20k stays above the old backtracking cap and below Chroma's fixed 250ms rule timeout
	h := New("monokai", true)

	render := func(n int) string {
		content := `x := "` + strings.Repeat("a", n) + `"`
		got := h.HighlightLines("main.go", []diff.DiffLine{{NewNum: 1, Content: content, ChangeType: diff.ChangeContext}})
		require.Len(t, got, 1)
		return got[0]
	}

	fg := func(tt chroma.TokenType) string {
		c := styles.Get("monokai").Get(tt).Colour //nolint:misspell // chroma API uses British spelling
		return fmt.Sprintf("\033[38;2;%d;%d;%dm", c.Red(), c.Green(), c.Blue())
	}

	long := render(20000)
	assert.Contains(t, long, fg(chroma.LiteralString), "long literal must keep the string color")
	assert.NotContains(t, long, fg(chroma.Error), "long literal must not be painted as an error token")
}

func TestHighlighter_StalledLexerReturnsNil(t *testing.T) {
	// pins issue #457: chroma v2.27.0 lexers that match the empty string froze HighlightLines
	tests := []struct {
		name     string
		filename string
		lines    []diff.DiffLine
	}{
		{name: "jsonata unmatched single quote", filename: "f.jsonata", lines: []diff.DiffLine{
			{NewNum: 1, Content: "a", ChangeType: diff.ChangeAdd},
			{NewNum: 2, Content: "it's", ChangeType: diff.ChangeAdd},
			{NewNum: 3, Content: "b", ChangeType: diff.ChangeAdd},
		}},
		{name: "jsonata unmatched double quote", filename: "f.jsonata", lines: []diff.DiffLine{
			{NewNum: 1, Content: `"x`, ChangeType: diff.ChangeAdd},
		}},
		{name: "jsonata transform operator", filename: "f.jsonata", lines: []diff.DiffLine{
			{NewNum: 1, Content: `$ ~> |$|{"a": 1}|`, ChangeType: diff.ChangeAdd},
		}},
		{name: "jungle division", filename: "monkey.jungle", lines: []diff.DiffLine{
			{NewNum: 1, Content: "a / b", ChangeType: diff.ChangeAdd},
		}},
		{name: "stall only in removed line", filename: "f.jsonata", lines: []diff.DiffLine{
			{OldNum: 1, NewNum: 1, Content: "$x", ChangeType: diff.ChangeContext},
			{OldNum: 2, Content: "it's", ChangeType: diff.ChangeRemove},
			{NewNum: 2, Content: "$y", ChangeType: diff.ChangeAdd},
		}},
	}

	h := New("monokai", true)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Nil(t, highlightWithin(t, h, tc.filename, tc.lines))
		})
	}
}

func TestHighlighter_HealthyJSONataMatchesUnguardedOutput(t *testing.T) {
	src := []string{
		`/* totals */`,
		`$sum(Account.Order.Product.(Price * Quantity))`,
		`{"name": $uppercase(name), "tags": tags[0..2], "ok": true}`,
		`$filter($, function($v) { $v.price > 10.5 and $v.qty != 0 })`,
	}
	lines := make([]diff.DiffLine, len(src))
	for i, s := range src {
		lines[i] = diff.DiffLine{OldNum: i + 1, NewNum: i + 1, Content: s, ChangeType: diff.ChangeContext}
	}

	h := New("monokai", true)
	got := h.HighlightLines("f.jsonata", lines)
	require.Len(t, got, len(src))

	lexer := lexers.Match("f.jsonata")
	require.NotNil(t, lexer)
	want := h.highlightFile(chroma.Coalesce(lexer), styles.Get("monokai"), strings.Join(src, "\n")+"\n")
	assert.Equal(t, want, got)
	assert.Contains(t, got[1], "\033[", "healthy jsonata keeps its colors")
}

func TestHighlighter_LongHealthyJungleKeepsHighlighting(t *testing.T) {
	lines := make([]diff.DiffLine, 0, 600)
	for i := range 300 {
		lines = append(lines,
			diff.DiffLine{NewNum: 2*i + 1, Content: "project.manifest = manifest.xml", ChangeType: diff.ChangeAdd},
			diff.DiffLine{NewNum: 2*i + 2, Content: "base.sourcePath = source;common", ChangeType: diff.ChangeAdd})
	}

	got := New("monokai", true).HighlightLines("monkey.jungle", lines)
	require.Len(t, got, len(lines))
	assert.Contains(t, got[len(got)-1], "\033[")
}

func TestHighlighter_StallDoesNotAffectNextFile(t *testing.T) {
	h := New("monokai", true)
	stalled := []diff.DiffLine{{NewNum: 1, Content: "it's", ChangeType: diff.ChangeAdd}}
	healthy := []diff.DiffLine{{NewNum: 1, Content: "$sum(Price)", ChangeType: diff.ChangeAdd}}

	assert.Nil(t, highlightWithin(t, h, "a.jsonata", stalled))
	got := h.HighlightLines("b.jsonata", healthy)
	require.Len(t, got, 1)
	assert.Contains(t, got[0], "\033[")
}

func highlightWithin(t *testing.T, h *Highlighter, filename string, lines []diff.DiffLine) []string {
	t.Helper()
	done := make(chan []string, 1)
	go func() { done <- h.HighlightLines(filename, lines) }()
	select {
	case got := <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("HighlightLines did not return")
		return nil
	}
}

func TestLoadStyles(t *testing.T) {
	const keywordXML = `<style name="kanagawa-dragon"><entry type="Keyword" style="#ff0000"/></style>`
	builtin := styles.Registry["kanagawa-dragon"]
	t.Cleanup(func() {
		delete(styles.Registry, "my-dragon")
		styles.Registry["kanagawa-dragon"] = builtin
	})

	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	write("my-dragon.xml", keywordXML)
	write("Monokai.xml", keywordXML)
	write("swapoff.xml", keywordXML)
	write("broken.xml", `<style name="broken"><entry type="NoSuchToken" style="#ff0000"/></style>`)
	write("notes.txt", keywordXML)
	write(".xml", keywordXML)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "subdir.xml"), 0o700))

	errs := LoadStyles(dir)
	require.Len(t, errs, 3)
	assert.Contains(t, errs[0].Error(), `"Monokai" is already taken`)
	assert.Contains(t, errs[1].Error(), "broken.xml")
	assert.Contains(t, errs[2].Error(), `"swapoff" is already taken`)

	assert.True(t, IsValidStyle("my-dragon"))
	assert.True(t, IsValidStyle("My-Dragon"))
	assert.False(t, IsValidStyle("broken"))
	assert.False(t, IsValidStyle("notes"))
	assert.False(t, IsValidStyle("subdir"))
	assert.False(t, IsValidStyle(""))
	assert.Equal(t, "my-dragon", styles.Get("my-dragon").Name)
	assert.Same(t, builtin, styles.Get("kanagawa-dragon"), "the xml name attribute must not replace a built-in")
	assert.NotEqual(t, "#ff0000", styles.Get("monokai").Get(chroma.Keyword).Colour.String()) //nolint:misspell // chroma API

	h := New("my-dragon", true)
	assert.Equal(t, "my-dragon", h.StyleName())
	hl := h.HighlightLines("main.go", []diff.DiffLine{{NewNum: 1, Content: "package main", ChangeType: diff.ChangeAdd}})
	require.Len(t, hl, 1)
	assert.Contains(t, hl[0], "\033[38;2;255;0;0mpackage")
}

func TestLoadStyles_NoDir(t *testing.T) {
	assert.Empty(t, LoadStyles(""))
	assert.Empty(t, LoadStyles(filepath.Join(t.TempDir(), "missing")))
}

func TestLoadStyles_UnreadableDir(t *testing.T) {
	file := filepath.Join(t.TempDir(), "styles")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	errs := LoadStyles(file)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "list styles in "+file)
}

func TestLoadStyles_GlobMetacharsInDir(t *testing.T) {
	t.Cleanup(func() { delete(styles.Registry, "bracket-style") })
	dir := filepath.Join(t.TempDir(), "home[1]")
	require.NoError(t, os.Mkdir(dir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bracket-style.xml"),
		[]byte(`<style name="x"><entry type="Keyword" style="#ff0000"/></style>`), 0o600))
	assert.Empty(t, LoadStyles(dir))
	assert.True(t, IsValidStyle("bracket-style"))
}

func TestLoadStyles_SkipsNonRegularAndLockFiles(t *testing.T) {
	t.Cleanup(func() { delete(styles.Registry, "linked") })
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "real.xml")
	require.NoError(t, os.WriteFile(target, []byte(`<style name="x"><entry type="Keyword" style="#ff0000"/></style>`), 0o600))
	require.NoError(t, os.Symlink(target, filepath.Join(dir, "linked.xml")))
	require.NoError(t, os.Symlink("user@host.1:1", filepath.Join(dir, ".#linked.xml")))
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe.xml"), 0o600); err != nil {
		t.Skipf("mkfifo unsupported: %v", err)
	}

	done := make(chan []error, 1)
	go func() { done <- LoadStyles(dir) }()
	var errs []error
	select {
	case errs = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("LoadStyles blocked on a fifo")
	}
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "pipe.xml")
	assert.Contains(t, errs[0].Error(), "not a regular file")
	assert.True(t, IsValidStyle("linked"))
	assert.False(t, IsValidStyle("pipe"))
}
