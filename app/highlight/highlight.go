package highlight

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/dlclark/regexp2/v2"

	"github.com/umputun/revdiff/app/diff"
)

// maxBacktrackingStack raises regexp2's default 100k-slot cap for long single-line tokens. The
// 40k-character Go string that exposed the regression needs 240,045 slots, leaving about four
// times headroom. Each slot is an int, so one million slots allow about 8 MB for runtrack on
// 64-bit targets. regexp2 caps only runtrack; runstack grows through doubleIntSlice with no limit
// check, so the two stacks together can use roughly twice the nominal runtrack budget.
//
// Chroma compiles lexer rules with a bare regexp2.Compile and sets a separate 250ms MatchTimeout on
// each rule. matchRules ignores either error and tries later rules, so affected text can lose its
// intended color or fall back to chroma.Error. Raising this cap cannot help once the timeout is the
// binding ceiling. This finite budget does not restore regexp2's former unbounded behavior, and
// larger tokens can still exceed either ceiling.
const maxBacktrackingStack = 1_000_000

// chroma defers rule compilation until a lexer is first used, and a Highlighter is the only way
// into that path, so raising the package default here reaches every lexer revdiff builds.
var raiseBacktrackingCap = sync.OnceFunc(func() {
	regexp2.DefaultOptimizationOptions.MaxBacktrackingStackSize = maxBacktrackingStack
})

// maxEmptyTokenRun bounds consecutive empty tokens from a lexer. In chroma v2.27.0 a rule that
// matches the empty string (JSONata's last rule, Jungle on `/` or `*`) emits empty tokens without
// advancing, and chroma.Coalesce drops empty tokens inside its own loop, so tokenizing never
// returns.
const maxEmptyTokenRun = 1000

// stallGuard wraps a lexer below chroma.Coalesce, the only place the empty tokens are still
// visible, and ends tokenizing once the lexer stops advancing. stalled stays set across Tokenise
// calls, so one guard shared by the old and new side reports a stall on either.
type stallGuard struct {
	chroma.Lexer
	stalled bool
}

// Tokenise implements chroma.Lexer.
func (g *stallGuard) Tokenise(options *chroma.TokeniseOptions, text string) (chroma.Iterator, error) {
	it, err := g.Lexer.Tokenise(options, text)
	if err != nil {
		return nil, fmt.Errorf("tokenise: %w", err)
	}
	empty, done := 0, false
	return func() chroma.Token {
		if done {
			return chroma.EOF
		}
		tok := it()
		if tok == chroma.EOF || tok.Value != "" {
			empty = 0
			return tok
		}
		empty++
		if empty > maxEmptyTokenRun {
			g.stalled, done = true, true
			return chroma.EOF
		}
		return tok
	}, nil
}

// chromaFallbackStyle is the name of the Chroma style that doubles as styles.Fallback.
// styles.Get returns Fallback for unknown names, but "swapoff" is a real built-in style
// whose registry entry IS the Fallback sentinel, so we must special-case it.
const chromaFallbackStyle = "swapoff"

// Highlighter applies syntax highlighting to source code lines using Chroma.
type Highlighter struct {
	styleName string
	enabled   bool
}

// New creates a Highlighter with the given Chroma style name and enabled state.
// If styleName is empty, defaults to "monokai". Logs a warning if the style name is unknown.
// It also changes regexp2.DefaultOptimizationOptions.MaxBacktrackingStackSize process-wide before
// Chroma compiles lexer rules.
func New(styleName string, enabled bool) *Highlighter {
	raiseBacktrackingCap()
	if styleName == "" {
		styleName = "monokai"
	}
	if styles.Get(styleName) == styles.Fallback && styleName != chromaFallbackStyle {
		log.Printf("[WARN] unknown chroma style %q, using monokai", styleName)
		styleName = "monokai"
	}
	return &Highlighter{styleName: styleName, enabled: enabled}
}

// SetStyle changes the Chroma style used for subsequent HighlightLines calls.
// Returns false if the style name is unknown.
func (h *Highlighter) SetStyle(styleName string) bool {
	if styles.Get(styleName) == styles.Fallback && styleName != chromaFallbackStyle {
		return false
	}
	h.styleName = styleName
	return true
}

// StyleName returns the current Chroma style name.
func (h *Highlighter) StyleName() string {
	return h.styleName
}

// IsValidStyle reports whether styleName is a known Chroma style.
func IsValidStyle(styleName string) bool {
	return styles.Get(styleName) != styles.Fallback || styleName == chromaFallbackStyle
}

// LoadStyles registers each *.xml Chroma style in dir under its file name without the extension.
// It returns one error per skipped file: unparsable, or named like a built-in or an earlier file.
// Must run before anything validates a style name.
func LoadStyles(dir string) []error {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return []error{fmt.Errorf("list styles in %s: %w", dir, err)}
	}
	var errs []error
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".xml")
		// .#name.xml is the dangling lock symlink emacs keeps while the style is being edited
		if e.IsDir() || name == e.Name() || name == "" || strings.HasPrefix(e.Name(), ".#") {
			continue
		}
		if err := registerStyleFile(filepath.Join(dir, e.Name()), name); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// registerStyleFile registers the style in path as name. chroma keys its registry by the XML's own
// name attribute and overwrites silently, so a copied built-in would replace the original.
func registerStyleFile(path, name string) error {
	if _, taken := styles.Registry[strings.ToLower(name)]; taken {
		return fmt.Errorf("skip style %s: name %q is already taken", path, name)
	}
	// stat before open: opening a fifo blocks until a writer connects, which would hang startup
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat style %s: %w", path, err)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("skip style %s: not a regular file", path)
	}
	f, err := os.Open(path) //nolint:gosec // path comes from the user's own styles dir
	if err != nil {
		return fmt.Errorf("open style %s: %w", path, err)
	}
	defer f.Close()
	style, err := chroma.NewXMLStyle(f)
	if err != nil {
		return fmt.Errorf("parse style %s: %w", path, err)
	}
	style.Name = name
	styles.Register(style)
	return nil
}

// HighlightLines takes a filename (for lexer detection) and a slice of diff.DiffLine,
// reconstructs the file content, tokenizes it with Chroma, and returns a parallel []string
// where each entry contains the ANSI-formatted (foreground-only) version of that line's content.
// returns nil if highlighting is disabled, no lexer matches the filename, or the lexer stops
// advancing on either the old or the new side.
func (h *Highlighter) HighlightLines(filename string, lines []diff.DiffLine) []string {
	if !h.enabled || len(lines) == 0 {
		return nil
	}

	lexer := lexers.Match(filename)
	if lexer == nil {
		return nil
	}
	guard := &stallGuard{Lexer: lexer}
	coalesced := chroma.Coalesce(guard)

	style := styles.Get(h.styleName)

	newContent, oldContent := h.reconstructFiles(lines)

	newHL := h.highlightFile(coalesced, style, newContent)
	oldHL := h.highlightFile(coalesced, style, oldContent)
	if guard.stalled {
		log.Printf("[WARN] %s lexer stopped advancing on %q, showing it without highlighting",
			lexer.Config().Name, filename)
		return nil
	}

	return h.mapHighlightedLines(lines, newHL, oldHL)
}

// reconstructFiles builds old and new file content from diff lines.
// new file = context + added lines, old file = context + removed lines.
func (h *Highlighter) reconstructFiles(lines []diff.DiffLine) (newFile, oldFile string) {
	var newB, oldB strings.Builder
	for _, dl := range lines {
		switch dl.ChangeType {
		case diff.ChangeAdd:
			newB.WriteString(dl.Content)
			newB.WriteByte('\n')
		case diff.ChangeRemove:
			oldB.WriteString(dl.Content)
			oldB.WriteByte('\n')
		case diff.ChangeDivider:
			// skip dividers
		default: // context
			newB.WriteString(dl.Content)
			newB.WriteByte('\n')
			oldB.WriteString(dl.Content)
			oldB.WriteByte('\n')
		}
	}
	return newB.String(), oldB.String()
}

// highlightFile tokenizes source code and returns per-line ANSI strings with foreground-only colors.
func (h *Highlighter) highlightFile(lexer chroma.Lexer, style *chroma.Style, source string) []string {
	if source == "" {
		return nil
	}

	iter, err := lexer.Tokenise(nil, source)
	if err != nil {
		log.Printf("[WARN] syntax highlighting tokenization failed: %v", err)
		return nil
	}

	var lines []string
	var cur strings.Builder

	for _, tok := range iter.Tokens() {
		// tokens may contain embedded newlines, split them
		parts := strings.Split(tok.Value, "\n")
		for i, part := range parts {
			if i > 0 {
				// newline boundary: flush current line
				lines = append(lines, cur.String())
				cur.Reset()
			}
			if part == "" {
				continue
			}
			writeTokenANSI(&cur, tok.Type, part, style)
		}
	}
	// flush last line
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}

	return lines
}

// writeTokenANSI writes a token value with foreground-only ANSI escape codes.
// uses specific attribute resets instead of full reset (\033[0m) to preserve
// any outer background color set by lipgloss.
func writeTokenANSI(b *strings.Builder, tokenType chroma.TokenType, value string, style *chroma.Style) {
	entry := style.Get(tokenType)
	hasFg, hasBold, hasItalic := false, false, false

	if entry.Colour.IsSet() { //nolint:misspell // chroma API uses British spelling
		r, g, bb := entry.Colour.Red(), entry.Colour.Green(), entry.Colour.Blue() //nolint:misspell // chroma API
		fmt.Fprintf(b, "\033[38;2;%d;%d;%dm", r, g, bb)
		hasFg = true
	}
	if entry.Bold == chroma.Yes {
		b.WriteString("\033[1m")
		hasBold = true
	}
	if entry.Italic == chroma.Yes {
		b.WriteString("\033[3m")
		hasItalic = true
	}

	b.WriteString(value)

	// reset only the attributes we set, preserving outer background
	if hasFg {
		b.WriteString("\033[39m") // reset foreground to default
	}
	if hasBold {
		b.WriteString("\033[22m") // reset bold
	}
	if hasItalic {
		b.WriteString("\033[23m") // reset italic
	}
}

// mapHighlightedLines maps highlighted old/new file lines back to the original diff line order.
func (h *Highlighter) mapHighlightedLines(lines []diff.DiffLine, newHL, oldHL []string) []string {
	result := make([]string, len(lines))
	var newIdx, oldIdx int

	for i, dl := range lines {
		switch dl.ChangeType {
		case diff.ChangeAdd:
			if newIdx < len(newHL) {
				result[i] = newHL[newIdx]
			}
			newIdx++
		case diff.ChangeRemove:
			if oldIdx < len(oldHL) {
				result[i] = oldHL[oldIdx]
			}
			oldIdx++
		case diff.ChangeDivider:
			// no highlighted content for dividers
		default: // context
			if newIdx < len(newHL) {
				result[i] = newHL[newIdx]
			}
			newIdx++
			oldIdx++
		}
	}
	return result
}
