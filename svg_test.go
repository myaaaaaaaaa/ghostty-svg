package main

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image/color"
	"image/png"
	"strings"
	"testing"

	vtwasm "github.com/myaaaaaaaaa/ghostty-svg/vt-wasm"
)

func TestRunProducesValidSVG(t *testing.T) {
	input := "Hello! <&>\r\n\x1b[1;3;4;38;2;100;200;255;48;5;235mBold\x1b[0m\r\n╭─╮ ╔═╗ █▄▀\r\n🚀 a\u0301"
	var out, errBuf bytes.Buffer
	if err := run([]string{"-size", "20x4", "-cell", "10x20", "-font-family", "monospace", "-font-size", "16"}, strings.NewReader(input), &out, &errBuf); err != nil {
		t.Fatalf("run failed: %v (stderr: %s)", err, errBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}

	svg := out.String()
	// Ensure output parses as well-formed XML.
	var doc struct{}
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("invalid SVG XML: %v\n%s", err, svg)
	}

	for _, want := range []string{
		`width="200" height="80" viewBox="0 0 200 80"`,
		`<g shape-rendering="crispEdges">`,
		`font-family="monospace" font-size="16" text-anchor="middle"`,
		`&lt;`, `&amp;`, `&gt;`,
		`font-weight="bold"`,
		`font-style="italic"`,
		`fill="#64c8ff"`,
		`fill="#262626"`,
		`🚀`,
		"a\u0301",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing expected fragment %q", want)
		}
	}
}

func TestBlockAndBoxCoverage(t *testing.T) {
	// Every codepoint in U+2580..U+259F should emit a vector element.
	for cp := rune(0x2580); cp <= 0x259f; cp++ {
		el, ok := renderBlockElement(cp, 10, 20, 10, 20, "#ffffff", "")
		if !ok || el == "" {
			t.Errorf("block element U+%04X not handled", cp)
		}
	}
	// Every codepoint in U+2500..U+257F should emit at least one vector element.
	for cp := rune(0x2500); cp <= 0x257f; cp++ {
		els, ok := renderBoxDrawing(cp, 10, 20, 10, 20, "#ffffff", "")
		if !ok || len(els) == 0 {
			t.Errorf("box drawing U+%04X not handled", cp)
		}
	}
}

func TestCellBoundariesAreIntegers(t *testing.T) {
	cells := map[vtwasm.Coord]vtwasm.Cell{
		{X: 0, Y: 0}: {String: "A", FgRGB: 0xffffff, BgRGB: 0x112233},
		{X: 1, Y: 0}: {String: "B", FgRGB: 0xffffff, BgRGB: 0x112233},
		{X: 2, Y: 0}: {String: "█", FgRGB: 0x00ff00, BgRGB: 0x000000},
		{X: 3, Y: 0}: {String: "C", FgRGB: 0xffffff, BgRGB: 0x000000},
	}
	svg := buildSVG(cells, svgConfig{cols: 4, rows: 1, cellW: 9, cellH: 17, fontFamily: "monospace", fontSize: 13})
	for _, want := range []string{
		`width="36" height="17" viewBox="0 0 36 17"`,
		`<rect x="0" y="0" width="18" height="17" fill="#112233"/>`,
		`<rect x="18" y="0" width="9" height="17" fill="#00ff00"/>`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("expected integer cell boundary rect %q in:\n%s", want, svg)
		}
	}
}

func TestOptInlinePNGBackground(t *testing.T) {
	cells := map[vtwasm.Coord]vtwasm.Cell{
		{X: 0, Y: 0}: {String: "A", FgRGB: 0xaa0000, BgRGB: 0x112233},
		{X: 1, Y: 0}: {String: "B", FgRGB: 0x445566, BgRGB: 0x000000, Flags: flagInverse},
		{X: 0, Y: 1}: {String: " ", FgRGB: 0xffffff, BgRGB: 0x778899},
		// (1,1) intentionally omitted: should fall back to most frequent bg.
	}
	svg := buildSVG(cells, svgConfig{cols: 2, rows: 2, cellW: 10, cellH: 20, fontFamily: "monospace", fontSize: 16, opt: true})

	var doc struct {
		Image struct {
			Width          string `xml:"width,attr"`
			Height         string `xml:"height,attr"`
			ImageRendering string `xml:"image-rendering,attr"`
			PreserveAspect string `xml:"preserveAspectRatio,attr"`
			Href           string `xml:"href,attr"`
		} `xml:"image"`
		Groups []struct {
			Rects []struct{} `xml:"rect"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("invalid SVG XML: %v\n%s", err, svg)
	}
	if doc.Image.Width != "20" || doc.Image.Height != "40" {
		t.Errorf("unexpected image dimensions: %sx%s", doc.Image.Width, doc.Image.Height)
	}
	if doc.Image.ImageRendering != "pixelated" {
		t.Errorf("expected image-rendering=pixelated, got %q", doc.Image.ImageRendering)
	}
	if doc.Image.PreserveAspect != "none" {
		t.Errorf("expected preserveAspectRatio=none, got %q", doc.Image.PreserveAspect)
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(doc.Image.Href, prefix) {
		t.Fatalf("expected inline PNG data URI, got %q", doc.Image.Href)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(doc.Image.Href, prefix))
	if err != nil {
		t.Fatalf("decode base64 PNG: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := img.Bounds().Size(); got.X != 2 || got.Y != 2 {
		t.Fatalf("expected 2x2 PNG, got %v", got)
	}
	// Tie-break in mostFrequentBG picks lowest RGB (0x112233).
	wantPixels := map[[2]int]color.NRGBA{
		{0, 0}: {0x11, 0x22, 0x33, 0xff},
		{1, 0}: {0x44, 0x55, 0x66, 0xff}, // inverted fg->bg
		{0, 1}: {0x77, 0x88, 0x99, 0xff},
		{1, 1}: {0x11, 0x22, 0x33, 0xff}, // missing -> baseBG
	}
	for pt, want := range wantPixels {
		got := color.NRGBAModel.Convert(img.At(pt[0], pt[1])).(color.NRGBA)
		if got != want {
			t.Errorf("pixel (%d,%d) = %v, want %v", pt[0], pt[1], got, want)
		}
	}
	// Ensure no background <rect> elements were emitted.
	for _, g := range doc.Groups {
		if len(g.Rects) != 0 {
			t.Errorf("expected zero <rect> elements when -opt is true, got %d", len(g.Rects))
		}
	}
}

func TestDimsValidation(t *testing.T) {
	var d dims
	if err := d.Set("80x24"); err != nil || d.w != 80 || d.h != 24 {
		t.Fatalf("unexpected result for 80x24: %v, %+v", err, d)
	}
	for _, bad := range []string{"", "80", "0x24", "80x-1", "axb"} {
		if err := d.Set(bad); err == nil {
			t.Errorf("expected error for invalid dims %q", bad)
		}
	}
}

func TestBoxDrawingRectsWithinCell(t *testing.T) {
	const x, y, cw, ch = 230.0, 60.0, 10.0, 20.0
	for cp := rune(0x2500); cp <= 0x257f; cp++ {
		els, ok := renderBoxDrawing(cp, x, y, cw, ch, "#ffffff", "")
		if !ok {
			t.Errorf("U+%04X not handled", cp)
			continue
		}
		for _, el := range els {
			if !strings.HasPrefix(el, "<rect ") {
				continue
			}
			var r struct {
				X float64 `xml:"x,attr"`
				Y float64 `xml:"y,attr"`
				W float64 `xml:"width,attr"`
				H float64 `xml:"height,attr"`
			}
			if err := xml.Unmarshal([]byte(el), &r); err != nil {
				t.Fatalf("U+%04X invalid rect %q: %v", cp, el, err)
			}
			if r.W <= 0 || r.H <= 0 {
				t.Errorf("U+%04X non-positive rect size: %s", cp, el)
			}
			if r.X < x-1e-6 || r.Y < y-1e-6 || r.X+r.W > x+cw+1e-6 || r.Y+r.H > y+ch+1e-6 {
				t.Errorf("U+%04X rect escapes cell [%g,%g]x[%g,%g]: %s", cp, x, x+cw, y, y+ch, el)
			}
		}
	}
}

func TestWideSpacerSkipsDecorations(t *testing.T) {
	ulFlags := (ulSingle << underlineShift) | flagStrikethrough | flagOverline
	cells := map[vtwasm.Coord]vtwasm.Cell{
		{X: 0, Y: 0}: {String: "漢", FgRGB: 0xffffff, BgRGB: 0x000000, Flags: ulFlags, Wide: wideWide, UlRGB: -1},
		{X: 1, Y: 0}: {String: "", FgRGB: 0xffffff, BgRGB: 0x000000, Flags: ulFlags, Wide: wideSpacerTail, UlRGB: -1},
		{X: 2, Y: 0}: {String: "", FgRGB: 0xffffff, BgRGB: 0x000000, Flags: ulFlags, Wide: wideSpacerHead, UlRGB: -1},
	}
	svg := buildSVG(cells, svgConfig{cols: 3, rows: 1, cellW: 10, cellH: 20, fontFamily: "monospace", fontSize: 16})
	var doc struct {
		Groups []struct {
			Rects []struct {
				W float64 `xml:"width,attr"`
			} `xml:"rect"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("invalid SVG XML: %v", err)
	}
	// Group 0 is backgrounds; group 1 is decorations (since no block/box glyphs).
	if len(doc.Groups) < 2 {
		t.Fatalf("expected decoration group in SVG:\n%s", svg)
	}
	decos := doc.Groups[1].Rects
	if len(decos) != 3 {
		t.Fatalf("got %d decoration rects, want 3 (only from wideWide cell):\n%s", len(decos), svg)
	}
	for i, r := range decos {
		if r.W != 20 {
			t.Errorf("decoration %d width = %g, want 20", i, r.W)
		}
	}
}

func TestCurlyUnderlineWithinCellAndSymmetric(t *testing.T) {
	els := renderDecorations(0, 40, 10, 20, ulCurly, "#ff0000", "#ff0000", 0, "")
	if len(els) != 1 {
		t.Fatalf("expected 1 curly path, got %d", len(els))
	}
	want := `M0,56.75Q2.5,54.75,5,56.75Q7.5,58.75,10,56.75V58Q7.5,60,5,58Q2.5,56,0,58Z`
	if !strings.Contains(els[0], want) {
		t.Errorf("unexpected curly path:\n got: %s\nwant fragment: %s", els[0], want)
	}
}

func TestIsXMLTextRune(t *testing.T) {
	for _, r := range []rune{0x00, 0x1f, 0x7f, 0x80, 0x9f, 0xd800, 0xdfff, 0xfdd0, 0xfdef, 0xfffe, 0xffff, 0x1fffe, 0x10ffff} {
		if isXMLTextRune(r) {
			t.Errorf("isXMLTextRune(U+%04X) = true, want false", r)
		}
	}
	for _, r := range []rune{' ', 'A', '~', 0x00a0, 0xfffd, '漢', '🚀'} {
		if !isXMLTextRune(r) {
			t.Errorf("isXMLTextRune(U+%04X) = false, want true", r)
		}
	}
}

func TestQuadrantTruthTables(t *testing.T) {
	if got := renderQuadrants(0, 0, 0, 10, 20, "#fff", ""); got != "" {
		t.Fatalf("mask 0 = %q, want empty string", got)
	}
	for mask := uint8(1); mask <= 0xf; mask++ {
		raw := renderQuadrants(mask, 10, 20, 10, 20, "#abcdef", "")
		var g struct {
			Rects []struct{} `xml:"rect"`
			Paths []struct{} `xml:"path"`
		}
		if err := xml.Unmarshal([]byte("<g>"+raw+"</g>"), &g); err != nil {
			t.Fatalf("mask %04b produced invalid XML %q: %v", mask, raw, err)
		}
		switch mask {
		case qTL | qBR, qTR | qBL: // diagonals: 2 rects, 0 paths
			if len(g.Rects) != 2 || len(g.Paths) != 0 {
				t.Errorf("mask %04b: got %d rects, %d paths; want 2 rects, 0 paths", mask, len(g.Rects), len(g.Paths))
			}
		case qTL | qBL | qBR, qTL | qTR | qBL, qTL | qTR | qBR, qTR | qBL | qBR: // 3-quadrant L-shapes: 1 path
			if len(g.Rects) != 0 || len(g.Paths) != 1 {
				t.Errorf("mask %04b: got %d rects, %d paths; want 0 rects, 1 path", mask, len(g.Rects), len(g.Paths))
			}
		default: // 1-quadrant, 2-adjacent, or full block: 1 rect
			if len(g.Rects) != 1 || len(g.Paths) != 0 {
				t.Errorf("mask %04b: got %d rects, %d paths; want 1 rect, 0 paths", mask, len(g.Rects), len(g.Paths))
			}
		}
	}
}

func TestAllGlyphsValidXMLAcrossCellSizes(t *testing.T) {
	for _, cp := range []rune{0x24ff, 0x25a0, 'A'} {
		if _, ok := renderGlyph(cp, 0, 0, 10, 20, "#fff", ""); ok {
			t.Errorf("renderGlyph(U+%04X) unexpectedly handled out-of-range rune", cp)
		}
	}

	sizes := []dims{{3, 5}, {9, 17}, {10, 20}, {20, 20}}
	for _, sz := range sizes {
		cw, ch := float64(sz.w), float64(sz.h)
		for cp := rune(0x2500); cp <= 0x259f; cp++ {
			els, ok := renderGlyph(cp, 10, 20, cw, ch, "#123456", ` opacity="0.5"`)
			if !ok || len(els) == 0 {
				t.Errorf("cell %s U+%04X: renderGlyph returned ok=%v len=%d", sz.String(), cp, ok, len(els))
				continue
			}
			var g struct {
				Rects []struct {
					X, Y, W, H float64 `xml:",attr"`
					Fill       string  `xml:"fill,attr"`
					Opacity    string  `xml:"opacity,attr"`
				} `xml:"rect"`
				Paths []struct {
					D       string `xml:"d,attr"`
					Fill    string `xml:"fill,attr"`
					Opacity string `xml:"opacity,attr"`
				} `xml:"path"`
			}
			wrapped := "<g>" + strings.Join(els, "") + "</g>"
			if err := xml.Unmarshal([]byte(wrapped), &g); err != nil {
				t.Fatalf("cell %s U+%04X invalid XML %q: %v", sz.String(), cp, wrapped, err)
			}
			if len(g.Rects)+len(g.Paths) == 0 {
				t.Errorf("cell %s U+%04X emitted no rect or path elements", sz.String(), cp)
			}
			for _, r := range g.Rects {
				if r.Fill != "#123456" || r.Opacity != "0.5" {
					t.Errorf("cell %s U+%04X unexpected rect attrs: %+v", sz.String(), cp, r)
				}
			}
			for _, p := range g.Paths {
				if p.D == "" || p.Fill != "#123456" || p.Opacity != "0.5" {
					t.Errorf("cell %s U+%04X unexpected path attrs: %+v", sz.String(), cp, p)
				}
			}
		}
	}

	// Multi-rune combining sequences should fall back to <text>, not custom vector glyphs.
	cells := map[vtwasm.Coord]vtwasm.Cell{
		{X: 0, Y: 0}: {String: "█\u0301", FgRGB: 0xffffff, UlRGB: -1},
		{X: 1, Y: 0}: {String: "─\u0301", FgRGB: 0xffffff, UlRGB: -1},
	}
	svg := buildSVG(cells, svgConfig{cols: 2, rows: 1, cellW: 10, cellH: 20, fontFamily: "monospace", fontSize: 16})
	for _, want := range []string{">█\u0301</text>", ">─\u0301</text>"} {
		if !strings.Contains(svg, want) {
			t.Errorf("expected combining glyph fallback %q in:\n%s", want, svg)
		}
	}
}

func TestBoxDrawingJunctionsAndMerging(t *testing.T) {
	cases := []struct {
		cp   rune
		want int
	}{
		{'─', 1}, {'━', 1}, {'│', 1}, {'┃', 1},
		{'┼', 2}, // continuous horizontal + continuous vertical
		{'╬', 8}, // 4 split double-rail segments per axis (inner cross gap preserved)
	}
	for _, tc := range cases {
		els, ok := renderBoxDrawing(tc.cp, 0, 0, 10, 20, "#ffffff", "")
		if !ok {
			t.Fatalf("U+%04X not handled", tc.cp)
		}
		if len(els) != tc.want {
			t.Errorf("%c (U+%04X): got %d elements, want %d:\n%s", tc.cp, tc.cp, len(els), tc.want, strings.Join(els, "\n"))
		}
	}
}

func TestDecorationsAndCellFlags(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   uint32
		wantEl  string
		wantSub string
	}{
		{"single", ulSingle, "<rect ", `fill="#00ff00"`},
		{"double", ulDouble, "<rect ", `fill="#00ff00"`},
		{"dotted", ulDotted, "<rect ", `fill="#00ff00"`},
		{"dashed", ulDashed, "<rect ", `fill="#00ff00"`},
		{"curly", ulCurly, "<path ", `fill="#00ff00"`},
	} {
		els := renderDecorations(0, 0, 10, 20, tc.style, "#00ff00", "#ff0000", flagStrikethrough|flagOverline, ` opacity="0.5"`)
		if len(els) < 3 {
			t.Fatalf("%s: expected at least 3 elements (underline + strike + overline), got %d", tc.name, len(els))
		}
		if !strings.HasPrefix(els[0], tc.wantEl) || !strings.Contains(els[0], tc.wantSub) || !strings.Contains(els[0], `opacity="0.5"`) {
			t.Errorf("%s: unexpected underline element %q", tc.name, els[0])
		}
		// Strikethrough and overline must use fgFill, not ulFill.
		for i := len(els) - 2; i < len(els); i++ {
			if !strings.Contains(els[i], `fill="#ff0000"`) {
				t.Errorf("%s: decoration %d expected fgFill #ff0000, got %q", tc.name, i, els[i])
			}
		}
	}

	if got := fmtNum(-0.0); got != "0" {
		t.Errorf("fmtNum(-0.0) = %q, want %q", got, "0")
	}

	cells := map[vtwasm.Coord]vtwasm.Cell{
		// Inverse + faint text
		{X: 0, Y: 0}: {String: "I", FgRGB: 0x111111, BgRGB: 0xeeeeee, Flags: flagInverse | flagFaint, UlRGB: -1},
		// Invisible cell keeps its background but suppresses glyph/deco/text
		{X: 1, Y: 0}: {String: "X", FgRGB: 0xff0000, BgRGB: 0x223344, Flags: flagInvisible | (ulSingle << underlineShift), UlRGB: 0x00ff00},
		// Whitespace cell still draws decorations
		{X: 2, Y: 0}: {String: " ", FgRGB: 0xffffff, BgRGB: 0x000000, Flags: ulSingle << underlineShift, UlRGB: -1},
		// NUL cell with decoration draws decoration, no text
		{X: 3, Y: 0}: {String: "\x00", FgRGB: 0xffffff, BgRGB: 0x000000, Flags: flagOverline, UlRGB: -1},
		// Control-only string filters to empty
		{X: 4, Y: 0}: {String: "\x07\x1b", FgRGB: 0xffffff, BgRGB: 0x000000, UlRGB: -1},
	}
	svg := buildSVG(cells, svgConfig{cols: 5, rows: 1, cellW: 10, cellH: 20, fontFamily: `A "B" <C>`, fontSize: 16})
	for _, want := range []string{
		`font-family="A &quot;B&quot; &lt;C&gt;"`,
		`fill="#eeeeee" fill-opacity="0.5">I</text>`,
		`fill="#111111"`, // inverted bg of cell (0,0)
		`fill="#223344"`, // background preserved for invisible cell (1,0)
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("SVG missing %q:\n%s", want, svg)
		}
	}
	if strings.Contains(svg, ">X</text>") || strings.Contains(svg, `fill="#00ff00"`) {
		t.Errorf("invisible cell leaked text or decoration:\n%s", svg)
	}
	if strings.Count(svg, "<text ") != 1 {
		t.Errorf("expected exactly 1 <text> element, got %d:\n%s", strings.Count(svg, "<text "), svg)
	}
}

func TestRunCLIFlagsAndErrors(t *testing.T) {
	var d dims
	if err := d.Set("80X24"); err != nil || d.String() != "80x24" {
		t.Fatalf("dims.Set(80X24) = (%v, %s), want (nil, 80x24)", err, d.String())
	}

	// -h and -help return nil error and print usage to stderr with empty stdout.
	for _, flag := range []string{"-h", "-help"} {
		var out, errBuf bytes.Buffer
		if err := run([]string{flag}, strings.NewReader(""), &out, &errBuf); err != nil {
			t.Errorf("run(%s) unexpected error: %v", flag, err)
		}
		if out.Len() != 0 {
			t.Errorf("run(%s) wrote unexpected stdout: %s", flag, out.String())
		}
		if !strings.Contains(errBuf.String(), "Usage: ghostty-svg") {
			t.Errorf("run(%s) missing usage text in stderr: %q", flag, errBuf.String())
		}
	}

	badArgs := [][]string{
		{"extra"},
		{"-unknown"},
		{"-size", "0x24"},
		{"-cell", "10xbad"},
		{"-font-size", "0"},
		{"-font-size", "-1"},
		{"-font-size", "NaN"},
		{"-font-size", "+Inf"},
	}
	for _, args := range badArgs {
		var out, errBuf bytes.Buffer
		if err := run(args, strings.NewReader(""), &out, &errBuf); err == nil {
			t.Errorf("run(%v) expected error, got nil", args)
		}
	}
}

func TestRenderBoxDrawingNoPanic(t *testing.T) {
	for cp := rune(0x2401); cp < 0x2600; cp++ {
		renderBoxDrawing(cp, 0, 0, 10, 20, "#ffffff", "")
	}
}
