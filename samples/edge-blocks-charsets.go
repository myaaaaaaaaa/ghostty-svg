//go:build ignore

// edge-blocks-charsets.go packs two cell-local 80x24 edge-case categories:
//   - (col 0..39, row  0..12): dec-charsets-and-line-sizing (40x13; cols 40..79
//     kept empty so DECDHL/DECDWL lines #3/#4/#6 stay unobstructed in extern/compare.sh)
//   - (col 0..35, row 14..23): block-elements-and-shades (36x10, 1-row divider at row 13)
//
// Fill: (40*13 + 36*10) / (80*24) = 880 / 1920 = 45.8%.
// Target grid: 80x24 cells, zero trailing CRLF, restores charsets & SGR 0.
package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

const (
	esc   = "\x1b"
	csi   = esc + "["
	reset = csi + "0m"

	decG0 = esc + "(0"
	decG1 = esc + ")0"
	decG2 = esc + "*0"
	decG3 = esc + "+0"

	ukG0 = esc + "(A"

	ascG0 = esc + "(B"
	ascG1 = esc + ")B"
	ascG2 = esc + "*B"
	ascG3 = esc + "+B"

	si   = "\x0f"
	so   = "\x0e"
	ss2  = esc + "N"
	ss3  = esc + "O"
	ls2  = esc + "n"
	ls3  = esc + "o"
	ls1r = esc + "~"
	ls2r = esc + "}"
	ls3r = esc + "|"

	restoreCharsets = ascG0 + ascG1 + ascG2 + ascG3 + si

	decdhlTop = esc + "#3"
	decdhlBot = esc + "#4"
	decswl    = esc + "#5"
	decdwl    = esc + "#6"

	st = esc + "\\"
)

func cup(row, col int) string {
	return fmt.Sprintf("%s%d;%dH", csi, row, col)
}

func osc66(attrs, text string) string {
	return fmt.Sprintf("%s]66;%s;%s%s", esc, attrs, text, st)
}

// --- Category 9: dec-charsets-and-line-sizing (40x13 @ 0,0) ---

func buildDECCharsetsAndLineSizing() string {
	var b strings.Builder

	// Row 1 (40 cols): title header
	b.WriteString(csi + "1;36m-- DEC Charsets & Line Sizing (Cat 9) --" + reset + "\r\n")

	// Row 2 (40 cols): ALL 32 DEC Special Graphics bytes 0x5F..0x7E.
	b.WriteString("G0(0):[")
	b.WriteString(decG0)
	b.WriteString(csi + "43;30m_\x1b[0m")
	for c := byte(0x60); c <= 0x7E; c++ {
		b.WriteByte(c)
	}
	b.WriteString(ascG0 + "]" + reset + "\r\n")

	// Row 3 (36 cols): 0x5F divergence callout aligned at col 7 + UK NRC (# -> £)
	b.WriteString("       " + csi + "33m^5F=_ (spec:blank)" + reset + "  US:# UK:" + ukG0 + "#" + ascG0 + reset + "\r\n")

	// Row 4 (37 cols): 3-row DEC box (top), tee grid (top), scan lines o/p/q/r/s
	b.WriteString("Box: " + decG0 + "lqqqk" + ascG0 + " " + decG0 + "lqwqk" + ascG0 + "  Scan: " + decG0 + "opqrs" + ascG0 + " (13579)" + reset + "\r\n")

	// Row 5 (34 cols): 3-row DEC box (sides, diamond `, checkerboard aa), tees/cross, math
	b.WriteString("     " + decG0 + "x`aax" + ascG0 + " " + decG0 + "tqnqu" + ascG0 + "  Math: " + decG0 + "yz{|}~" + ascG0 + "  " + decG0 + "fg" + ascG0 + reset + "\r\n")

	// Row 6 (39 cols): 3-row DEC box (bottom), tee grid (bottom v), control-picture glyphs
	b.WriteString("     " + decG0 + "mqqqj" + ascG0 + " " + decG0 + "mqvqj" + ascG0 + "  Ctl:  " + decG0 + "bcdehi" + ascG0 + " (bcdehi)" + reset + "\r\n")

	// Row 7 (37 cols): ISO-2022 G1-G3 designation + GL locking/single shifts
	b.WriteString("G1:" + decG1 + so + "lq" + si + "lq ")
	b.WriteString("SS2:" + decG2 + ss2 + "ql ")
	b.WriteString("SS3:" + decG3 + ss3 + "ql ")
	b.WriteString("LS2:" + ls2 + "lq" + si + "l ")
	b.WriteString("LS3:" + ls3 + "lq" + si + "l" + reset + "\r\n")

	// Row 8 (40 cols): ISO-2022 GR locking shifts, then restore G0-G3 to ASCII.
	b.WriteString("GR(UTF8): LS1R:" + ls1r + "lq LS2R:" + ls2r + "lq LS3R:" + ls3r + "lq ")
	b.WriteString(restoreCharsets + "rst:lq" + reset + "\r\n")

	// Rows 9-12: DEC line attributes (cols 40..79 stay empty for full-width rendering).
	b.WriteString(decdhlTop + csi + "1;36;44m#3 BIG " + reset + csi + "4;33mHi" + reset + " " + csi + "32m┌─┐" + reset + " " + csi + "35m漢" + reset + "\r\n")
	b.WriteString(decdhlBot + csi + "1;36;44m#4 BIG " + reset + csi + "4;33mHi" + reset + " " + csi + "32m┌─┐" + reset + " " + csi + "35m漢" + reset + "\r\n")
	b.WriteString(decswl + csi + "37m#5 DECSWL (1x normal)  " + csi + "4;33mUL" + reset + " " + csi + "32m─┼─" + reset + " " + csi + "35m漢字" + reset + "\r\n")
	b.WriteString(decdwl + csi + "1;33m#6 DWL " + reset + csi + "4;36mUL" + reset + " " + csi + "32m─┼─" + reset + " " + csi + "35m漢字" + reset + "\r\n")

	// Row 13 (40 cols in ghostty-svg; OSC 66 payloads dropped): Kitty Text Sizing Protocol
	b.WriteString(decswl + "OSC66: ")
	b.WriteString("s2[" + osc66("s=2", "Big") + "] ")
	b.WriteString("s3[" + osc66("s=3", "3") + "] ")
	b.WriteString("w[" + osc66("w=1", "W") + "] ")
	b.WriteString("v[" +
		osc66("s=1:n=1:d=2:v=0", "v0") +
		osc66("s=1:n=1:d=2:v=1", "v1") +
		osc66("s=1:n=1:d=2:v=2", "v2") + "] ")
	b.WriteString("h[" +
		osc66("h=0", "h0") +
		osc66("h=1", "h1") +
		osc66("h=2", "h2") + "] ")
	b.WriteString("e[" + osc66("s=2:w=2", "🐈") + "] ")
	b.WriteString(":[" + osc66("", "Txt") + "] ")
	b.WriteString("z[" + osc66("z=9", "Bad") + "]")
	b.WriteString(restoreCharsets + reset)

	return b.String()
}

// --- Category 7: block-elements-and-shades (36x10 @ 0,14) ---

const (
	blkCols = 36
	blkRows = 10
)

type rgb struct{ r, g, b uint8 }

func (c rgb) fg() string { return fmt.Sprintf("%s38;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) bg() string { return fmt.Sprintf("%s48;2;%d;%d;%dm", csi, c.r, c.g, c.b) }

func mix(a, b rgb, t float64) rgb {
	t = max(0, min(1, t))
	lerp := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t))
	}
	return rgb{lerp(a.r, b.r), lerp(a.g, b.g), lerp(a.b, b.b)}
}

type rowBuf struct {
	b strings.Builder
	w int
}

func (rb *rowBuf) raw(s string) { rb.b.WriteString(s) }
func (rb *rowBuf) write(s string, width int) {
	rb.b.WriteString(s)
	rb.w += width
}
func (rb *rowBuf) writeRunes(s string) {
	for _, r := range s {
		rb.b.WriteRune(r)
		rb.w++
	}
}
func (rb *rowBuf) finish() string {
	if rb.w != blkCols {
		panic(fmt.Sprintf("row width %d != %d: %q", rb.w, blkCols, rb.b.String()))
	}
	rb.b.WriteString(reset)
	return rb.b.String()
}

func quadrantForMask(mask int) rune {
	table := [16]rune{
		' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛',
		'▗', '▚', '▐', '▜', '▄', '▙', '▟', '█',
	}
	return table[mask&0xf]
}

func buildBlockElementsAndShades() []string {
	labelFG := rgb{230, 237, 243}
	mutedFG := rgb{139, 148, 158}
	chartEvenBG := rgb{36, 41, 56}
	chartOddBG := rgb{47, 54, 70}
	chartFG := rgb{240, 246, 252}

	progBG := rgb{29, 53, 87}
	progAltBG := rgb{58, 45, 76}
	progVFG := rgb{241, 250, 238}
	progHFG := rgb{168, 218, 220}
	progCapFG := rgb{255, 209, 102}

	out := make([]string, blkRows)
	seen := make(map[rune]bool, 32)

	{
		var r rowBuf
		r.raw(csi + "1m" + labelFG.fg())
		r.writeRunes("BLK")
		r.raw(reset)
		r.writeRunes("  ")
		r.raw(mutedFG.fg())
		r.writeRunes("0 1 2 3 4 5 6 7 8 9 A B C D E F")
		out[0] = r.finish()
	}

	for rowIdx, base := range []rune{0x2580, 0x2590} {
		var r rowBuf
		r.raw(mutedFG.fg())
		r.writeRunes(fmt.Sprintf("%04X", base))
		r.raw(reset)
		r.writeRunes(" ")
		for off := range 16 {
			cp := base + rune(off)
			seen[cp] = true
			bg := chartEvenBG
			if off%2 == 1 {
				bg = chartOddBG
			}
			r.raw(bg.bg() + chartFG.fg())
			r.write(string(cp), 1)
			if off < 15 {
				r.raw(reset)
				r.writeRunes(" ")
			}
		}
		out[1+rowIdx] = r.finish()
	}
	for cp := rune(0x2580); cp <= 0x259f; cp++ {
		if !seen[cp] {
			panic(fmt.Sprintf("missing block element U+%04X", cp))
		}
	}
	if len(seen) != 32 {
		panic(fmt.Sprintf("expected 32 block elements, got %d", len(seen)))
	}

	{
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("V1/8:")
		r.raw(progBG.bg() + progVFG.fg())
		r.writeRunes(" ")
		for cp := rune(0x2581); cp <= 0x2588; cp++ {
			r.write(string(cp), 1)
		}
		r.raw(reset)
		r.writeRunes(" ")
		r.raw(progAltBG.bg() + progCapFG.fg())
		r.writeRunes("▀▔")
		r.raw(reset)
		r.writeRunes("  ")

		r.raw(labelFG.fg())
		r.writeRunes("H1/8:")
		r.raw(progBG.bg() + progHFG.fg())
		r.writeRunes(" ")
		for cp := rune(0x258f); cp >= 0x2589; cp-- {
			r.write(string(cp), 1)
		}
		r.write("█", 1)
		r.raw(reset)
		r.writeRunes(" ")
		r.raw(progAltBG.bg() + progCapFG.fg())
		r.writeRunes("▐▕")
		out[3] = r.finish()
	}

	emitChecker := func(r *rowBuf, glyphA, glyphB rune) {
		pairs := [][2]rgb{
			{{255, 77, 109}, {0, 150, 199}},
			{{255, 202, 58}, {94, 96, 206}},
		}
		for i := range 8 {
			p := pairs[(i/2)%len(pairs)]
			g := glyphA
			if i%2 == 1 {
				g = glyphB
			}
			r.raw(p[0].fg() + p[1].bg())
			r.write(string(g), 1)
		}
	}

	{
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("TB:")
		r.raw(reset)
		r.writeRunes(" ")
		emitChecker(&r, '▀', '▄')
		r.raw(reset)
		r.writeRunes(" ")
		for i := range 11 {
			t := float64(i) / 10.0
			top := mix(rgb{255, 94, 98}, rgb{255, 214, 102}, t)
			bot := mix(rgb{34, 87, 122}, rgb{87, 204, 153}, t)
			r.raw(top.fg() + bot.bg())
			r.write("▀", 1)
		}
		r.raw(reset)
		r.writeRunes(" ")
		for i := range 11 {
			t := float64(i) / 10.0
			top := mix(rgb{72, 202, 228}, rgb{157, 78, 221}, t)
			bot := mix(rgb{247, 127, 0}, rgb{214, 40, 40}, t)
			r.raw(bot.fg() + top.bg())
			r.write("▄", 1)
		}
		out[4] = r.finish()
	}

	{
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("LR:")
		r.raw(reset)
		r.writeRunes(" ")
		emitChecker(&r, '▌', '▐')
		r.raw(reset)
		r.writeRunes(" ")
		for i := range 11 {
			t := float64(i) / 10.0
			left := mix(rgb{255, 107, 107}, rgb{78, 205, 196}, t)
			right := mix(rgb{46, 52, 64}, rgb{235, 203, 139}, t)
			r.raw(left.fg() + right.bg())
			r.write("▌", 1)
		}
		r.raw(reset)
		r.writeRunes(" ")
		for i := range 11 {
			t := float64(i) / 10.0
			left := mix(rgb{58, 12, 163}, rgb{247, 37, 133}, t)
			right := mix(rgb{76, 201, 240}, rgb{128, 237, 153}, t)
			r.raw(right.fg() + left.bg())
			r.write("▐", 1)
		}
		out[5] = r.finish()
	}

	{
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("Q16:")
		r.raw(reset)
		r.writeRunes(" ")
		quadSeen := make(map[rune]bool, 16)
		quadFG := rgb{244, 162, 97}
		qEvenBG := rgb{27, 38, 59}
		qOddBG := rgb{36, 52, 77}
		for mask := range 16 {
			q := quadrantForMask(mask)
			quadSeen[q] = true
			bg := qEvenBG
			if mask%2 == 1 {
				bg = qOddBG
			}
			r.raw(bg.bg() + quadFG.fg())
			r.write(string(q), 1)
		}
		if len(quadSeen) != 16 {
			panic(fmt.Sprintf("expected 16 distinct quadrants, got %d", len(quadSeen)))
		}
		r.raw(reset)
		r.writeRunes("  ")
		r.raw(labelFG.fg())
		r.writeRunes("CMB:")
		r.raw(reset)
		r.writeRunes(" ")
		r.raw((rgb{59, 31, 43}).bg() + (rgb{255, 209, 102}).fg())
		r.write("█\u0301", 1)
		r.raw(reset)
		r.writeRunes(" ")
		r.raw(mutedFG.fg())
		r.writeRunes("(text)")
		out[6] = r.finish()
	}

	{
		const shades = "░▒▓█"
		groups := []struct {
			tag string
			fg  rgb
			bg  rgb
		}{
			{"DK", rgb{248, 250, 252}, rgb{16, 22, 34}},
			{"BR", rgb{17, 24, 39}, rgb{229, 231, 235}},
			{"RD", rgb{254, 240, 138}, rgb{185, 28, 28}},
			{"BL", rgb{110, 231, 183}, rgb{29, 78, 216}},
		}
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("SHD:")
		r.raw(reset)
		r.writeRunes("  ")
		for i, g := range groups {
			r.raw(mutedFG.fg())
			r.writeRunes(g.tag)
			r.raw(g.fg.fg() + g.bg.bg())
			r.writeRunes(shades)
			if i < len(groups)-1 {
				r.raw(reset)
				r.writeRunes("  ")
			}
		}
		out[7] = r.finish()
	}

	{
		const shades = "░▒▓█"
		fg := rgb{253, 224, 71}
		bg := rgb{29, 78, 216}
		modes := []struct {
			tag string
			sgr string
		}{
			{"NM", ""},
			{"FN", csi + "2m"},
			{"IN", csi + "7m"},
			{"FI", csi + "2;7m"},
		}
		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("ATTR:")
		r.raw(reset)
		r.writeRunes(" ")
		for i, m := range modes {
			r.raw(mutedFG.fg())
			r.writeRunes(m.tag)
			r.raw(reset + m.sgr + fg.fg() + bg.bg())
			r.writeRunes(shades)
			if i < len(modes)-1 {
				r.raw(reset)
				r.writeRunes("  ")
			}
		}
		out[8] = r.finish()
	}

	{
		boxFG := rgb{56, 189, 248}
		blkFG := rgb{251, 191, 36}
		seamBG := rgb{17, 24, 39}
		emitSeam := func(r *rowBuf, s string) {
			r.raw(seamBG.bg())
			for _, ch := range s {
				if ch >= 0x2580 && ch <= 0x259f {
					r.raw(blkFG.fg())
				} else {
					r.raw(boxFG.fg())
				}
				r.write(string(ch), 1)
			}
			r.raw(reset)
		}

		var r rowBuf
		r.raw(labelFG.fg())
		r.writeRunes("SEAM:")
		r.raw(reset)
		r.writeRunes(" ")
		parts := []string{"┌▁─▔┘", "│▏▕│", "─▁─", "─▔─", "│█│", "┌█┘", "─█─"}
		for i, p := range parts {
			emitSeam(&r, p)
			if i < len(parts)-1 {
				r.writeRunes(" ")
			}
		}
		out[9] = r.finish()
	}

	return out
}

func main() {
	var out strings.Builder

	// Top block: dec-charsets-and-line-sizing (40x13 @ 0,0), cols 40..79 empty.
	out.WriteString(buildDECCharsetsAndLineSizing())

	// Bottom block: block-elements-and-shades (36x10 @ 0,14), 1-row divider at row 13.
	for i, row := range buildBlockElementsAndShades() {
		out.WriteString(cup(14+i+1, 1))
		out.WriteString(row)
		out.WriteString(reset)
	}

	out.WriteString(restoreCharsets + reset)
	if _, err := os.Stdout.WriteString(out.String()); err != nil {
		fmt.Fprintf(os.Stderr, "write stdout: %v\n", err)
		os.Exit(1)
	}
}
