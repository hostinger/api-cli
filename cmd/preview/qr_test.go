package preview

import (
	"context"
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/hostinger/hcdn-connector/pkg/connector"
	"github.com/hostinger/hcdn-connector/pkg/quickview"
	"github.com/skip2/go-qrcode"
)

// testShortURL is a short link as the connector passes it on, on an 8
// character host: its code is the smallest one.
const testShortURL = "https://p.h.test/ABCD1234"

// modules reads lines drawn by qrLines back into the grid of dark modules.
func modules(t *testing.T, lines []string, colored bool) [][]bool {
	t.Helper()
	var grid [][]bool
	for _, l := range lines {
		l = escapes.ReplaceAllString(l, "")
		top, bottom := []bool{}, []bool{}
		for _, r := range l {
			ti, bi := r == '█' || r == '▀', r == '█' || r == '▄'
			if !colored { // the blocks are the light modules
				ti, bi = !ti, !bi
			}
			top, bottom = append(top, ti), append(bottom, bi)
		}
		grid = append(grid, top, bottom)
	}
	return grid
}

// The code, a 2 module margin at the sides, 1 above and 2 below, in whole
// characters: no row of margin more than that, whatever the QR version.
func TestQRLinesDrawTheCode(t *testing.T) {
	for _, u := range []string{strings.ToUpper(testShortURL), "HTTPS://P.EXAMPLE.LINK/ABCD1234", testURL,
		"https://some-much-longer-generated-name-abcdef123456.hostingerpreview.dev"} {
		q, err := qrcode.New(u, qrcode.Low)
		if err != nil {
			t.Fatal(err)
		}
		q.DisableBorder = true
		bits := q.Bitmap()
		w, h := len(bits)+4, len(bits)+3
		for _, colored := range []bool{true, false} {
			lines, width, err := qrLines(u, colored)
			if err != nil {
				t.Fatal(err)
			}
			if width != w || 2*len(lines) != h {
				t.Fatalf("%s colored %v: %d lines %d wide, want %d modules high and %d wide",
					u, colored, len(lines), width, h, w)
			}
			grid := modules(t, lines, colored)
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					in := y >= 1 && y < h-2 && x >= 2 && x < w-2
					want := in && bits[y-1][x-2]
					if grid[y][x] != want {
						t.Fatalf("%s colored %v: module (%d,%d) dark %v, want %v", u, colored, x, y, grid[y][x], want)
					}
				}
			}
			if colored != strings.Contains(lines[0], qrColors) {
				t.Errorf("colored %v: line %q", colored, lines[0])
			}
		}
	}
}

// A short link on an 8 character host, uppercased, fits the smallest QR
// code: 21 modules a side, 12 lines with the margin. A longer host takes
// the next size.
func TestQRShortLinkIsVersion1(t *testing.T) {
	b := qrBlock("https://p.h.link/ABCD1234", true, 80, math.MaxInt)
	lines := strings.Split(strings.TrimSuffix(b, "\n\n"), "\n")
	code := lines[3:] // after the heading and the blank lines around it
	if len(code) != 12 || len([]rune(escapes.ReplaceAllString(code[0], ""))) != len(qrIndent)+qrSmallest {
		t.Errorf("QR code:\n%s", b)
	}
}

// qrSmallest is the width of the smallest QR code, 21 modules a side, with
// its margin.
const qrSmallest = 21 + 2*qrSide

// wide is a terminal wide enough for any short link's QR code.
func wide() int { return 80 }

// drawn is the QR code that shortLink prints, without styling: the code of
// the uppercased link, indented.
func drawn(t *testing.T) string {
	t.Helper()
	lines, _, err := qrLines(strings.ToUpper(testShortURL), false)
	if err != nil {
		t.Fatal(err)
	}
	return qrIndent + strings.Join(lines, "\n"+qrIndent) + "\n\n"
}

// The QR code follows the details, once, and the link itself is not printed.
func TestQRAfterTheDetails(t *testing.T) {
	p, out, _ := testPrinter(false)
	p.qrRoom = func() (int, int) { return wide(), math.MaxInt }
	p.ready(tunnel(connector.OwnerLink{}))
	p.shortLink(testShortURL)
	p.shortLink(testShortURL)
	s := out.String()
	if !strings.HasSuffix(s, "Press Ctrl+C to stop.\n\n  Scan to open the Preview on your phone:\n\n"+drawn(t)) ||
		strings.Count(s, "Scan to open") != 1 {
		t.Errorf("stdout:\n%s", s)
	}
	if strings.Contains(strings.ToLower(s), strings.ToLower(testShortURL)) {
		t.Errorf("short link printed as text:\n%s", s)
	}
}

// A code that would reach the terminal's last column is left out: some
// terminals wrap such a line and break the code up.
func TestQRLeftOutOfANarrowTerminal(t *testing.T) {
	_, width, err := qrLines(strings.ToUpper(testShortURL), true)
	if err != nil {
		t.Fatal(err)
	}
	for cols, want := range map[int]bool{width + 2: false, width + 3: true} {
		p, out, _ := testPrinter(false)
		p.qrRoom = func() (int, int) { return cols, math.MaxInt }
		p.ready(tunnel(connector.OwnerLink{}))
		p.shortLink(testShortURL)
		if got := strings.Contains(out.String(), drawn(t)); got != want {
			t.Errorf("%d columns: QR code %v, want %v", cols, got, want)
		}
	}
}

// A terminal too narrow for the heading still gets the code, without it.
func TestQRHeadingLeftOutWhereItWraps(t *testing.T) {
	cols := len(qrIndent) + len(qrHeading)
	for c, want := range map[int]bool{cols: false, cols + 1: true} {
		b := qrBlock(testShortURL, false, c, math.MaxInt)
		if !strings.HasSuffix(b, drawn(t)) || strings.Contains(b, qrHeading) != want {
			t.Errorf("%d columns: heading %v, want %v:\n%s", c, strings.Contains(b, qrHeading), want, b)
		}
	}
}

// leastRows is the fewest rows, up to 100, for which fits holds, or -1.
func leastRows(fits func(rows int) bool) int {
	for rows := 0; rows <= 100; rows++ {
		if fits(rows) {
			return rows
		}
	}
	return -1
}

// A room too short for the heading still gets the code, without it, and
// one too short for the code gets no QR block. The test link makes the
// smallest code, version 1, so no short link is asked for there either.
func TestQRShortRoom(t *testing.T) {
	code := leastRows(func(rows int) bool { return qrBlock(testShortURL, false, 80, rows) != "" })
	headed := leastRows(func(rows int) bool { return strings.Contains(qrBlock(testShortURL, false, 80, rows), qrHeading) })
	if code < 0 || headed != code+2 {
		t.Fatalf("the code takes %d rows, with its heading %d; want 2 more for the heading", code, headed)
	}
	for rows, want := range map[int]struct{ heading, code bool }{
		headed: {true, true}, headed - 1: {false, true}, code: {false, true}, code - 1: {false, false},
	} {
		b := qrBlock(testShortURL, false, 80, rows)
		if strings.Contains(b, qrHeading) != want.heading || (b != "") != want.code || strings.Count(b, "\n") > rows {
			t.Errorf("%d rows: block of %d rows, want heading %v and code %v:\n%s", rows, strings.Count(b, "\n"), want.heading, want.code, b)
		}
		if qrMayFit(80, rows) != want.code {
			t.Errorf("%d rows: qrMayFit %v, want %v", rows, qrMayFit(80, rows), want.code)
		}
	}
}

// withRoom makes the live view report 80 columns and the rows it points
// to, for the next execute.
func withRoom(t *testing.T, rows int) *int {
	t.Helper()
	old := viewRoom
	t.Cleanup(func() { viewRoom = old })
	viewRoom = func(*quickview.View) (int, int) { return 80, rows }
	return &rows
}

// withQR makes the next execute print QR codes to stdout, as at a terminal.
func withQR(t *testing.T) {
	t.Helper()
	old := newQR
	t.Cleanup(func() { newQR = old })
	newQR = func(io.Writer) func() int { return wide }
}

// readyWithShortLink is a connector that announces a reachable Preview and
// then passes its short link, when asked for one.
func readyWithShortLink(_ context.Context, o connector.QuickOptions) (bool, error) {
	o.OnReady(connector.QuickTunnel{URL: testURL, ExpiresAt: time.Now().Add(time.Hour), Reachable: true})
	if o.OnShortURL != nil {
		o.OnShortURL(testShortURL)
	}
	return false, nil
}

// The short link is asked for only by a person at a terminal.
func TestPreviewQR(t *testing.T) {
	cases := []struct {
		name   string
		person bool
		agent  string
		args   []string
		want   bool
	}{
		{"person", true, "", nil, true},
		{"--no-qr", true, "", []string{"--no-qr"}, false},
		{"--json", true, "", []string{"--json"}, false},
		{"no person", false, "", nil, false},
		{"agent", true, "1", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withQR(t)
			if c.person {
				asPerson(t)
			}
			t.Setenv("AI_AGENT", c.agent)
			t.Setenv("CLAUDECODE", "")
			stdout, stderr, code, o := execute(t, readyWithShortLink, nil, append([]string{"3000"}, c.args...)...)
			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			if asked := o != nil && o.OnShortURL != nil; asked != c.want {
				t.Errorf("short link asked for: %v, want %v", asked, c.want)
			}
			if got := strings.Contains(stdout, "Scan to open"); got != c.want {
				t.Errorf("QR code %v, want %v:\n%s", got, c.want, stdout)
			}
		})
	}
}

// Not at a terminal, no short link is asked for.
func TestPreviewQRNotATerminal(t *testing.T) {
	asPerson(t)
	t.Setenv("AI_AGENT", "")
	t.Setenv("CLAUDECODE", "")
	_, _, code, o := execute(t, readyWithShortLink, nil, "3000")
	if code != 0 || o == nil || o.OnShortURL != nil {
		t.Errorf("exit %d, short link asked for", code)
	}
}

// A terminal too narrow for the smallest QR code asks for no short link:
// the edge would claim one that is never shown. One just wide enough gets
// the code of a short link on an 8 character host.
func TestPreviewQRNarrowTerminal(t *testing.T) {
	fit := len(qrIndent) + qrSmallest + 1
	for cols, want := range map[int]bool{fit - 1: false, fit: true} {
		withQR(t)
		newQR = func(io.Writer) func() int { return func() int { return cols } }
		asPerson(t)
		t.Setenv("AI_AGENT", "")
		t.Setenv("CLAUDECODE", "")
		stdout, _, code, o := execute(t, readyWithShortLink, nil, "3000")
		asked, shown := o != nil && o.OnShortURL != nil, strings.Contains(stdout, drawn(t))
		if code != 0 || asked != want || shown != want {
			t.Errorf("%d columns: exit %d, short link asked for %v, QR code %v, want %v", cols, code, asked, shown, want)
		}
	}
}

// With the live view, the QR code prints above it, on stdout.
func TestPreviewViewQR(t *testing.T) {
	withView(t)
	withQR(t)
	withRoom(t, 40)
	stdout, stderr, code, _ := execute(t, readyWithShortLink, nil, "3000")
	screen := escapes.ReplaceAllString(stdout, "")
	if code != 0 || strings.Count(screen, "  Scan to open the Preview on your phone:") != 1 || strings.Contains(stderr, "Scan") {
		t.Errorf("exit %d stderr %q\nscreen:\n%s", code, stderr, screen)
	}
}

// Above the live view of an 80x24 terminal the QR code would scroll off the
// top, so no short link is asked for.
func TestPreviewViewQRTooShort(t *testing.T) {
	withView(t) // 80x24
	withQR(t)
	stdout, stderr, code, o := execute(t, readyWithShortLink, nil, "3000")
	if code != 0 || o == nil || o.OnShortURL != nil || strings.Contains(stdout, "Scan") {
		t.Errorf("exit %d stderr %q, short link asked for or QR code shown:\n%s", code, stderr, stdout)
	}
}

// A QR code that fitted up front but no longer fits once the link shows, as
// in a terminal made shorter, is left out.
func TestPreviewViewQRNoLongerFits(t *testing.T) {
	withView(t)
	withQR(t)
	room := withRoom(t, 40)
	shrink := func(_ context.Context, o connector.QuickOptions) (bool, error) {
		o.OnReady(connector.QuickTunnel{URL: testURL, ExpiresAt: time.Now().Add(time.Hour), Reachable: true})
		*room = 10
		if o.OnShortURL != nil {
			o.OnShortURL(testShortURL)
		}
		return false, nil
	}
	stdout, stderr, code, o := execute(t, shrink, nil, "3000")
	if code != 0 || o == nil || o.OnShortURL == nil || strings.Contains(stdout, "Scan") ||
		strings.ContainsAny(stdout, "▀▄") { // half blocks: only the QR code draws them
		t.Errorf("exit %d stderr %q, short link not asked for or QR code shown:\n%s", code, stderr, stdout)
	}
}

// Before the Preview is ready, the live view's room does not count the account
// line that comes with every short link, so asking for one needs a row
// more than the smallest QR code.
func TestPreviewViewQRAccountRow(t *testing.T) {
	fit := leastRows(func(rows int) bool { return qrMayFit(80, rows) })
	if fit < 0 {
		t.Fatal("no room of up to 100 rows fits the smallest QR code")
	}
	for rows, want := range map[int]bool{fit - 1 + accountRows: false, fit + accountRows: true} {
		withView(t)
		withQR(t)
		withRoom(t, rows)
		_, stderr, code, o := execute(t, readyWithShortLink, nil, "3000")
		if asked := o != nil && o.OnShortURL != nil; code != 0 || asked != want {
			t.Errorf("room of %d rows: exit %d stderr %q, short link asked for %v, want %v", rows, code, stderr, asked, want)
		}
	}
}
