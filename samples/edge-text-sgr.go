//go:build ignore

// edge-text-sgr.go packs four cell-local 80x24 edge-case categories:
//   - (col  0..39, row  0..11): invalid-utf8-c0-c1-and-parser (40x12, drawn FIRST)
//   - (col  0..37, row 12..23): sgr-underlines (38x12)
//   - (col 40..79, row  0..10): ascii-svg-escaping (40x11)
//   - (col 40..77, row 11..23): sgr-text-attributes (38x13)
//
// Fill: (40*12 + 38*12 + 40*11 + 38*13) / (80*24) = 1870 / 1920 = 97.4%.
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
	st    = esc + "\\"
	bel   = "\x07"
	reset = csi + "0m"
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

// --- Category 2: invalid-utf8-c0-c1-and-parser (40x12 @ 0,0) ---

func buildInvalidUTF8Parser() string {
	var b strings.Builder

	const (
		hdr   = csi + "1;36m"
		lbl   = csi + "36m"
		okTag = csi + "32mOK" + reset
	)

	writeRow := func(s string) {
		b.WriteString(s)
		b.WriteString(reset)
		b.WriteString("\r\n")
	}

	// Row 0 (37 cols): Title header.
	b.WriteString(cup(1, 1))
	writeRow(hdr + "-- invalid utf8 / c0 / c1 / parser --")

	// Row 1 (19 cols): Markus Kuhn invalid UTF-8 #1: bare continuation, 0xFE,
	// 0xFF, and truncated 2/3/4-byte sequences.
	writeRow(lbl + "u8a:" + reset +
		"|\x80" +
		"|\xfe" +
		"|\xff" +
		"|\xc2" +
		"|\xe2\x82" +
		"|\xf0\x9f\x98" +
		"|" + okTag)

	// Row 2 (35 cols): Markus Kuhn invalid UTF-8 #2: overlong encodings,
	// UTF-16 lone surrogates, and >U+10FFFF.
	writeRow(lbl + "u8b:" + reset +
		"|\xc0\xaf" +
		"|\xc0\x80" +
		"|\xe0\x80\xaf" +
		"|\xf0\x80\x80\xaf" +
		"|\xed\xa0\x80" +
		"|\xed\xbf\xbf" +
		"|\xf4\x90\x80\x80" +
		"|" + okTag)

	// Row 3 (20 cols): U+FFFD replacement, XML-illegal BMP nonchars
	// (U+FFFE, U+FFFF), and Unicode nonchars (U+FDD0, U+FDEF, U+1FFFE, U+10FFFF).
	writeRow(lbl + "nc:" + reset +
		"|\xef\xbf\xbd" +
		"|\xef\xbf\xbe" +
		"|\xef\xbf\xbf" +
		"|\xef\xb7\x90" +
		"|\xef\xb7\xaf" +
		"|\xf0\x9f\xbf\xbe" +
		"|\xf4\x8f\xbf\xbf" +
		"|" + okTag)

	// Row 4 (18 cols): C0 controls 0x00-0x1F (NUL, SOH-ACK, BEL, DLE-ETB, EM,
	// FS-US, BS, VT, FF). VT and FF drop 'v' at (r5,c11) and 'f' at (r5,c14),
	// then CUU steps back to row 4. (SO/SI, CAN/SUB, ESC are on row 10; HT is
	// covered by edge-cursor-margins.go; CR/LF are row terminators.)
	writeRow(lbl + "c0:" + reset +
		"|\x00\x01\x02\x03\x04\x05\x06\x07" +
		"|\x10\x11\x12\x13\x14\x15\x16\x17\x19" +
		"|\x1c\x1d\x1e\x1f" +
		"|AB\x08C" +
		"|V\x0bv\x1b[1A" +
		"|F\x0cf\x1b[1A" +
		"|" + okTag)

	// Row 5 (38 cols): Brackets around VT/FF landing cells (r5,c11 and r5,c14),
	// followed by all 32 UTF-8 C1 controls (U+0080-U+009F) and UTF-8 C1
	// attached inside grapheme clusters.
	var utf8C1 strings.Builder
	for r := rune(0x80); r <= 0x9f; r++ {
		utf8C1.WriteRune(r)
	}
	writeRow(lbl + "vtff:" + reset +
		"     " +
		"[" + "\x1b[C" + "]" +
		"[" + "\x1b[C" + "]" +
		"  " +
		lbl + "c1u:" + reset +
		"|" + utf8C1.String() +
		"|A\u0085B C\u009bD E\u0084F G\u008dH" +
		"|" + okTag)

	// Row 6 (40 cols exact): All 32 raw 8-bit C1 bytes (0x80-0x9F).
	var rawC1 strings.Builder
	for c := 0x80; c <= 0x9f; c++ {
		rawC1.WriteByte(byte(c))
	}
	writeRow(lbl + "c1r:" + reset + "|" + rawC1.String() + "|" + okTag)

	// Row 7 (23 cols): Raw 8-bit C1 IND (0x84), NEL (0x85), RI (0x8D), and
	// CSI (0x9B) — verifies they decode as U+FFFD rather than executing.
	writeRow(lbl + "c1x:" + reset + "|A\x84B\x85C\x8dD\x9b31mR\x9b0m|" + okTag)

	// Row 8 (27 cols): 7-bit ESC C1 equivalents: SS2 (N), SS3 (O), SPA (V),
	// EPA (W), DECID (Z), ST (\), CSI ([), HTS (H, immediately cleared with
	// TBC 0 at col 20), IND (D, drops 'd' at r9,c22), RI (M, back to r8,c23),
	// and ends with NEL (ESC E) to transition to row 9 col 0.
	b.WriteString(lbl + "e7a:" + reset +
		"|\x1bNA" +
		"|\x1bOB" +
		"|\x1bVP" +
		"|\x1bWQ" +
		"|\x1bZR" +
		"|\x1b\\S" +
		"|\x1b[32mC" + reset +
		"|H\x1bH\x1b[0g" +
		"|D\x1bDd\x1bMu" +
		"|" + okTag +
		reset + "\x1bE")

	// Row 9 (27 cols): 7-bit ESC string introducers DCS (P), SOS (X), OSC (]),
	// PM (^), APC (_), plus bracket around the IND landing cell 'd' at (r9,c22).
	writeRow(lbl + "e7b:" + reset +
		"|\x1bPIGND\x1b\\" +
		"|\x1bXIGNS\x1b\\" +
		"|\x1b]9999;IGNO\x1b\\" +
		"|\x1b^IGNP\x1b\\" +
		"|\x1b_IGNA\x1b\\" +
		"|" + okTag +
		"      " + lbl + "in:" + reset + "[\x1b[C]|" + okTag)

	// Row 10 (25 cols): Parser recovery — CAN (0x18) & SUB (0x1A) mid-CSI and
	// mid-OSC, ESC canceling incomplete CSI/OSC/DCS, and SO/SI inside CSI
	// (SO leaves GL=G1 ASCII; SI immediately restores GL=G0).
	writeRow(lbl + "rec:" + reset +
		"|\x1b[31\x18A" +
		"|\x1b[31\x1aB" +
		"|\x1b]0;LEAK1\x18C" +
		"|\x1b]0;LEAK2\x1aD" +
		"|\x1b[31\x1b[0mE" +
		"|\x1b]0;LEAK3\x1b[0mF" +
		"|\x1bP+qLEAK4\x1b[0mG" +
		"|\x1b[3\x0e1mH\x0f" + reset +
		"|\x1b[3\x0f2mI" + reset +
		"|" + okTag)

	// Row 11 (21 cols): OSC 133;A at col 0, huge CSI param, 30-param CSI,
	// XTGETTCAP, DECRQSS, OSC 9999, OSC 52, and Kitty graphics APC stub.
	var params30 strings.Builder
	for i := 1; i <= 30; i++ {
		if i > 1 {
			params30.WriteByte(';')
		}
		fmt.Fprintf(&params30, "%d", i)
	}
	b.WriteString("\x1b]133;A\x1b\\" +
		lbl + "133:" + reset +
		"|\x1b[999999999mG" + reset +
		"|\x1b[" + params30.String() + "mH" + reset +
		"|\x1bP+q544e\x1b\\t" +
		"|\x1bP$qm\x1b\\q" +
		"|\x1b]9999;LEAK9\x1b\\9" +
		"|\x1b]52;c;LEAK5\x1b\\5" +
		"|\x1b_Ga=q,t=d;AAAA\x1b\\k" +
		"|" + okTag +
		reset)

	return b.String()
}

// --- Category 4: sgr-underlines (38x12 @ 0,12) ---

func buildSGRUnderlines() []string {
	var rows []string

	// Row 1 (36 cols): All 6 underline styles (4:0..4:5) plus SGR 4 and SGR 21.
	rows = append(rows, strings.Join([]string{
		"Styles:",
		csi + "4:1;4:0m4:0" + reset,
		csi + "4m4" + reset,
		csi + "4:1m4:1" + reset,
		csi + "21m21" + reset,
		csi + "4:2m4:2" + reset,
		csi + "4:3m4:3" + reset,
		csi + "4:4m4:4" + reset,
		csi + "4:5m4:5" + reset,
	}, " "))

	// Row 2 (38 cols): Style transitions, invalid subparams (4:6, 4:99), and
	// semicolon-vs-colon trap (4;3 = single underline + italic, NOT curly).
	rows = append(rows, strings.Join([]string{
		"T:",
		csi + "4:3mcc" + csi + "4:0m0" + reset,
		csi + "4:3mcc" + csi + "24m24" + reset,
		csi + "21mdd" + csi + "4:0m0" + reset,
		csi + "21mdd" + csi + "24m24" + reset,
		csi + "4:4moo" + csi + "4:1mss" + reset,
		csi + "4:6m4:6" + reset,
		csi + "4:99m4:99" + reset,
		csi + "4;3m4;3" + reset,
	}, " "))

	// Row 3 (38 cols): SGR 58/59 underline color formats and reset (59 keeps SGR 4).
	rows = append(rows, strings.Join([]string{
		"58:",
		csi + "4;58;5;208m;5;" + reset,
		csi + "4;58:5:46m:5:" + reset,
		csi + "4;58;2;255;0;255m;2;rgb" + reset,
		csi + "4;58:2::255:200:0m:2::rgb" + reset,
		csi + "4;58:2:0:0:220:255m:2:0:rgb" + csi + "59m 59" + reset,
	}, " "))

	// Row 4 (37 cols): Subtle RGB underline gradient across 28 cells
	// (delta +3/+3/-3 per cell; catches VTE 4+5+4 bit quantization).
	const gradChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ01"
	var grad strings.Builder
	grad.WriteString("Grad454: ")
	grad.WriteString(csi + "4;38;5;248m")
	for i := range len(gradChars) {
		r := 172 + i*3
		g := 100 + i*3
		b := 252 - i*3
		fmt.Fprintf(&grad, "%s58:2::%d:%d:%dm%c", csi, r, g, b, gradChars[i])
	}
	grad.WriteString(reset)
	rows = append(rows, grad.String())

	// Row 5 (34 cols): Reset interactions (24->4, 39, 0, 32, 53).
	rows = append(rows, strings.Join([]string{
		"R:",
		"24>4:" + csi + "4;58:2::255:0:0ma" + csi + "24mb" + csi + "4mc" + reset,
		"39:" + csi + "4;33;58:2::255:0:0ma" + csi + "39mb" + reset,
		"0:" + csi + "4;58:2::255:0:0ma" + reset + csi + "4mb" + reset,
		"32:" + csi + "4;58:2::255:0:0ma" + csi + "32mb" + reset,
		"53:" + csi + "4;53;32;58:2::255:0:0mab" + reset,
	}, " "))

	// Row 6 (34 cols): Reverse (7) with explicit 58 vs default ul,
	// plus underline on spaces vs unwritten gaps (CSI 1C) vs NBSP.
	rows = append(rows, ""+
		"7:"+
		csi+"7;4;32;44;58:2::255:80:0m58"+reset+" "+
		csi+"7;4;32;44mfg"+reset+"  "+
		"s:"+csi+"4;44;58:2::255:120:0ma   z"+reset+" "+
		"1C:"+csi+"4;44;58:2::255:120:0ma"+csi+"1C"+csi+"1C"+csi+"1Cz"+reset+" "+
		"nb:"+csi+"4;44;58:2::255:120:0ma\u00a0\u00a0\u00a0z"+reset)

	// Row 7 (38 cols): Curly wave (4:3) continuity + faint curly.
	rows = append(rows, ""+
		"4:3:"+csi+"4:3;58:2::255:90:90m0123456789abcdefgh"+reset+" "+
		"2:"+csi+"2;4:3;58:2::255:90:90m0123456789abc"+reset)

	// Row 8 (37 cols): Dotted (4:4) & dashed (4:5) seam continuity.
	rows = append(rows, ""+
		"4:4:"+csi+"4:4;58:2::100:220:255m0123456789abcd"+reset+" "+
		"4:5:"+csi+"4:5;58:2::255:210:80m0123456789abcd"+reset)

	// Row 9 (36 cols): Wide chars with all 5 underline styles, strike, overline, combined.
	rows = append(rows, strings.Join([]string{
		"W:",
		csi + "4:1;58:2::255:100:100m漢字" + reset,
		csi + "4:2;58:2::255:200:80m漢字" + reset,
		csi + "4:3;58:2::120:255:120m漢字" + reset,
		csi + "4:4;58:2::100:200:255m漢字" + reset,
		csi + "4:5;58:2::220:140:255m漢字" + reset,
		csi + "9;38;5;214m日" + reset,
		csi + "53;38;5;81m日" + reset,
		csi + "4:2;9;53;38;5;255;58:2::255:80:80m日" + reset,
	}, " "))

	// Row 10 (37 cols): Wide chars with faint (2) + underline/strike/overline.
	rows = append(rows, strings.Join([]string{
		"WF:",
		csi + "2;4:1;58:2::255:100:100m漢字" + reset,
		csi + "2;4:2;58:2::255:200:80m漢字" + reset,
		csi + "2;4:3;58:2::120:255:120m漢字" + reset,
		csi + "2;4:4;58:2::100:200:255m漢字" + reset,
		csi + "2;4:5;58:2::220:140:255m漢字" + reset,
		csi + "2;9;38;5;214m日" + reset,
		csi + "2;53;38;5;81m日" + reset,
		csi + "2;4:3;9;53;58:2::255:80:80m日" + reset,
	}, " "))

	// Row 11 (38 cols): Combined 4:2;9;53 (plus 4:3 and 4:1) on descenders/ascenders.
	rows = append(rows, strings.Join([]string{
		"4:2;9;53:" + csi + "4:2;9;53;38;2;255;255;255;48;2;30;45;95;58:2::255:90:90mgjpqyÅÉ" + reset,
		"4:3:" + csi + "4:3;9;53;38;2;255;230;120;48;2;75;25;65;58:2::0:240:255mgjpqyÅÉ" + reset,
		"4:1:" + csi + "4:1;9;53;38;2;120;255;140;48;2;60;30;20;58:2::255:120:255mgjpqy" + reset,
	}, " "))

	// Row 12 (38 cols): Invalid subparams after active curly, style overrides, bottom-edge 4:3.
	rows = append(rows, strings.Join([]string{
		"E:",
		"c6:" + csi + "4:3;58:2::255:110:110ma" + csi + "4:6mb" + reset,
		"c9:" + csi + "4:3;58:2::255:110:110ma" + csi + "4:99mb" + reset,
		"2;4:" + csi + "4:2;4mab" + reset,
		"4;21:" + csi + "4;21mab" + reset,
		"4:3:" + csi + "4:3;58:2::255:90:90m0123" + reset,
	}, " "))

	return rows
}

// --- Category 1: ascii-svg-escaping (40x11 @ 40,0) ---

const (
	styleHeader = csi + "1;38;2;137;180;250;48;2;30;36;54m"
	styleLabel  = csi + "38;2;148;163;184m"
	styleDim    = csi + "38;2;127;132;156m"
	styleMatrix = csi + "38;2;226;232;240;48;2;32;38;52m"
	styleXMLHit = csi + "1;38;2;17;24;39;48;2;249;226;175m"
	styleMarker = csi + "38;2;148;226;213m"
	styleGapBG  = csi + "38;2;248;250;252;48;2;49;66;110m"
	styleHazard = csi + "38;2;250;179;135m"
	styleLink   = csi + "4;38;2;137;180;250m"
)

func isXMLSpecial(b byte) bool {
	switch b {
	case '<', '>', '&', '"', '\'':
		return true
	default:
		return false
	}
}

func formatASCIIRange(start, end byte) string {
	var b strings.Builder
	b.WriteString(styleLabel)
	fmt.Fprintf(&b, "%02X |", start)
	for c := int(start); c <= int(end); c++ {
		ch := byte(c)
		if isXMLSpecial(ch) {
			b.WriteString(styleXMLHit)
		} else {
			b.WriteString(styleMatrix)
		}
		b.WriteByte(ch)
	}
	b.WriteString(reset)
	b.WriteString(styleLabel)
	fmt.Fprintf(&b, "| %02X", end)
	b.WriteString(reset)
	return b.String()
}

func formatHighlightedASCII(s, baseStyle string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if isXMLSpecial(ch) {
			b.WriteString(styleXMLHit)
			b.WriteByte(ch)
			b.WriteString(reset)
		} else if ch == ' ' {
			b.WriteString(reset)
			b.WriteByte(ch)
		} else {
			b.WriteString(baseStyle)
			b.WriteByte(ch)
		}
	}
	b.WriteString(reset)
	return b.String()
}

func oscTitle(code int, title, term string) string {
	return fmt.Sprintf("%s]%d;%s%s", esc, code, title, term)
}

func osc8Link(params, uri, text, term string) string {
	return fmt.Sprintf("%s]8;%s;%s%s%s%s%s%s]8;;%s", esc, params, uri, term, styleLink, text, reset, esc, term)
}

func buildASCIISVGEscaping() []string {
	longURI := "https://example.com/LONGURI/" + strings.Repeat("a", 2100)

	titles := oscTitle(0, `OSC0_BEL_CANARY<>&"'`, bel) +
		oscTitle(0, `OSC0_ST_CANARY<>&"'`, st) +
		oscTitle(2, `OSC2_BEL_CANARY<>&"'`, bel) +
		oscTitle(2, `OSC2_ST_CANARY<>&"'`, st)

	return []string{
		// Row 0 (40 cols): Header
		styleHeader + "=== ASCII & SVG Escaping (0x20-0x7F) ===" + reset,

		// Rows 1-3 (40, 40, 39 cols): All 95 printable ASCII characters 0x20-0x7E
		formatASCIIRange(0x20, 0x3F),
		formatASCIIRange(0x40, 0x5F),
		formatASCIIRange(0x60, 0x7E),

		// Row 4 (34 cols): DEL (0x7F) between markers (1-col advance, stripped)
		styleLabel + "DEL: " +
			styleMarker + "[" + styleGapBG + "A\x7fB" + reset + styleMarker + "] " +
			styleMarker + "[" + styleGapBG + "C\x7f\x7fD" + reset + styleMarker + "] " +
			styleDim + "(0x7F adv/strip)" + reset,

		// Row 5 (38 cols): Leading, consecutive, and trailing 0x20 spaces
		styleLabel + "SPC: " +
			styleMarker + "[" + styleGapBG + "  a   b  " + reset + styleMarker + "] " +
			styleMarker + "[" + styleGapBG + "   " + reset + styleMarker + "] " +
			styleMarker + "[" + styleGapBG + "x" + reset + styleMarker + "] " +
			styleLabel + "trail:" + styleGapBG + "     " + reset,

		// Row 6 (33 cols): XML/SVG metacharacters & comment/CDATA hazards
		styleLabel + "XML: " + formatHighlightedASCII(`< > & " ' /> <!-- -- --> ]]>`, styleHazard),

		// Row 7 (39 cols): Processing-instruction, entity-like, and punctuation hazards
		styleLabel + "ENT: " + styleHazard + "<?xml?> &lt; &amp; &#0; % {} \\ ` /" + reset,

		// Row 8 (36 cols): OSC 0/2 title hazards (payloads emitted before label)
		titles + styleLabel + "OSC0/2: " + styleDim + `title <>&"' (BEL+ST) no leak` + reset,

		// Row 9 (34 cols): OSC 8 hyperlinks — ST, BEL, id= grouping, hazard URI/id
		styleLabel + "OSC8a: " +
			osc8Link("", "https://example.com/OSC8_ST_CANARY", "ST", st) + " " +
			osc8Link("", "https://example.com/OSC8_BEL_CANARY", "BEL", bel) + " " +
			osc8Link("id=grp1", "https://example.com/OSC8_GRP_CANARY", "G1", st) + " " +
			osc8Link("id=grp1", "https://example.com/OSC8_GRP_CANARY", "G2", st) + " " +
			osc8Link(`id=h1&<>"'`, `https://example.com/OSC8_ESC_CANARY?a=1&b="x"&c='y'&d=<z>`, "ESC", st) + " " +
			styleDim + `(id,&"'<>)` + reset,

		// Row 10 (38 cols): OSC 8 special schemes, >2083B URI, and unclosed link
		// closed cleanly before continuing.
		styleLabel + "OSC8b: " +
			styleDim + "(>2083B) " +
			osc8Link("", "javascript:OSC8_JS_CANARY(1)", "JS", st) + " " +
			osc8Link("", "file:///OSC8_FILE_CANARY", "FILE", st) + " " +
			osc8Link("", "mailto:OSC8_MAIL_CANARY@example.com?subject=x&body=<y>", "MAIL", st) + " " +
			osc8Link("", longURI, "LONG", st) + " " +
			esc + "]8;;https://example.com/OSC8_UNCLOSED_CANARY" + st +
			styleLink + "UNCL" + reset +
			esc + "]8;;" + st + reset,
	}
}

// --- Category 3: sgr-text-attributes (38x13 @ 40,11) ---

func sgr(params, text string) string {
	return csi + params + "m" + text + reset
}

func bfGroup(color string) string {
	base := ""
	if color != "" {
		base = csi + color + "m"
	}
	var b strings.Builder
	b.WriteString(base + "0" + reset)
	b.WriteString(base + csi + "1m1" + reset)
	b.WriteString(base + csi + "2m2" + reset)
	b.WriteString(base + csi + "1;2m+" + reset)
	b.WriteString(base + csi + "1m" + csi + "2m>" + reset)
	b.WriteString(base + csi + "2m" + csi + "1m<" + reset)
	b.WriteString(base + csi + "1;2m" + csi + "22m-" + reset)
	return b.String()
}

func buildSGRTextAttributes() []string {
	return []string{
		// Row 1 (38 cols): header
		sgr("1", "SGR Text Attributes") + " (core,rare,combos)",

		// Row 2 (38 cols): core SGR 1–9, 53, and 0 reset after multi-flag cell
		"Core: " +
			sgr("1", "Bd") + " " +
			sgr("2", "Ft") + " " +
			sgr("3", "It") + " " +
			sgr("4", "Ul") + " " +
			sgr("5", "B5") + " " +
			sgr("6", "B6") + " " +
			sgr("7", "Rv") + " " +
			sgr("8", "Cn") + " " +
			sgr("9", "St") + " " +
			sgr("53", "Ov") + " " +
			sgr("1;3;4;7;9;53", "!") + "0",

		// Row 3 (37 cols): selective off codes 22, 23, 24, 25, 27
		"Off1: " +
			"22:" + csi + "1;2;3mBF" + csi + "22m." + reset + " " +
			"23:" + csi + "1;3mI" + csi + "23m." + reset + " " +
			"24:" + csi + "1;4mU" + csi + "24m." + reset + " " +
			"25:" + csi + "1;5;6m56" + csi + "25m." + reset + " " +
			"27:" + csi + "1;7mR" + csi + "27m." + reset,

		// Row 4 (38 cols): selective off 28, 29, 55 + overline combos & 53+58
		"Off2: " +
			"28:" + csi + "1;8mC" + csi + "28m." + reset + " " +
			"29:" + csi + "1;9mX" + csi + "29m." + reset + " " +
			"55:" + csi + "1;53mO" + csi + "55m." + reset + "  " +
			"53:" +
			sgr("53;4", "4") + " " +
			sgr("53;9", "9") + " " +
			sgr("53;4;9", "*") + " " +
			csi + "53m+" + csi + "55m-" + reset + " " +
			sgr("32;53;58;2;255;0;0", "Y"),

		// Row 5 (38 cols): bold+faint interactions (default, ANSI 31, truecolor)
		"BF: " +
			"def:" + bfGroup("") + " " +
			"31:" + bfGroup("31") + " " +
			"rgb:" + bfGroup("38;2;100;200;255"),

		// Row 6 (36 cols): reverse (SGR 7) edge cases & 27 off
		"Rev: " +
			"d:" + sgr("7", "R") + " " +
			"s:" + sgr("31;41;7", "R") + " " +
			"f:" + sgr("2;7", "R") + sgr("32;44;2;7", "F") + " " +
			"b:" + sgr("1;7", "R") + " " +
			"c:" + sgr("8;7", "R") + sgr("33;44;8;7", "C") + " " +
			"7:" + sgr("7;7", "R") + csi + "7m" + csi + "7mR" + reset + " " +
			"27:" + csi + "7m" + csi + "27mN" + reset,

		// Row 7 (37 cols): conceal (SGR 8) + bg/4/9/53/box/block + 28 reveal
		"Con: " +
			"n:" + csi + "8mX" + csi + "28mX" + reset + " " +
			"bg:" + csi + "41;8mX" + csi + "28mX" + reset + " " +
			"u:" + csi + "4;8mX" + csi + "28mX" + reset + " " +
			"s:" + csi + "9;8mX" + csi + "28mX" + reset + " " +
			"o:" + csi + "53;8mX" + csi + "28mX" + reset + " " +
			"g:" + csi + "8m─█" + csi + "28m─█" + reset,

		// Row 8 (37 cols): faint (SGR 2) on text vs box/block vectors vs shades
		"Fnt: " +
			"txt:Ab" + sgr("2", "Ab") + " " +
			"vec:─│┌█" + sgr("2", "─│┌█") + " " +
			"shd:░▒▓" + sgr("2", "░▒▓"),

		// Row 9 (35 cols): rare ECMA-48 / Mintty SGR 20/23, 26/50, 51/52/54, 73/74/75
		"Rare: " +
			"20:" + csi + "20mF" + csi + "23m." + reset + " " +
			"26:" + csi + "26mP" + csi + "50m." + reset + " " +
			"51/2:" + csi + "51mF" + csi + "52mE" + csi + "54m." + reset + " " +
			"73/4:" + csi + "73m^" + csi + "74mv" + csi + "75m." + reset,

		// Row 10 (35 cols): ECMA-48 ideogram lines 60–65
		"Ideo: " +
			"60:" + sgr("60", "0") + " " +
			"61:" + sgr("61", "1") + " " +
			"62:" + sgr("62", "2") + " " +
			"63:" + sgr("63", "3") + " " +
			"64:" + sgr("64", "4") + " " +
			"65:" + csi + "60m" + csi + "65m5" + reset,

		// Row 11 (34 cols): empty, leading-empty, and trailing-empty SGR params
		"Emp: " +
			"[m]:" + csi + "1;3;4;31;44mON" + csi + "mOFF" + reset + " " +
			"[;1;3]:" + csi + "4;9;53;33;41mON" + csi + ";1;3mBI" + reset + " " +
			"[1;]:" + csi + "3;4mX" + csi + "1;mY" + reset,

		// Row 12 (37 cols): combined stress matrix (all flags together + 58 + 8 + 28 + 0)
		"All: " +
			"vis:" + csi + "38;2;255;220;100;48;2;40;60;120;1;2;3;4;5;7;9;53mAbCd" +
			reset + " +58:" +
			csi + "38;2;255;220;100;48;2;40;60;120;1;2;3;4;6;7;9;53;58;2;255;80;180mEf" +
			reset + " +8:" +
			csi + "38;2;255;220;100;48;2;40;60;120;1;2;3;4;6;7;9;53;58;2;255;80;180;8mGh" +
			reset + " 28:" +
			csi + "38;2;255;220;100;48;2;40;60;120;1;2;3;4;6;7;9;53;58;2;255;80;180;8m" + csi + "28mIj" +
			reset + " 0:" +
			csi + "1;2;3;4;7;9;53m" + reset + "Ok",

		// Row 13 (35 cols): descenders & ascenders with 4;9;53 (plus italic subset)
		"Desc(4;9;53): " + sgr("4;9;53", "gjpqy_Q|[]{}()ÅÉÎ") + " " + sgr("3;4;9;53", "gyÅ"),
	}
}

func main() {
	var out strings.Builder

	// Draw invalid-utf8-c0-c1-and-parser FIRST at (0,0) so ESC E / OSC 133;A stay at col 0.
	out.WriteString(buildInvalidUTF8Parser())

	// Draw sgr-underlines at (row 12..23, col 0..37).
	emitBlockAt(&out, buildSGRUnderlines(), 12, 0)

	// Draw ascii-svg-escaping at (row 0..10, col 40..79).
	emitBlockAt(&out, buildASCIISVGEscaping(), 0, 40)

	// Draw sgr-text-attributes at (row 11..23, col 40..77).
	emitBlockAt(&out, buildSGRTextAttributes(), 11, 40)

	out.WriteString(reset)
	if _, err := os.Stdout.WriteString(out.String()); err != nil {
		fmt.Fprintf(os.Stderr, "write stdout: %v\n", err)
		os.Exit(1)
	}
}
