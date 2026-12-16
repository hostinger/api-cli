package preview

import (
	"strings"

	"github.com/skip2/go-qrcode"
)

// The light margin around the code, in modules. The standard asks for 4;
// phone cameras read 2 well, and it saves terminal space. A code has an odd
// number of rows and a character holds two, so the margin above is 1 and
// the one below 2: the code then fills whole characters, with no half row
// of margin left over below it.
const (
	qrSide   = 2
	qrTop    = 1
	qrBottom = 2
)

// Black on white in the 256 colour palette, so the code reads the same on
// dark and light terminal themes; and the reset.
const (
	qrColors = "\x1b[38;5;16;48;5;231m"
	qrReset  = "\x1b[0m"
)

// qrIndent puts the code a little in from the terminal's edge.
const qrIndent = "  "

// qrFits reports whether a code width columns wide fits a terminal cols
// columns wide. A line that fills the last column makes some terminals wrap
// it, which breaks the code up.
func qrFits(width, cols int) bool { return len(qrIndent)+width < cols }

// qrMayFit reports whether cols columns and rows rows can hold the smallest
// QR code as qrBlock prints it. Where they can hold none, it is not worth
// asking for a short link.
func qrMayFit(cols, rows int) bool { return qrBlock(qrSmallestText, false, cols, rows) != "" }

// qrSmallestText is drawn as the smallest QR code, version 1.
const qrSmallestText = "1"

// qrHeading goes above the code, when the room is wide and tall enough for it.
const qrHeading = "Scan to open the Preview on your phone:"

// qrBlock is the QR code of a Preview's short link as printed: a blank line,
// a heading and a blank line, the code and a blank line, indented as the
// Preview's details are, or "" when it does not fit in cols columns and
// rows rows. The heading and its blank line are left out where the heading
// would wrap, or where the code fits only without them.
func qrBlock(shortURL string, colored bool, cols, rows int) string {
	// QR codes hold upper case letters, digits and a few symbols in fewer
	// modules. Uppercasing changes only the link's scheme and host, which
	// are case-insensitive: the connector passes only links whose code is
	// upper case letters and digits, and the CDN edge reads codes in either
	// case.
	lines, width, err := qrLines(strings.ToUpper(shortURL), colored)
	if err != nil || !qrFits(width, cols) {
		return ""
	}
	code := make([]string, 0, len(lines)+1)
	for _, l := range lines {
		code = append(code, qrIndent+l)
	}
	code = append(code, "")
	block := append([]string{""}, code...)
	if headed := append([]string{"", qrIndent + qrHeading, ""}, code...); qrFits(len(qrHeading), cols) && len(headed) <= rows {
		block = headed
	}
	if len(block) > rows {
		return ""
	}
	return strings.Join(block, "\n") + "\n"
}

// qrLines draws text as a QR code for a terminal, and returns its width in
// columns. Half blocks put two modules in each character, so the code is
// about as tall as it is wide on screen. colored paints it black on white.
// Without colour the light modules are the blocks, in the terminal's own
// text colour: that reads on a dark theme, the usual one for terminals, and
// is inverted on a light one.
func qrLines(text string, colored bool) ([]string, int, error) {
	q, err := qrcode.New(text, qrcode.Low)
	if err != nil {
		return nil, 0, err
	}
	q.DisableBorder = true
	bits := q.Bitmap()
	w, h := len(bits)+2*qrSide, len(bits)+qrTop+qrBottom
	dark := func(x, y int) bool {
		x, y = x-qrSide, y-qrTop
		return y >= 0 && y < len(bits) && x >= 0 && x < len(bits) && bits[y][x]
	}
	// A block is drawn where the module is ink: dark on the colored code,
	// light on the plain one.
	ink := dark
	if !colored {
		ink = func(x, y int) bool { return !dark(x, y) }
	}
	var lines []string
	for y := 0; y < h; y += 2 {
		var b strings.Builder
		if colored {
			b.WriteString(qrColors)
		}
		for x := 0; x < w; x++ {
			top, bottom := ink(x, y), ink(x, y+1)
			switch {
			case top && bottom:
				b.WriteString("█")
			case top:
				b.WriteString("▀")
			case bottom:
				b.WriteString("▄")
			default:
				b.WriteString(" ")
			}
		}
		if colored {
			b.WriteString(qrReset)
		}
		lines = append(lines, b.String())
	}
	return lines, w, nil
}
