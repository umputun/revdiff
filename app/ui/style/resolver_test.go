package style

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"

	"github.com/umputun/revdiff/app/diff"
)

// fullColorsForTesting has every field populated — exercises the primary resolution path.
var fullColorsForTesting = Colors{
	Accent: "#5f87ff", Muted: "#6c6c6c", Normal: "#d0d0d0", Annotation: "#ffd700",
	SelectedFg: "#ffffaf", SelectedBg: "#303030",
	AddFg: "#87d787", AddBg: "#022800", RemoveFg: "#ff8787", RemoveBg: "#3D0100",
	ModifyFg: "#f5c542", ModifyBg: "#3D2E00",
	CursorFg: "#000000", CursorBg: "#3a3a3a",
	WordAddBg: "#045e04", WordRemoveBg: "#5e0404",
	TreeBg: "#111111", DiffBg: "#222222",
	StatusFg: "#cccccc", StatusBg: "#333333",
	SearchFg: "#1a1a1a", SearchBg: "#d7d700",
	Border: "#585858",
}

// sparseColorsForTesting omits optional fields — exercises fallback resolution paths.
var sparseColorsForTesting = Colors{
	Accent: "#5f87ff", Muted: "#6c6c6c", Normal: "#d0d0d0", Annotation: "#ffd700",
	SelectedFg: "#ffffaf", SelectedBg: "#303030",
	AddFg: "#87d787", AddBg: "#022800", RemoveFg: "#ff8787", RemoveBg: "#3D0100",
	Border: "#585858",
}

func TestNewResolver(t *testing.T) {
	r := NewResolver(fullColorsForTesting)
	assert.NotNil(t, r.styles, "styles map should be initialized")
	assert.NotEmpty(t, r.colors.Accent, "colors should be stored")
}

func TestPlainResolver(t *testing.T) {
	r := PlainResolver()
	assert.NotNil(t, r.styles, "styles map should be initialized")
	assert.Empty(t, r.colors.Accent, "colors should be empty for plain resolver")
}

func TestResolver_Color(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name string
		key  ColorKey
		want bool // true if non-empty expected
	}{
		{"accent fg", ColorKeyAccentFg, true},
		{"muted fg", ColorKeyMutedFg, true},
		{"annotation fg", ColorKeyAnnotationFg, true},
		{"status fg", ColorKeyStatusFg, true},
		{"diff pane bg", ColorKeyDiffPaneBg, true},
		{"add line bg", ColorKeyAddLineBg, true},
		{"remove line bg", ColorKeyRemoveLineBg, true},
		{"word add bg", ColorKeyWordAddBg, true},
		{"word remove bg", ColorKeyWordRemoveBg, true},
		{"search bg", ColorKeySearchBg, true},
		{"unknown", ColorKeyUnknown, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.Color(tt.key)
			if tt.want {
				assert.NotEmpty(t, string(got), "expected non-empty color for %s", tt.key)
				assert.Contains(t, string(got), "\033[", "expected ANSI sequence for %s", tt.key)
			} else {
				assert.Empty(t, string(got), "expected empty color for %s", tt.key)
			}
		})
	}
}

func TestResolver_Color_coversAllKeys(t *testing.T) {
	for _, fixture := range []struct {
		name string
		c    Colors
	}{
		{"full", fullColorsForTesting},
		{"sparse", sparseColorsForTesting},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			r := NewResolver(fixture.c)
			for _, k := range ColorKeyValues {
				if k == ColorKeyUnknown {
					continue
				}
				// no panic = switch handles every key
				_ = r.Color(k)
			}
		})
	}
}

func TestResolver_Color_StatusFgFallback(t *testing.T) {
	r := NewResolver(sparseColorsForTesting)
	got := r.Color(ColorKeyStatusFg)
	assert.NotEmpty(t, string(got), "StatusFg with empty StatusFg field should fall back to Muted")
	assert.Equal(t, r.Color(ColorKeyMutedFg), got, "StatusFg fallback should equal MutedFg")
}

func TestResolver_Color_PlainResolver(t *testing.T) {
	r := PlainResolver()
	// plain resolver has no colors, all keys should return empty
	for _, k := range ColorKeyValues {
		got := r.Color(k)
		assert.Empty(t, string(got), "plain resolver should return empty for %s", k)
	}
}

func TestResolver_Style(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name string
		key  StyleKey
	}{
		{"line add", StyleKeyLineAdd},
		{"line remove", StyleKeyLineRemove},
		{"line context", StyleKeyLineContext},
		{"line modify", StyleKeyLineModify},
		{"line add highlight", StyleKeyLineAddHighlight},
		{"line remove highlight", StyleKeyLineRemoveHighlight},
		{"line context highlight", StyleKeyLineContextHighlight},
		{"line modify highlight", StyleKeyLineModifyHighlight},
		{"line number", StyleKeyLineNumber},
		{"tree pane", StyleKeyTreePane},
		{"tree pane active", StyleKeyTreePaneActive},
		{"diff pane", StyleKeyDiffPane},
		{"diff pane active", StyleKeyDiffPaneActive},
		{"dir entry", StyleKeyDirEntry},
		{"file entry", StyleKeyFileEntry},
		{"file selected", StyleKeyFileSelected},
		{"annotation mark", StyleKeyAnnotationMark},
		{"reviewed mark", StyleKeyReviewedMark},
		{"status added", StyleKeyStatusAdded},
		{"status deleted", StyleKeyStatusDeleted},
		{"status untracked", StyleKeyStatusUntracked},
		{"status default", StyleKeyStatusDefault},
		{"status bar", StyleKeyStatusBar},
		{"search match", StyleKeySearchMatch},
		{"annot input text", StyleKeyAnnotInputText},
		{"annot input placeholder", StyleKeyAnnotInputPlaceholder},
		{"annot input cursor", StyleKeyAnnotInputCursor},
		{"annot list border", StyleKeyAnnotListBorder},
		{"help box", StyleKeyHelpBox},
		{"theme select box", StyleKeyThemeSelectBox},
		{"theme select box focused", StyleKeyThemeSelectBoxFocused},
		{"file picker box", StyleKeyFilePickerBox},
		{"info box", StyleKeyInfoBox},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// should not panic and should return a usable style
			got := r.Style(tt.key)
			_ = got.Render("test") // verify style is functional
		})
	}
}

func TestResolver_AnnotationInputStyles(t *testing.T) {
	// pins issue #343: input text resolved to Normal, making it byte-identical to a context line
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name string
		key  StyleKey
		fg   string
	}{
		{"text uses annotation fg", StyleKeyAnnotInputText, fullColorsForTesting.Annotation},
		{"cursor follows text", StyleKeyAnnotInputCursor, fullColorsForTesting.Annotation},
		{"placeholder stays muted", StyleKeyAnnotInputPlaceholder, fullColorsForTesting.Muted},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.Style(tt.key)
			assert.Equal(t, lipgloss.Color(tt.fg), got.GetForeground())
			assert.Equal(t, lipgloss.Color(fullColorsForTesting.DiffBg), got.GetBackground())
		})
	}

	t.Run("text is not the context line color", func(t *testing.T) {
		input := r.Style(StyleKeyAnnotInputText)
		context := r.Style(StyleKeyLineContext)
		assert.NotEqual(t, context.GetForeground(), input.GetForeground())
	})

	t.Run("text carries no italic", func(t *testing.T) {
		assert.False(t, r.Style(StyleKeyAnnotInputText).GetItalic(),
			"italic is what distinguishes a saved annotation from the live input")
	})

	t.Run("no background without diff bg", func(t *testing.T) {
		sparse := NewResolver(sparseColorsForTesting)
		got := sparse.Style(StyleKeyAnnotInputText)
		assert.Equal(t, lipgloss.Color(sparseColorsForTesting.Annotation), got.GetForeground())
		assert.Empty(t, got.GetBackground())
	})
}

func TestResolver_Style_coversAllKeys(t *testing.T) {
	for _, fixture := range []struct {
		name string
		c    Colors
	}{
		{"full", fullColorsForTesting},
		{"sparse", sparseColorsForTesting},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			r := NewResolver(fixture.c)
			for _, k := range StyleKeyValues {
				if k == StyleKeyUnknown {
					continue
				}
				// exhaustiveness check: no panic for any defined key.
				// lipgloss.Style is a struct value type so NotNil would be tautological.
				_ = r.Style(k)
			}
		})
	}
}

func TestResolver_Style_unknownReturnsEmpty(t *testing.T) {
	r := NewResolver(fullColorsForTesting)
	got := r.Style(StyleKeyUnknown)
	// should return an empty/default style, not panic
	_ = got.Render("test")
}

func TestResolver_LineBg(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name   string
		change diff.ChangeType
		want   bool // true if non-empty expected
	}{
		{"add", diff.ChangeAdd, true},
		{"remove", diff.ChangeRemove, true},
		{"context", diff.ChangeContext, false},
		{"divider", diff.ChangeDivider, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.LineBg(tt.change)
			if tt.want {
				assert.NotEmpty(t, string(got), "expected non-empty LineBg for %s", tt.change)
				assert.Contains(t, string(got), "\033[48;2;", "expected ANSI bg sequence")
			} else {
				assert.Empty(t, string(got), "expected empty LineBg for %s", tt.change)
			}
		})
	}
}

func TestResolver_LineFg(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name   string
		change diff.ChangeType
		want   bool // true if non-empty expected
	}{
		{"add", diff.ChangeAdd, true},
		{"remove", diff.ChangeRemove, true},
		{"context", diff.ChangeContext, false},
		{"divider", diff.ChangeDivider, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.LineFg(tt.change)
			if tt.want {
				assert.NotEmpty(t, string(got), "expected non-empty LineFg for %s", tt.change)
				assert.Contains(t, string(got), "\033[38;2;", "expected ANSI fg sequence")
			} else {
				assert.Empty(t, string(got), "expected empty LineFg for %s", tt.change)
			}
		})
	}
}

func TestResolver_LineStyle(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name        string
		change      diff.ChangeType
		highlighted bool
		wantKey     StyleKey
	}{
		{"add plain", diff.ChangeAdd, false, StyleKeyLineAdd},
		{"add highlighted", diff.ChangeAdd, true, StyleKeyLineAddHighlight},
		{"remove plain", diff.ChangeRemove, false, StyleKeyLineRemove},
		{"remove highlighted", diff.ChangeRemove, true, StyleKeyLineRemoveHighlight},
		{"context plain", diff.ChangeContext, false, StyleKeyLineContext},
		{"context highlighted", diff.ChangeContext, true, StyleKeyLineContextHighlight},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.LineStyle(tt.change, tt.highlighted)
			expected := r.Style(tt.wantKey)
			// compare rendered output to verify they produce the same style
			assert.Equal(t, expected.Render("x"), got.Render("x"))
		})
	}
}

func TestResolver_WordDiffBg(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	tests := []struct {
		name   string
		change diff.ChangeType
		want   bool
	}{
		{"add", diff.ChangeAdd, true},
		{"remove", diff.ChangeRemove, true},
		{"context", diff.ChangeContext, false},
		{"divider", diff.ChangeDivider, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.WordDiffBg(tt.change)
			if tt.want {
				assert.NotEmpty(t, string(got))
				assert.Contains(t, string(got), "\033[48;2;")
			} else {
				assert.Empty(t, string(got))
			}
		})
	}
}

func TestResolver_IndicatorBg(t *testing.T) {
	r := NewResolver(fullColorsForTesting)

	t.Run("add line uses add bg", func(t *testing.T) {
		got := r.IndicatorBg(diff.ChangeAdd)
		assert.Equal(t, r.LineBg(diff.ChangeAdd), got)
	})

	t.Run("remove line uses remove bg", func(t *testing.T) {
		got := r.IndicatorBg(diff.ChangeRemove)
		assert.Equal(t, r.LineBg(diff.ChangeRemove), got)
	})

	t.Run("context falls back to diff pane bg", func(t *testing.T) {
		got := r.IndicatorBg(diff.ChangeContext)
		assert.NotEmpty(t, string(got), "context indicator should fall back to DiffBg")
		assert.Equal(t, r.Color(ColorKeyDiffPaneBg), got)
	})

	t.Run("divider falls back to diff pane bg", func(t *testing.T) {
		got := r.IndicatorBg(diff.ChangeDivider)
		assert.Equal(t, r.Color(ColorKeyDiffPaneBg), got)
	})
}

func TestResolver_IndicatorBg_noDiffBg(t *testing.T) {
	// when DiffBg is empty, context indicator should return empty
	c := sparseColorsForTesting
	c.DiffBg = ""
	r := NewResolver(c)

	got := r.IndicatorBg(diff.ChangeContext)
	assert.Empty(t, string(got), "indicator bg with no DiffBg should be empty for context")
}

func TestPlainResolver_Style(t *testing.T) {
	r := PlainResolver()

	// plain resolver should have styles with borders but no colors
	t.Run("tree pane has border", func(t *testing.T) {
		s := r.Style(StyleKeyTreePane)
		rendered := s.Render("test")
		assert.NotEqual(t, "test", rendered, "tree pane should have border decoration")
	})

	t.Run("file selected configured", func(t *testing.T) {
		s := r.Style(StyleKeyFileSelected)
		assert.True(t, s.GetReverse(), "file selected should use reverse")
	})

	t.Run("search match configured", func(t *testing.T) {
		s := r.Style(StyleKeySearchMatch)
		assert.True(t, s.GetReverse(), "search match should use reverse")
	})
}

func TestPlainResolver_LineBg(t *testing.T) {
	r := PlainResolver()
	// plain resolver has no colors, LineBg should return empty
	assert.Empty(t, string(r.LineBg(diff.ChangeAdd)))
	assert.Empty(t, string(r.LineBg(diff.ChangeRemove)))
	assert.Empty(t, string(r.LineBg(diff.ChangeContext)))
}

func TestPlainResolver_WordDiffBg(t *testing.T) {
	r := PlainResolver()
	assert.Empty(t, string(r.WordDiffBg(diff.ChangeAdd)))
	assert.Empty(t, string(r.WordDiffBg(diff.ChangeRemove)))
}

func TestResolver_StyleKeyInfoBox(t *testing.T) {
	t.Run("full colors draws border and background", func(t *testing.T) {
		r := NewResolver(fullColorsForTesting)
		s := r.Style(StyleKeyInfoBox)
		rendered := s.Render("x")
		// border decoration or background should make the output differ from input
		assert.NotEqual(t, "x", rendered, "info box should render with border/background")
		// diff bg is set, so background escape should be present
		assert.Contains(t, rendered, "\x1b[", "styled output should contain ANSI escapes")
	})

	t.Run("sparse colors still render border", func(t *testing.T) {
		r := NewResolver(sparseColorsForTesting)
		s := r.Style(StyleKeyInfoBox)
		rendered := s.Render("x")
		assert.NotEqual(t, "x", rendered, "info box should render border even without DiffBg")
	})

	t.Run("plain resolver preserves border", func(t *testing.T) {
		r := PlainResolver()
		s := r.Style(StyleKeyInfoBox)
		rendered := s.Render("x")
		assert.NotEqual(t, "x", rendered, "plain info box should still have border decoration")
	})
}

func TestResolver_CursorLine(t *testing.T) {
	c := fullColorsForTesting
	c.CursorLineBg = "#3c3836"
	r := NewResolver(c)
	row := r.CursorLine()

	t.Run("unchanged line gets the cursor line background", func(t *testing.T) {
		want := ansiColor("#3c3836", 48)
		assert.Equal(t, want, string(row.LineBg(diff.ChangeContext)))
		assert.Equal(t, want, string(row.IndicatorBg(diff.ChangeContext)))
		assert.Equal(t, lipgloss.Color("#3c3836"), row.LineStyle(diff.ChangeContext, false).GetBackground())
		assert.Equal(t, lipgloss.Color("#3c3836"), row.LineStyle(diff.ChangeContext, true).GetBackground())
	})

	t.Run("change backgrounds move toward the text color", func(t *testing.T) {
		bg := func(hex string) string { return ansiColor(blend(hex, c.Normal, cursorLineBlend), 48) }
		assert.Equal(t, bg(c.AddBg), string(row.LineBg(diff.ChangeAdd)))
		assert.Equal(t, bg(c.RemoveBg), string(row.LineBg(diff.ChangeRemove)))
		assert.Equal(t, bg(c.ModifyBg), string(row.Color(ColorKeyModifyLineBg)))
		assert.Equal(t, bg(c.WordAddBg), string(row.WordDiffBg(diff.ChangeAdd)))
		assert.Equal(t, bg(c.WordRemoveBg), string(row.WordDiffBg(diff.ChangeRemove)))
		assert.NotEqual(t, r.LineBg(diff.ChangeAdd), row.LineBg(diff.ChangeAdd))
	})

	t.Run("gutters, dividers, pane and search keep their colors", func(t *testing.T) {
		assert.Equal(t, r.Style(StyleKeyLineNumber).GetBackground(), row.Style(StyleKeyLineNumber).GetBackground())
		assert.Empty(t, string(row.LineBg(diff.ChangeDivider)))
		assert.Equal(t, r.Color(ColorKeyDiffPaneBg), row.Color(ColorKeyDiffPaneBg))
		assert.Equal(t, r.Color(ColorKeySearchBg), row.Color(ColorKeySearchBg))
	})

	t.Run("base resolver is not affected", func(t *testing.T) {
		base := NewResolver(fullColorsForTesting)
		assert.Empty(t, string(r.LineBg(diff.ChangeContext)))
		assert.Equal(t, base.LineBg(diff.ChangeAdd), r.LineBg(diff.ChangeAdd))
		assert.Equal(t, base.Style(StyleKeyLineContext), r.Style(StyleKeyLineContext))
	})

	t.Run("derived word-diff background is blended, not derived again", func(t *testing.T) {
		sc := sparseColorsForTesting
		sc.CursorLineBg = "3c3836"
		want := blend(shiftLightness(sc.AddBg, 0.08), sc.Normal, cursorLineBlend)
		assert.Equal(t, ansiColor(want, 48), string(NewResolver(sc).CursorLine().WordDiffBg(diff.ChangeAdd)))
	})

	t.Run("changed lines without a background get the cursor line color", func(t *testing.T) {
		ec := fullColorsForTesting
		ec.CursorLineBg = "#3c3836"
		ec.AddBg, ec.RemoveBg, ec.ModifyBg, ec.WordAddBg = "", "", "", ""
		empty := NewResolver(ec).CursorLine()
		want := ansiColor("#3c3836", 48)
		assert.Equal(t, want, string(empty.LineBg(diff.ChangeAdd)))
		assert.Equal(t, want, string(empty.LineBg(diff.ChangeRemove)))
		assert.Equal(t, want, string(empty.Color(ColorKeyModifyLineBg)))
		assert.Equal(t, lipgloss.Color("#3c3836"), empty.LineStyle(diff.ChangeAdd, true).GetBackground())
		assert.Empty(t, string(empty.WordDiffBg(diff.ChangeAdd)))
	})

	t.Run("unset color and plain resolver return the resolver itself", func(t *testing.T) {
		base := NewResolver(fullColorsForTesting)
		assert.Equal(t, base, base.CursorLine())
		assert.Equal(t, PlainResolver(), PlainResolver().CursorLine())
	})
}
