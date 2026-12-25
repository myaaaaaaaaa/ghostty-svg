//go:build ignore

// edge-symbols-legacy.go emits unicode-symbols-and-legacy-graphics (72x20) at
// origin (col 0, row 0) inside the standard 80x24 grid:
//   - All 256 Braille Patterns (U+2800..U+28FF, incl. blank U+2800) + dot graph
//   - All 96 Geometric Shapes (U+25A0..U+25FF; U+25FD/U+25FE are width 2)
//   - Powerline Core & Extra in colored fg=prev_bg,bg=next_bg bars
//   - PUA Progress Indicators (U+EE00..U+EE0B) seamless bar + full strip
//   - Git Branch Symbols (U+F5D0..U+F60D) full strip + 3-row mini commit graph
//   - Horizontal Scan Lines (U+23BA..U+23BD + U+2500) & Misc Technical highlights
//   - All 250 assigned Symbols for Legacy Computing (U+1FB00..U+1FB92, U+1FB94..U+1FBFA)
//   - Representative Legacy Computing Supplement (U+1CC00..U+1CEBF, zero reserved holes)
//
// Fill: (72*20) / (80*24) = 1440 / 1920 = 75.0%.
// Target grid: 80x24 cells, zero trailing CRLF, ends with SGR reset.
package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	esc   = "\x1b"
	csi   = esc + "["
	reset = csi + "0m"
)

type rgb struct{ r, g, b uint8 }

func (c rgb) fg() string { return fmt.Sprintf("%s38;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) bg() string { return fmt.Sprintf("%s48;2;%d;%d;%dm", csi, c.r, c.g, c.b) }

func runeRange(b *strings.Builder, start, end rune) {
	for r := start; r <= end; r++ {
		b.WriteRune(r)
	}
}

func emitSegmentBar(b *strings.Builder, glyphs []rune, palette []rgb, label string) {
	curBG := palette[0]
	b.WriteString(curBG.bg())
	b.WriteString(rgb{248, 250, 252}.fg())
	b.WriteString(label)
	for i, g := range glyphs {
		nextBG := palette[(i+1)%len(palette)]
		switch g {
		case 0xE0B1, 0xE0B3, 0xE0B5, 0xE0B7:
			b.WriteString(curBG.bg())
			b.WriteString(rgb{248, 250, 252}.fg())
			b.WriteRune(g)
			b.WriteString(nextBG.bg())
			b.WriteByte(' ')
		case 0xE0B2, 0xE0B6, 0xE0D7:
			b.WriteString(curBG.bg())
			b.WriteString(nextBG.fg())
			b.WriteRune(g)
			b.WriteString(nextBG.bg())
			b.WriteByte(' ')
		default:
			b.WriteString(curBG.fg())
			b.WriteString(nextBG.bg())
			b.WriteRune(g)
			b.WriteByte(' ')
		}
		curBG = nextBG
	}
	b.WriteString(reset)
}

func labelStyle(b *strings.Builder, label string) {
	b.WriteString(rgb{148, 163, 184}.fg())
	b.WriteString(label)
	b.WriteString(reset)
}

func main() {
	rows := make([]string, 0, 20)
	var b strings.Builder

	// Row 1 (70 cols): header.
	b.Reset()
	b.WriteString(csi + "1m")
	b.WriteString(rgb{116, 199, 236}.fg())
	b.WriteString("Unicode Symbols & Legacy Graphics (Cat 8)")
	b.WriteString(reset)
	b.WriteString(rgb{108, 112, 134}.fg())
	b.WriteString("  Braille256 Geom96 PL Legacy")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Rows 2-5 (70 cols each): ALL 256 Braille Patterns U+2800..U+28FF (64x4).
	brailleColors := []rgb{
		{205, 214, 244},
		{137, 180, 250},
		{148, 226, 213},
		{249, 226, 175},
	}
	for i := range 4 {
		start := rune(0x2800 + i*64)
		b.Reset()
		labelStyle(&b, fmt.Sprintf("%04X: ", start))
		b.WriteString(brailleColors[i].fg())
		runeRange(&b, start, start+63)
		b.WriteString(reset)
		rows = append(rows, b.String())
	}

	// Row 6 (72 cols): Geometric Shapes U+25A0..U+25CF + braille dot-graph wave.
	b.Reset()
	labelStyle(&b, "25A0: ")
	b.WriteString(rgb{245, 194, 231}.fg())
	runeRange(&b, 0x25A0, 0x25CF)
	b.WriteString(reset)
	b.WriteByte(' ')
	labelStyle(&b, "Wave:")
	b.WriteString(rgb{166, 227, 161}.fg())
	b.WriteString("⣀⣠⣤⣴⣶⣾⣿⣿⣷⣶⣦⣤")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 7 (72 cols): Geometric Shapes U+25D0..U+25FF + scan lines 1,3,5,7,9.
	b.Reset()
	labelStyle(&b, "25D0: ")
	b.WriteString(rgb{250, 179, 135}.fg())
	runeRange(&b, 0x25D0, 0x25FF)
	b.WriteString(reset)
	b.WriteByte(' ')
	labelStyle(&b, "Scan:")
	b.WriteString(rgb{137, 220, 235}.fg())
	b.WriteString("\u23BA\u23BA\u23BB\u23BB\u2500\u2500\u23BC\u23BC\u23BD\u23BD")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 8: Powerline Core & early Extra.
	plPalette := []rgb{
		{30, 58, 138},
		{15, 118, 110},
		{180, 83, 9},
		{109, 40, 217},
		{190, 18, 60},
		{29, 78, 216},
		{4, 120, 87},
	}
	b.Reset()
	labelStyle(&b, "PL:   ")
	plCoreAndEarlyExtra := []rune{
		0xE0B0, 0xE0B1, 0xE0B2, 0xE0B3,
		0xE0B4, 0xE0B5, 0xE0B6, 0xE0B7,
		0xE0B8, 0xE0B9, 0xE0BA, 0xE0BB,
		0xE0BC, 0xE0BD, 0xE0BE, 0xE0BF,
	}
	emitSegmentBar(&b, plCoreAndEarlyExtra, plPalette, " \uE0A0\uE0A1\uE0A2\uE0A3 ")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 9: Powerline Extra (incl. inverse E0D6/E0D7).
	b.Reset()
	labelStyle(&b, "PE:   ")
	plExtra := []rune{
		0xE0C0, 0xE0C1, 0xE0C2, 0xE0C3, 0xE0C4,
		0xE0C5, 0xE0C6, 0xE0C7, 0xE0C8, 0xE0CA,
		0xE0CC, 0xE0CD, 0xE0CE, 0xE0CF, 0xE0D0,
		0xE0D1, 0xE0D2, 0xE0D3, 0xE0D4, 0xE0D5,
		0xE0D6, 0xE0D7,
	}
	emitSegmentBar(&b, plExtra[:20], plPalette, " ")
	b.WriteByte(' ')
	labelStyle(&b, "inv:")
	b.WriteString(rgb{190, 18, 60}.fg())
	b.WriteString(rgb{30, 58, 138}.bg())
	b.WriteRune(0xE0D6)
	b.WriteString(rgb{30, 58, 138}.fg())
	b.WriteString(rgb{190, 18, 60}.bg())
	b.WriteRune(0xE0D7)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 10 (63 cols): PUA Progress Indicators + Misc Technical + fallback neighbor check.
	b.Reset()
	labelStyle(&b, "Prog: ")
	b.WriteString(rgb{166, 227, 161}.fg())
	b.WriteString("\uEE03\uEE04\uEE04\uEE04\uEE04\uEE01\uEE01\uEE02")
	b.WriteString(reset)
	b.WriteByte(' ')
	labelStyle(&b, "EE00..0B:")
	b.WriteString(rgb{148, 226, 213}.fg())
	runeRange(&b, 0xEE00, 0xEE0B)
	b.WriteString(reset)
	b.WriteString("  ")
	labelStyle(&b, "Tech:")
	b.WriteString(rgb{249, 226, 175}.fg())
	b.WriteString("⌘⌥⏎⏏⌕⏵⌚⌛")
	runeRange(&b, 0x23FB, 0x23FE)
	b.WriteRune(0x2B58)
	b.WriteString(reset)
	b.WriteString(" \u2315X\u23F5X")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 11 (68 cols): Git Branch Symbols (all 62 code points U+F5D0..U+F60D).
	b.Reset()
	labelStyle(&b, "F5D0: ")
	b.WriteString(rgb{203, 166, 247}.fg())
	runeRange(&b, 0xF5D0, 0xF60D)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 12 (67 cols): 2x3 block sextants U+1FB00..U+1FB3B.
	b.Reset()
	labelStyle(&b, "1FB00: ")
	b.WriteString(rgb{137, 180, 250}.fg())
	runeRange(&b, 0x1FB00, 0x1FB3B)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 13 (71 cols): smooth mosaic wedges/diagonals + 7-seg digits/bell.
	b.Reset()
	labelStyle(&b, "1FB3C: ")
	b.WriteString(rgb{148, 226, 213}.fg())
	runeRange(&b, 0x1FB3C, 0x1FB6F)
	b.WriteString(reset)
	b.WriteByte(' ')
	b.WriteString(rgb{249, 226, 175}.fg())
	runeRange(&b, 0x1FBF0, 0x1FBFA)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 14 (70 cols): 1/8 border bars, shades, fills, box diagonals (skips U+1FB93).
	b.Reset()
	labelStyle(&b, "1FB70: ")
	b.WriteString(rgb{245, 194, 231}.fg())
	runeRange(&b, 0x1FB70, 0x1FB92)
	runeRange(&b, 0x1FB94, 0x1FBAF)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 15 (71 cols): arrows, negative graphics, stick figures, circles.
	b.Reset()
	labelStyle(&b, "1FBB0: ")
	b.WriteString(rgb{250, 179, 135}.fg())
	runeRange(&b, 0x1FBB0, 0x1FBEF)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 16 (61 cols): sprites, separated quadrants, Smalltalk + mini git graph row 1.
	b.Reset()
	labelStyle(&b, "1CC00: ")
	b.WriteString(rgb{166, 227, 161}.fg())
	runeRange(&b, 0x1CC00, 0x1CC0F)
	b.WriteByte(' ')
	b.WriteString(rgb{137, 220, 235}.fg())
	runeRange(&b, 0x1CC21, 0x1CC2F)
	b.WriteByte(' ')
	b.WriteString(rgb{249, 226, 175}.fg())
	runeRange(&b, 0x1CEB0, 0x1CEB3)
	b.WriteString(reset)
	b.WriteString("   ")
	labelStyle(&b, "Git: ")
	b.WriteString(rgb{166, 227, 161}.fg())
	b.WriteString("\uF5D0\uF5D6\uF5D7\uF5D8")
	b.WriteString(reset)
	b.WriteString(" main")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 17 (61 cols): outlined uppercase A-Z & digits 0-9 + mini git graph row 2.
	b.Reset()
	labelStyle(&b, "1CCD6: ")
	b.WriteString(rgb{205, 214, 244}.fg())
	runeRange(&b, 0x1CCD6, 0x1CCF9)
	b.WriteString(reset)
	b.WriteString("         ")
	b.WriteString(rgb{137, 180, 250}.fg())
	b.WriteString("\uF5D6\uF5D9\uF5DA\uF5DB")
	b.WriteString(reset)
	b.WriteString(" feat")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 18 (61 cols): top/bottom half sprites & explosions + block elems + git row 3.
	b.Reset()
	labelStyle(&b, "1CDE6: ")
	b.WriteString(rgb{243, 139, 168}.fg())
	runeRange(&b, 0x1CDE6, 0x1CDFF)
	b.WriteByte(' ')
	b.WriteString(rgb{250, 179, 135}.fg())
	runeRange(&b, 0x1CEA8, 0x1CEAF)
	b.WriteString(reset)
	b.WriteString("          ")
	b.WriteString(rgb{203, 166, 247}.fg())
	b.WriteString("\uF5D6\uF5DC\uF5DD\uF5DE")
	b.WriteString(reset)
	b.WriteString(" init")
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 19 (72 cols): representative 2x4 block octants.
	b.Reset()
	labelStyle(&b, "1CD00: ")
	b.WriteString(rgb{116, 199, 236}.fg())
	runeRange(&b, 0x1CD00, 0x1CD1F)
	b.WriteByte(' ')
	runeRange(&b, 0x1CDC6, 0x1CDE5)
	b.WriteString(reset)
	rows = append(rows, b.String())

	// Row 20 (70 cols): all 63 separated block sextants.
	b.Reset()
	labelStyle(&b, "1CE51: ")
	b.WriteString(rgb{166, 227, 161}.fg())
	runeRange(&b, 0x1CE51, 0x1CE8F)
	b.WriteString(reset)
	rows = append(rows, b.String())

	if _, err := os.Stdout.WriteString(strings.Join(rows, "\r\n")); err != nil {
		fmt.Fprintf(os.Stderr, "write stdout: %v\n", err)
		os.Exit(1)
	}
}
