//go:build ignore

// edge-global-modes.go emits an 80x24 VT escape-sequence stream covering
// Category 13 (terminal-global modes, resets, OSC palette/default colors,
// DECALN, mostFrequentBG tie-break region, and single-cursor state).
//
// Kept standalone because RIS clears the screen (and resets Mode 2027), DECALN
// fills the grid with 'E', OSC 4/10/11/12 mutate global palette/defaults,
// DECSCNM affects the whole screen, and there is only one cursor.
package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	esc   = "\x1b"
	csi   = esc + "["
	osc   = esc + "]"
	bel   = "\x07"
	st    = esc + "\\"
	reset = csi + "0m"

	screenCols = 80
	screenRows = 24
	innerCol   = 3  // leaves cols 1..2 as untouched DECALN 'E' border
	innerWidth = 76 // leaves cols 79..80 as untouched DECALN 'E' border
)

func cup(buf *strings.Builder, row, col int) {
	fmt.Fprintf(buf, "%s%d;%dH", csi, row, col)
}

func padASCII(s string) string {
	n := utf8.RuneCountInString(s)
	if n >= innerWidth {
		return s
	}
	return s + strings.Repeat(" ", innerWidth-n)
}

func clearInnerRow(buf *strings.Builder, row int) {
	cup(buf, row, innerCol)
	buf.WriteString(strings.Repeat(" ", innerWidth))
}

func writeInnerRow(buf *strings.Builder, row int, s string) {
	cup(buf, row, innerCol)
	buf.WriteString(padASCII(s))
}

func writeBoxLine(buf *strings.Builder, row int, content string) {
	inner := innerWidth - 4 // "│ " + content + " │"
	n := utf8.RuneCountInString(content)
	if n < inner {
		content += strings.Repeat(" ", inner-n)
	}
	writeInnerRow(buf, row, "│ "+content+" │")
}

func centerIn(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	left := (width - n) / 2
	right := width - n - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func main() {
	var b strings.Builder

	// 1. RIS (ESC c): full terminal reset (also resets DEC Mode 2027 in ghostty-svg).
	b.WriteString(esc + "c")

	// 2. DECALN (ESC # 8): fill the entire 80x24 grid with 'E'.
	b.WriteString(esc + "#8")

	// 3. Draw Row 7 BEFORE re-enabling ?2027h to reproduce the RIS Mode 2027 reset bug.
	emojiSeqs := []string{
		"👨\u200d💻",
		"🇺🇸",
		"❤️",
		"👩🏽\u200d❤️\u200d👨🏿",
	}
	slotCols := []int{25, 32, 39, 44}

	clearInnerRow(&b, 7)
	cup(&b, 7, innerCol)
	b.WriteString("  After RIS (?2027l):")
	for i, seq := range emojiSeqs {
		cup(&b, 7, slotCols[i])
		b.WriteByte('|')
		b.WriteString(seq)
		b.WriteByte('|')
	}
	cup(&b, 7, 57)
	b.WriteString("<- splits (4/4/1/9)")

	// 4. Re-enable DEC Mode 2027 and print the exact same sequences on Row 8.
	b.WriteString(csi + "?2027h")
	clearInnerRow(&b, 8)
	cup(&b, 8, innerCol)
	b.WriteString("  After ?2027h (on) :")
	for i, seq := range emojiSeqs {
		cup(&b, 8, slotCols[i])
		b.WriteByte('|')
		b.WriteString(seq)
		b.WriteByte('|')
	}
	cup(&b, 8, 57)
	b.WriteString("<- 1 cell (2/2/2/2)")

	// 5. DECSTR (CSI ! p): soft terminal reset test.
	b.WriteString(csi + "1;3;4;7;31;42m")
	b.WriteString(esc + "(0")
	b.WriteString(csi + "5;15r")
	b.WriteString(csi + "?6h")
	b.WriteString(csi + "?7l")
	b.WriteString(csi + "4h")
	b.WriteString(csi + "!p")
	writeInnerRow(&b, 9, " 2. DECSTR (CSI ! p): OK  lqk  (plain SGR, ASCII, margins/origin/wrap rst)")

	// 6. Header box (Rows 2..4) and section labels.
	title := "─ Cat 13: global-modes-and-cursor (80x24 standalone) "
	borderTop := "╭" + title + strings.Repeat("─", innerWidth-2-utf8.RuneCountInString(title)) + "╮"
	borderBot := "╰" + strings.Repeat("─", innerWidth-2) + "╯"
	writeInnerRow(&b, 2, borderTop)
	writeBoxLine(&b, 3, "Order: RIS -> DECALN -> ?2027 off/on -> DECSTR -> OSC -> ?5h -> cursor")
	writeInnerRow(&b, 4, borderBot)

	writeInnerRow(&b, 6, " 1. RIS (ESC c) vs DECSET ?2027h (Mode 2027 grapheme clustering bug):")

	// 7. OSC 4 / OSC 104 palette redefinition (drawn with ANSI 1..4 first).
	writeInnerRow(&b, 11, " 3. OSC 4/104 palette (snapshot lookup; #hex, 16-bit rgb:, #RGB, BEL/ST):")
	clearInnerRow(&b, 12)
	cup(&b, 12, innerCol+4)
	b.WriteString("c1:#ff00ff " + csi + "31mAb" + csi + "41m  " + reset)
	b.WriteString("  c2:104rst " + csi + "32mAb" + csi + "42m  " + reset)
	b.WriteString("  c3:rgb16 " + csi + "33mAb" + csi + "43m  " + reset)
	b.WriteString("  c4:#F80/ST " + csi + "34mAb" + csi + "44m  " + reset)

	b.WriteString(osc + "4;1;#ff00ff" + bel)
	b.WriteString(osc + "4;2;#ff0000" + bel)
	b.WriteString(osc + "4;3;rgb:0000/ffff/8888" + bel)
	b.WriteString(osc + "4;4;#F80" + st)
	b.WriteString(osc + "104;2" + bel)

	// 8. OSC 10 / 11 / 12 default fg/bg/cursor colors (+ 110/111/112 reset check).
	writeInnerRow(&b, 13, " 4. OSC 10/11/12 (+110-112 rst): fg=#e6edf3 bg=#121826 cur=#f59e0b")
	b.WriteString(osc + "10;#ff5555" + bel)
	b.WriteString(osc + "11;#005500" + bel)
	b.WriteString(osc + "12;#00ffff" + bel)
	b.WriteString(osc + "110" + bel)
	b.WriteString(osc + "111" + bel)
	b.WriteString(osc + "112" + bel)
	b.WriteString(osc + "10;#e6edf3" + bel)
	b.WriteString(osc + "11;#121826" + bel)
	b.WriteString(osc + "12;#f59e0b" + bel)

	// 9. DECSCNM (?5h) reverse-video screen mode & DECCOLM (?3h) note.
	writeInnerRow(&b, 14, " 5. DECSCNM (?5h): ON (ghostty-svg ignores; xterm/vte/foot invert screen)")
	writeInnerRow(&b, 15, " 6. DECCOLM (?3h): note only - NOT emitted (clears screen; fixed 80x24)")

	// 10. mostFrequentBG 50/50 tie-break region (36 vs 36 explicit BG cells).
	writeInnerRow(&b, 17, " 7. mostFrequentBG 50/50 tie-break region (36 vs 36 explicit BG cells):")
	clearInnerRow(&b, 18)
	cup(&b, 18, innerCol+2)
	b.WriteString(csi + "38;2;230;237;243;48;2;30;58;95m")
	b.WriteString(centerIn("#1e3a5f (36 cells)", 36))
	b.WriteString(csi + "38;2;230;237;243;48;2;95;30;58m")
	b.WriteString(centerIn("#5f1e3a (36 cells)", 36))
	b.WriteString(reset)
	writeInnerRow(&b, 19, "    (screen bg=#121826 wins; region tie lowest-RGB: #1e3a5f < #5f1e3a)")

	// 11. Single-cursor section: wide styled target '漢' at row 22, col 44.
	writeInnerRow(&b, 21, " 8. DECTCEM (?25h) + DECSCUSR 0..7 + DECSET 12 (?12h) -> final 2 (block):")
	clearInnerRow(&b, 22)
	cup(&b, 22, innerCol)
	const cursorPrefix = "    cursor rests on styled wide char -> ["
	b.WriteString(cursorPrefix)
	cursorTargetCol := innerCol + utf8.RuneCountInString(cursorPrefix) // col 44
	b.WriteString(csi + "1;38;2;0;255;255;48;2;59;45;110m")
	b.WriteString("漢")
	b.WriteString(reset)
	b.WriteString("]  (ghostty-svg omits cursor)")

	// Enable DECSCNM (?5h) after DECSTR so it remains active at exit.
	b.WriteString(csi + "?5h")

	// Exercise DECSCUSR 0..7 progression, enable DECSET 12 (blink), leave cursor
	// visible (?25h) with steady block shape (DECSCUSR 2) on wide styled '漢'.
	for shape := 0; shape <= 7; shape++ {
		fmt.Fprintf(&b, "%s%d q", csi, shape)
	}
	b.WriteString(csi + "?12h")
	b.WriteString(csi + "2 q")
	b.WriteString(csi + "?25h")

	// Position cursor cleanly on '漢' with no trailing newline/scroll.
	b.WriteString(reset)
	cup(&b, 22, cursorTargetCol)

	if _, err := os.Stdout.WriteString(b.String()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
