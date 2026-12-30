package style

import (
	"fmt"
	"io"
	"math"
	"strings"
)

// Color is an ANSI escape sequence ready to write to a terminal stream.
// Zero value is an empty Color (no-op when written).
//
// Color has no methods. fmt verbs work on the underlying string value
// (since Color is a string type alias), and emptiness is checked with
// c != "". The style.Write(w, c) helper handles io.Writer cases that
// need a string() cast. If a specific call site later requires methods
// on Color, add them then — not speculatively.
type Color string

// theme-independent reset sequences.
const (
	ResetFg Color = "\033[39m"
	ResetBg Color = "\033[49m"
)

// cursorLineBlend is how far change backgrounds move toward the text color on the cursor row.
// it is small because the blend also takes contrast from syntax colors on the row being read.
const cursorLineBlend = 0.1

// AnsiFg returns an ANSI 24-bit foreground color escape for a #RRGGBB hex string.
// returns empty string for invalid input.
func AnsiFg(hex string) string { return ansiColor(hex, 38) }

// ansiColor returns an ANSI 24-bit color escape sequence for a hex color.
// code 38 = foreground, 48 = background. uses raw ANSI instead of lipgloss.Render
// to avoid full reset that breaks outer backgrounds.
// accepts hex with or without leading '#'. returns empty string for invalid input.
func ansiColor(hex string, code int) string {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return ""
	}
	for i := range 6 {
		c := hex[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return ""
		}
	}
	r := hexVal(hex[0])<<4 | hexVal(hex[1])
	g := hexVal(hex[2])<<4 | hexVal(hex[3])
	b := hexVal(hex[4])<<4 | hexVal(hex[5])
	return fmt.Sprintf("\033[%d;2;%d;%d;%dm", code, r, g, b)
}

// Write writes a Color value to w. returns the number of bytes written and any error.
// if c is empty, writes nothing and returns (0, nil).
func Write(w io.Writer, c Color) (int, error) {
	if c == "" {
		return 0, nil
	}
	n, err := io.WriteString(w, string(c))
	if err != nil {
		return n, fmt.Errorf("write color: %w", err)
	}
	return n, nil
}

// shiftLightness shifts a hex color's lightness toward 0.5 by the given amount.
// dark colors get lighter, light colors get darker. returns "#RRGGBB" format.
// returns the input unchanged if it's empty or unparseable.
func shiftLightness(hexColor string, amount float64) string {
	if hexColor == "" {
		return ""
	}
	r, g, b, ok := parseHexRGB(hexColor)
	if !ok {
		return hexColor
	}
	h, s, l := rgbToHSL(r, g, b)
	if l < 0.5 {
		l += amount // dark color → make lighter
	} else {
		l -= amount // light color → make darker
	}
	l = math.Max(0, math.Min(1, l))
	nr, ng, nb := hslToRGB(h, s, l)
	return fmt.Sprintf("#%02x%02x%02x", nr, ng, nb)
}

// blend moves bg toward fg by ratio (0-1). returns bg unchanged if either color is unparseable.
func blend(bg, fg string, ratio float64) string {
	r1, g1, b1, ok := parseHexRGB(bg)
	if !ok {
		return bg
	}
	r2, g2, b2, ok := parseHexRGB(fg)
	if !ok {
		return bg
	}
	mix := func(from, to uint8) uint8 {
		return uint8(math.Round(float64(from) + (float64(to)-float64(from))*ratio))
	}
	return fmt.Sprintf("#%02x%02x%02x", mix(r1, r2), mix(g1, g2), mix(b1, b2))
}

// parseHexRGB parses "#RRGGBB" into 0-255 components.
// returns ok=false if the string is not exactly 7 chars, missing the leading #,
// or contains any non-hex digits.
func parseHexRGB(hex string) (r, g, b uint8, ok bool) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, 0, 0, false
	}
	for i := 1; i < 7; i++ {
		c := hex[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return 0, 0, 0, false
		}
	}
	rv := hexVal(hex[1])<<4 | hexVal(hex[2])
	gv := hexVal(hex[3])<<4 | hexVal(hex[4])
	bv := hexVal(hex[5])<<4 | hexVal(hex[6])
	return rv, gv, bv, true
}

// hexVal converts a single hex digit character to its numeric value (0-15).
// returns 0 for invalid characters.
func hexVal(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0
	}
}

// rgbToHSL converts RGB (0-255) to HSL (h: 0-360, s/l: 0-1).
func rgbToHSL(r, g, b uint8) (h, s, l float64) {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255

	maxC := math.Max(rf, math.Max(gf, bf))
	minC := math.Min(rf, math.Min(gf, bf))
	l = (maxC + minC) / 2

	if maxC == minC {
		return 0, 0, l // achromatic
	}

	d := maxC - minC
	if l > 0.5 {
		s = d / (2 - maxC - minC)
	} else {
		s = d / (maxC + minC)
	}

	switch maxC {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	case bf:
		h = (rf-gf)/d + 4
	}
	h *= 60
	return h, s, l
}

// hslToRGB converts HSL (h: 0-360, s/l: 0-1) to RGB (0-255).
func hslToRGB(h, s, l float64) (r, g, b uint8) {
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return v, v, v
	}

	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q

	hNorm := h / 360
	rf := hueToRGB(p, q, hNorm+1.0/3)
	gf := hueToRGB(p, q, hNorm)
	bf := hueToRGB(p, q, hNorm-1.0/3)

	return uint8(math.Round(rf * 255)), uint8(math.Round(gf * 255)), uint8(math.Round(bf * 255))
}

// hueToRGB is a helper for HSL→RGB conversion.
func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	default:
		return p
	}
}
