//go:build ignore

// edge-unicode-bidi.go packs two cell-local 80x24 edge-case categories:
//   - (col  0..39, row  0..14): wide-chars-graphemes-and-eaw (40x15, drawn FIRST)
//   - (col 40..79, row  0..17): emoji-bidi-and-invisibles (40x18)
//
// Fill: (40*15 + 40*18) / (80*24) = 1320 / 1920 = 68.8%.
// Target grid: 80x24 cells, zero trailing CRLF, restores ?2501l/?2027h/SGR 0.
package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	esc        = "\x1b"
	csi        = esc + "["
	reset      = csi + "0m"
	mode2027On = csi + "?2027h"
	mode2027Of = csi + "?2027l"
	mode2501On = csi + "?2501h"
	mode2501Of = csi + "?2501l"
)

func cup(row, col int) string {
	return fmt.Sprintf("%s%d;%dH", csi, row, col)
}

func emitBlockAt(out *strings.Builder, rows []string, offRow, offCol int) {
	for i, row := range rows {
		out.WriteString(cup(offRow+i+1, offCol+1))
		out.WriteString(row)
		out.WriteString(reset)
	}
}

// --- Category 10: wide-chars-graphemes-and-eaw (40x15 @ 0,0) ---

func buildWideCharsGraphemesEAW() []string {
	const (
		ruler = "0123456789012345678901234567890123456789"
		label = csi + "36m"
		dim   = csi + "90m"
	)

	zalgo8 := "z" +
		"\u0300\u0301\u0302\u0303" +
		"\u0316\u0317\u0323\u0327"

	zalgo30 := "z" + strings.Repeat("\u0301\u0302\u0308", 5) +
		strings.Repeat("\u0316\u0323\u0327", 5)

	return []string{
		label + "wide-chars-graphemes-and-eaw (40x15)",
		dim + ruler,
		label + "F" + dim + "|" + reset + "ＡＢ１２！，" + dim + "|" + label + "W" + dim + "|" + reset + "漢字あいアイ한글" + dim + "|",
		label + "H" + dim + "|" + reset + "ｱｲｳ\u20A9" + dim + "|" + label + "Na" + dim + "|" + reset + "A0¥¢" + dim + "|" + label + "N" + dim + "|" + reset + "ϵѪçğż" + dim + "|" + label + "PUA" + dim + "|" + reset + "\uE000\uF000\uF8FF" + dim + "|",
		label + "A" + dim + "|" + reset + "±×÷αβΩД★☆●○→←§¶†‡…—①─" + dim + "|" + label + "P" + dim + "|" + reset + "\U0001D400\U00020000\U00030000" + dim + "|",
		label + "SPC" + dim + "|A|0|1|2|3|4|5|6|7|8|9|a| NB,2000-A",
		label + "   " + dim + "|" + reset + "\u00A0" + dim + "|" + reset + "\u2000" + dim + "|" + reset + "\u2001" + dim + "|" + reset + "\u2002" + dim + "|" + reset + "\u2003" + dim + "|" + reset + "\u2004" + dim + "|" + reset + "\u2005" + dim + "|" + reset + "\u2006" + dim + "|" + reset + "\u2007" + dim + "|" + reset + "\u2008" + dim + "|" + reset + "\u2009" + dim + "|" + reset + "\u200A" + dim + "|",
		label + "SP2" + dim + "|" + reset + "\u202F" + dim + "|" + reset + "\u205F" + dim + "|" + reset + "\u3000" + dim + "|" + reset + "\u2028" + dim + "|" + reset + "\u2029" + dim + "| 2F,5F,3000,LS,PS",
		dim + ruler,
		label + "OV" + dim + "|" + label + "L:" + reset + "漢" + csi + "2DA" + csi + "1C" +
			dim + "|" + label + "R:" + reset + "漢" + csi + "1DB" +
			dim + "|" + label + "M:" + reset + "漢字" + csi + "3D語" + csi + "1C" +
			dim + "|" + label + "SR:" + csi + "41;4m漢" + reset + csi + "1D" + csi + "32mX" + reset +
			dim + "|" + label + "SL:" + csi + "44;4:3m漢" + reset + csi + "2D" + csi + "32mY" + reset + csi + "1C" + dim + "|",
		"\r\u0301X" + dim + "<-0|" + label + "Mn:" + reset + "e\u0301 a\u0300\u0301\u0302\u0327" +
			dim + "|" + label + "Mc:" + reset + "A\u0903" +
			dim + "|" + label + "Me:" + reset + "O\u20DD" +
			dim + "|" + label + "Z8:" + reset + zalgo8 +
			dim + "|" + label + "Z30:" + reset + zalgo30 + dim + "|",
		label + "WM" + dim + "|" + reset + "漢\u0301" + dim + "|" + reset + "あ\u3099" + dim + "|" + reset + "か\u309A" +
			dim + "|" + label + "Jamo" + dim + "|" + reset + "\u1100\u1161\u11A8" + dim + "|" + reset + "\u1100\u1161" +
			dim + "|" + label + "Mc:" + reset + "क\u093E" + dim + "|",
		label + "IN" + dim + "|" + reset + "क्ष" + dim + "|" + reset + "नमस्ते" + dim + "|" + reset + "हिन्दी" +
			dim + "|" + label + "Pr:" + reset + "\u0600X" +
			dim + "|" + label + "FA:" + reset + "می\u200Cروم" +
			dim + "|" + reset + "A\u200DB" + dim + "|",
		label + "SYM" + dim + "|" + reset + "⌕X" + dim + "|" + reset + "⏵X" + dim + "|" + reset + "※X" + dim + "|" + reset + "⁂X" + dim + "|" + reset + "▲X" + dim + "|" + reset + "△X" + dim + "| #9161/#14994",
		dim + ruler,
	}
}

// --- Category 11: emoji-bidi-and-invisibles (40x18 @ 40,0) ---

func buildEmojiBidiInvisibles() []string {
	const (
		labelColor = csi + "38;5;117m"
		pipeColor  = csi + "38;5;242m"
		pipeAlt    = csi + "38;5;250m"
		rulerColor = csi + "38;5;244m"
		noteColor  = csi + "38;5;245m"
	)

	lbl := func(s string) string { return labelColor + s + reset }
	sep := func(s string) string { return pipeColor + s + reset }

	dualChars := []rune{
		'\u2764', '\u263A', '\u26A0', '\u26A1', '\u2708', '\u2709',
		'\u2B50', '\u2600', '\u00A9', '\u2122', '\u25B6',
	}
	var bare, vs15, vs16 strings.Builder
	for _, r := range dualChars {
		bare.WriteRune(r)
		vs15.WriteRune(r)
		vs15.WriteRune('\uFE0E')
		vs16.WriteRune(r)
		vs16.WriteRune('\uFE0F')
	}

	stdTones := strings.Join([]string{
		"\U0001F44D\U0001F3FB",
		"\U0001F44D\U0001F3FC",
		"\U0001F44D\U0001F3FD",
		"\U0001F44D\U0001F3FE",
		"\U0001F44B\U0001F3FF",
	}, "")

	textDefaultTones := strings.Join([]string{
		"\u261D\U0001F3FB",
		"\u26F9\U0001F3FB",
		"\u270C\U0001F3FB",
		"\u270D\U0001F3FB",
		"\U0001F3CB\U0001F3FB",
		"\U0001F3CC\U0001F3FB",
		"\U0001F574\U0001F3FB",
		"\U0001F575\U0001F3FB",
		"\U0001F590\U0001F3FB",
	}, "")

	flagPairs := strings.Join([]string{
		"\U0001F1FA\U0001F1F8",
		"\U0001F1EF\U0001F1F5",
		"\U0001F1EC\U0001F1E7",
		"\U0001F1E9\U0001F1EA",
		"\U0001F1EB\U0001F1F7",
		"\U0001F1E8\U0001F1E6",
	}, "")
	flagTriplet := "\U0001F1FA\U0001F1F8\U0001F1EF"
	flagLone := "\U0001F1FA"

	tagFlags := strings.Join([]string{
		"\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F",
		"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F",
		"\U0001F3F4\U000E0067\U000E0062\U000E0077\U000E006C\U000E0073\U000E007F",
	}, "")

	var keycaps strings.Builder
	for _, d := range "0123456789#*" {
		keycaps.WriteRune(d)
		keycaps.WriteString("\uFE0F\u20E3")
	}
	keycapBare := "1\u20E3"

	zwjSeqs := strings.Join([]string{
		"\U0001F468\u200D\U0001F4BB",
		"\U0001F469\u200D\U0001F4BB",
		"\U0001F468\u200D\U0001F469\u200D\U0001F467\u200D\U0001F466",
		"\U0001F3F3\uFE0F\u200D\U0001F308",
		"\U0001F3F4\u200D\u2620\uFE0F",
		"\U0001F469\U0001F3FD\u200D\u2764\uFE0F\u200D\U0001F468\U0001F3FF",
		"\U0001F408\u200D\u2B1B",
		"\u2764\uFE0F\u200D\U0001F525",
	}, "")

	mode2027Sample := "\U0001F468\u200D\U0001F4BB" + "\u2764\uFE0F" + "\u261D\U0001F3FB"

	var harakat strings.Builder
	for r := '\u064B'; r <= '\u0652'; r++ {
		harakat.WriteRune('\u0644')
		harakat.WriteRune(r)
	}
	arPresA := "\uFB50"
	arPresB := "\uFE8D\uFE91\uFE97\uFEA9\uFEB3\uFEDD\uFEE0"

	bidiCtrls := []rune{
		'\u200E', '\u200F', '\u061C', '\u202A', '\u202B', '\u202C',
		'\u202D', '\u202E', '\u2066', '\u2067', '\u2068', '\u2069',
	}
	var bidiRow strings.Builder
	for i, r := range bidiCtrls {
		c := pipeColor
		if i%2 == 1 {
			c = pipeAlt
		}
		bidiRow.WriteString(c + "|" + reset)
		bidiRow.WriteRune(r)
	}
	bidiRow.WriteString(pipeColor + "|" + reset)

	invisibles := []rune{
		'\u200B', '\u200C', '\u200D', '\u2060', '\u00AD', '\uFEFF',
		'\u034F', '\u180E', '\uFE00', '\uFE0D', '\U000E0100',
	}
	var invRow strings.Builder
	for i, r := range invisibles {
		if i > 0 {
			invRow.WriteByte(' ')
		}
		invRow.WriteByte('A')
		invRow.WriteRune(r)
		invRow.WriteByte('B')
	}

	return []string{
		rulerColor + "11:EB" + sep("|") + rulerColor + "123456789012345678901234567890123" + sep("|"),
		lbl("bare ") + sep("|") + bare.String() + sep("|"),
		lbl("vs15 ") + sep("|") + vs15.String() + sep("|"),
		lbl("vs16 ") + sep("|") + vs16.String() + sep("|"),
		lbl("tone ") + sep("|") + stdTones + sep("|") + textDefaultTones + sep("|"),
		lbl("flags") + sep("|") + flagPairs + sep("|") + flagTriplet + sep("|") + flagLone + sep("|") + tagFlags + sep("|"),
		lbl("keys ") + sep("|") + keycaps.String() + sep("|") + keycapBare + sep("|"),
		lbl("zwj  ") + sep("|") + zwjSeqs + sep("|"),
		lbl("2027 ") + sep("|") + noteColor + "l:" + reset + mode2027Of + mode2027Sample + mode2027On + sep("|") + noteColor + "h:" + reset + mode2027Sample + sep("|"),
		lbl("he   ") + sep("|") + "שלום" + sep("|") + "שָׁלוֹם" + sep("|") + "אֱלֹהִים" + sep("|"),
		lbl("mixed") + sep("|") + "Hi שלום 123 (abc)" + sep("|") + noteColor + "2501h:" + reset + mode2501On + "שלום" + mode2501Of + sep("|"),
		lbl("ar   ") + sep("|") + "السلام عليكم" + sep("|") + "لا" + sep("|") + "ت\u0640طويل" + sep("|") + "ل\u064E" + sep("|"),
		lbl("arPF ") + sep("|") + harakat.String() + sep("|") + arPresA + sep("|") + arPresB + sep("|"),
		lbl("th/lo") + sep("|") + "ภาษาไทย" + sep("|") + "ผู้ใหญ่" + sep("|") + "น้ำ" + sep("|") + "ຫນັງສື" + sep("|"),
		lbl("ti/kh") + sep("|") + "བོད་སྐད།" + sep("|") + "ភាសាខ្មែរ" + sep("|") + "မြန်မာ" + sep("|"),
		lbl("bidi ") + bidiRow.String() + noteColor + " 12ctl",
		lbl("inv  ") + sep("|") + invRow.String() + sep("|"),
		lbl("kitty") + sep("|") + "\U0010EEEE\u0305\u0305" + sep("|") + csi + "38;5;42;58;5;196m\U0010EEEE\u0305\u030D" + reset + sep("|") + noteColor + " U+10EEEE stub",
	}
}

func main() {
	var out strings.Builder

	// Draw wide-chars-graphemes-and-eaw FIRST at (0,0) so row 10's \r\u0301X stays at col 0.
	emitBlockAt(&out, buildWideCharsGraphemesEAW(), 0, 0)

	// Draw emoji-bidi-and-invisibles at (row 0..17, col 40..79).
	out.WriteString(mode2027On)
	emitBlockAt(&out, buildEmojiBidiInvisibles(), 0, 40)

	// Restore modes and reset SGR before exit (no trailing CRLF).
	out.WriteString(mode2501Of + mode2027On + reset)
	if _, err := os.Stdout.WriteString(out.String()); err != nil {
		fmt.Fprintf(os.Stderr, "write stdout: %v\n", err)
		os.Exit(1)
	}
}
