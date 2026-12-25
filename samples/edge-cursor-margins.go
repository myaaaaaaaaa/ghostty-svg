//go:build ignore

// edge-cursor-margins.go adapts cursor-margins-bce-and-editing (Category 12)
// to the full 80x24 terminal grid so every right-margin-sensitive edge case
// genuinely triggers at column 80:
//   - Cursor motion & clamping: CUP/HVP/CUU/CUD/CUF/CUB/CNL/CPL/CHA/VPA/HPA,
//     CUF 99 -> col 80, CUP 99;99 -> (24, 80)
//   - Tab stops: default 8-col HT w/ colored bg, TBC 0/3, HTS, CHT, CBT,
//     wide char before stop, tab at right margin (col 80, no wrap), restore
//   - DECAWM (?7h/?7l), pending wrap (xenl) at col 80 + SGR/CR/BS/CUP,
//     wide char at col 80 (wideSpacerHead + wideSpacerTail w/ 4:3 curly &
//     4:1 single underlines exposing svg.go:307-312), ?7l clip at col 80
//   - BCE with non-default bg (41/42/44/45 & 48;2;...): ED 0/1/2 (ED 2 on alt
//     screen), EL 0/1/2, ECH, IL, DL, SU, SD, and SL/SR probes (SP @ / SP A)
//   - Editing ops: IRM (4h/4l), ICH (@), DCH (P) cutting wide char in half,
//     REP (narrow, wide, after CR/LF, and clipped at col 80 with ?7l)
//   - Scroll regions & origin mode: DECSTBM (15..17) + DECOM (?6h) + IND/RI/
//     SU/SD across full 80 cols with untouched borders; DECLRMM (?69h) +
//     DECSLRM (7..28) wrap/CR/ICH/DCH/IL/DL strictly confined; SCO CSI s/u
//   - DECSCA protected erase: 1"q / 0"q / 2"q, SGR 0 persistence, DECSEL (?2K)
//     and DECSED 0 (?0J) with BCE
//   - VT400 rectangular ops probes: DECFRA/DECCRA/DECERA/DECSERA/DECSACE
//   - Alt screen (?1049h -> ED 2 -> ?1049l) + DECSC/DECRC (ESC 7 / ESC 8)
//
// Target grid: 80x24 cells, zero trailing CRLF, restores all modes/SGR/margins.
package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	width  = 80
	height = 24

	esc   = "\x1b"
	csi   = esc + "["
	reset = csi + "0m"
)

func cup(r, c int) string     { return fmt.Sprintf("%s%d;%dH", csi, r, c) }
func hvp(r, c int) string     { return fmt.Sprintf("%s%d;%df", csi, r, c) }
func cha(c int) string        { return fmt.Sprintf("%s%dG", csi, c) }
func hpa(c int) string        { return fmt.Sprintf("%s%d`", csi, c) }
func vpa(r int) string        { return fmt.Sprintf("%s%dd", csi, r) }
func stbm(t, b int) string    { return fmt.Sprintf("%s%d;%dr", csi, t, b) }
func slrm(l, r int) string    { return fmt.Sprintf("%s%d;%ds", csi, l, r) }
func cuu(n int) string        { return fmt.Sprintf("%s%dA", csi, n) }
func cud(n int) string        { return fmt.Sprintf("%s%dB", csi, n) }
func cuf(n int) string        { return fmt.Sprintf("%s%dC", csi, n) }
func cub(n int) string        { return fmt.Sprintf("%s%dD", csi, n) }
func cnl(n int) string        { return fmt.Sprintf("%s%dE", csi, n) }
func cpl(n int) string        { return fmt.Sprintf("%s%dF", csi, n) }
func ich(n int) string        { return fmt.Sprintf("%s%d@", csi, n) }
func dch(n int) string        { return fmt.Sprintf("%s%dP", csi, n) }
func ech(n int) string        { return fmt.Sprintf("%s%dX", csi, n) }
func il(n int) string         { return fmt.Sprintf("%s%dL", csi, n) }
func dl(n int) string         { return fmt.Sprintf("%s%dM", csi, n) }
func su(n int) string         { return fmt.Sprintf("%s%dS", csi, n) }
func sd(n int) string         { return fmt.Sprintf("%s%dT", csi, n) }
func sl(n int) string         { return fmt.Sprintf("%s%d @", csi, n) }
func sr(n int) string         { return fmt.Sprintf("%s%d A", csi, n) }
func rep(n int) string        { return fmt.Sprintf("%s%db", csi, n) }
func cht(n int) string        { return fmt.Sprintf("%s%dI", csi, n) }
func cbt(n int) string        { return fmt.Sprintf("%s%dZ", csi, n) }
func sgr(codes string) string { return csi + codes + "m" }

func main() {
	var b strings.Builder

	// Clean starting modes (DECLRMM off so CSI s is SCO save).
	b.WriteString(csi + "?6l" + csi + "?69l" + csi + "?7h" + csi + "4l" + csi + "0\"q" + reset)

	// Row 1: ED 1 (BCE 42 green on cols 1..6) + title banner.
	b.WriteString(cup(1, 1))
	b.WriteString("WIPEME<-ED1 CUR/MARG/BCE/EDIT 80x24 (real col-80 wrap/clip/tab/margins/BCE)")
	b.WriteString(cup(1, 6))
	b.WriteString(sgr("42") + csi + "1J" + reset)

	// Row 2: Cursor motion, clamping (CUF 99 -> col 80), and SCO CSI s/u.
	b.WriteString(cup(2, 1) + "CUR:")
	b.WriteString(hvp(2, 5) + "H")
	b.WriteString(cuf(2) + "F")
	b.WriteString(cuf(2) + cub(1) + "B")
	b.WriteString(cud(1) + cuu(1) + "U")
	b.WriteString(cnl(1) + cpl(1) + cha(13) + "N")
	b.WriteString(hpa(15) + "P")
	b.WriteString(vpa(2) + "V")
	b.WriteString(cha(18) + csi + "s")
	b.WriteString(cup(2, 24) + "X")
	b.WriteString(csi + "u" + "S")
	b.WriteString(cup(2, 26) + "CLMP:")
	b.WriteString(cup(2, 32) + cuu(99) + cub(99))
	b.WriteString(cup(2, 32) + cuf(99) + "R") // clamps to col 80
	b.WriteString(cup(2, 74) + "->80")

	// Row 3: Default 8-col HT with red bg (41); jumped cells stay unpainted.
	// Stops hit: 9(B), 17(C), 25(D), 33(E), 41(F), 49(G), 57(H), 65(I), 73(J), 80(M, no wrap).
	b.WriteString(cup(3, 1) + "TAB8:A")
	b.WriteString(sgr("41") + "\tB\tC\tD\tE\tF\tG\tH\tI\tJ\tM" + reset)

	// Row 4: Custom tab stops (TBC 3g, TBC 0g, HTS), CHT, CBT, wide before stop,
	// and tab at real right margin col 80 (no wrap). Restores 8-col stops!
	b.WriteString(csi + "3g")
	for _, stop := range []int{11, 16, 20, 24, 30, 80} {
		b.WriteString(cup(4, stop) + esc + "H")
	}
	b.WriteString(cup(4, 20) + csi + "0g") // clear col 20 -> HT from 16 jumps to 24
	b.WriteString(cup(4, 1) + "CTAB:")
	b.WriteString(cup(4, 6) + "1\t漢\t2\t3")
	b.WriteString(cup(4, 24) + cht(1) + "F")
	b.WriteString(cbt(1) + "K")
	b.WriteString(cup(4, 73) + "T:")
	b.WriteString(cha(76) + "w\t\tZ") // both tabs clamp/stay at col 80 (no wrap)
	// Restore default 8-col tab stops across full width 80.
	b.WriteString(csi + "3g")
	for stop := 9; stop <= width; stop += 8 {
		b.WriteString(cup(4, stop) + esc + "H")
	}

	// Row 5: DECAWM (?7h) pending wrap (xenl) at REAL col 80 + SGR/CR/BS/CUP.
	b.WriteString(csi + "?7h")
	b.WriteString(cup(5, 1) + "XENL:" + strings.Repeat(".", width-9) + "1234")
	b.WriteString(sgr("31") + "\rR" + reset)           // SGR must not wrap; CR clears wrap -> col 1
	b.WriteString(cha(width) + "X\bB")                 // pending wrap at 80; BS clears -> col 79
	b.WriteString(cha(width) + "W" + cup(5, 76) + "C") // pending wrap at 80; CUP clears -> col 76

	// Row 6 -> Row 7: DECAWM (?7h) wide char at col 80 with 4:3 curly underline + RGB bg.
	// Exposes svg.go:307-312: underline on empty wideSpacerHead (6,80) + duplicate curly (7,2).
	b.WriteString(cup(6, 1) + "WWRAP-4:3-CURLY-AT-COL80" + strings.Repeat("-", width-1-24-1) + ">")
	b.WriteString(sgr("48;2;40;70;115;4:3") + "日" + reset + "!")

	// Row 7 -> Row 8: Second wide-wrap with 4:1 single underline + blue bg (44) at col 80.
	b.WriteString(cup(7, 5) + "WWRAP-4:1-SINGLE-AT-COL80" + strings.Repeat("-", width-1-4-25-1) + ">")
	b.WriteString(sgr("44;4:1") + "漢" + reset + ">")

	// Row 8: DECAWM (?7l) no-wrap at col 80 for narrow and wide char. Restores ?7h.
	b.WriteString(cup(8, 5) + "NOWRAP(?7l): narrow & wide clipped at col 80")
	b.WriteString(csi + "?7l")
	b.WriteString(cha(width-2) + "90")
	b.WriteString(cha(width) + "日" + "Z") // must NOT wrap onto row 9; stays at col 80
	b.WriteString(csi + "?7h")

	// Row 9: EL 0 (BCE 44 blue) — erase from col 13 to col 80.
	b.WriteString(cup(9, 1) + "EL0:" + strings.Repeat("1234567890", 7) + "123456")
	b.WriteString(cup(9, 13) + sgr("44") + csi + "0K" + reset)

	// Row 10: EL 1 (BCE 42 green, cols 1..10) + ECH (BCE 45 magenta, cols 23..27).
	b.WriteString(cup(10, 1) + "..........<-EL1  ECH:[12345]KEEP  (full 80-col EL1/ECH)")
	b.WriteString(cup(10, 10) + sgr("42") + csi + "1K" + reset)
	b.WriteString(cup(10, 23) + sgr("45") + ech(5) + reset)

	// Row 11: EL 2 (BCE truecolor 48;2;75;45;95) — entire 80-col line erased w/ RGB.
	b.WriteString(cup(11, 1) + "THIS ENTIRE 80-COLUMN LINE WILL BE ERASED BY EL 2 WITH TRUECOLOR RGB BCE........")
	b.WriteString(cup(11, 15) + sgr("48;2;75;45;95") + csi + "2K")
	b.WriteString(cup(11, 2) + "EL2: truecolor 48;2;75;45;95 BCE (full 80-col line)" + reset)

	// Row 12: REP (narrow, wide, after CR, clipped at col 80 w/ ?7l) + IRM.
	b.WriteString(cup(12, 1) + "Q\r" + rep(2))
	b.WriteString(cha(3) + "|" + "A" + rep(2) + "|")
	b.WriteString("日" + rep(1) + "|")
	b.WriteString(cup(12, 14) + "IRM:ABDE")
	b.WriteString(cup(12, 20) + csi + "4h" + "C" + csi + "4l")
	b.WriteString(cup(12, 56) + "REP@80(?7l clip):")
	b.WriteString(cup(12, 74) + csi + "?7l" + "M" + rep(20) + csi + "?7h")

	// Row 13: ICH (@) and DCH (P) cutting wide char in half with BCE colors.
	b.WriteString(cup(13, 1) + "IH:AB漢CD")
	b.WriteString(cup(13, 7) + sgr("44") + ich(1) + reset)
	b.WriteString(cup(13, 13) + "DH:AB漢CD")
	b.WriteString(cup(13, 19) + sgr("42") + dch(1) + reset)
	b.WriteString(cup(13, 24) + "IL:漢X")
	b.WriteString(cup(13, 27) + sgr("45") + ich(1) + reset)
	// REP after LF (emitted after row 13 ICH so it lands untouched at (13, 33)).
	b.WriteString(cup(12, 32) + "L\n" + rep(1))
	b.WriteString(cup(13, 34) + ":LFR   (ICH/DCH cut wide + LF+REP)")

	// Rows 14..18: DECSTBM (15..17) + DECOM (?6h) + IND/RI/SU/SD with BCE (full 80 cols).
	b.WriteString(cup(14, 1) + "┌── DECSTBM 15..17 + DECOM + SU/SD " + strings.Repeat("─", width-36) + "┐")
	b.WriteString(cup(15, 1) + "L1-INITIAL-TOP" + strings.Repeat(" ", width-14))
	b.WriteString(cup(16, 1) + "L2-INITIAL-MID" + strings.Repeat(" ", width-14))
	b.WriteString(cup(17, 1) + "L3-INITIAL-BOT" + strings.Repeat(" ", width-14))
	b.WriteString(cup(18, 1) + "└── DECSTBM FTR (MUST BE UNTOUCHED) " + strings.Repeat("─", width-37) + "┘")

	b.WriteString(stbm(15, 17) + csi + "?6h")
	b.WriteString(cup(3, 1) + esc + "D") // DECOM-relative row 3 = screen row 17; IND scrolls up
	b.WriteString(cup(1, 1) + esc + "M") // DECOM-relative row 1 = screen row 15; RI scrolls down
	b.WriteString(cup(2, 1) + "DECOM+IND+RI OK")
	b.WriteString(csi + "?6l" + csi + "?69h")
	b.WriteString(slrm(1, 40) + cup(15, 1) + sgr("44") + su(1) + reset)
	b.WriteString(slrm(41, 80) + cup(15, 41) + "R-INIT")
	b.WriteString(cup(15, 41) + sgr("42") + sd(1) + reset)
	b.WriteString(cup(17, 2) + sgr("44") + "SU BCE(44)" + reset)
	b.WriteString(cup(15, 42) + sgr("42") + "SD BCE(42)" + reset)
	b.WriteString(csi + "?69l" + stbm(1, height))

	// Rows 19..21: DECLRMM (?69h) + DECSLRM (7..28) wrap, CR, ICH/DCH, IL/DL confined.
	b.WriteString(cup(19, 1) + "L-GRD|---- DECSLRM 7..28 ---|R-GUARD-OK! (cols 29..80 untouched by margin ops)  ")
	b.WriteString(cup(20, 1) + "LEFT1|......................|R1-SAFE-OK!" + strings.Repeat(" ", width-40))
	b.WriteString(cup(21, 1) + "LEFT2|......................|R2-SAFE-OK!" + strings.Repeat(" ", width-40))

	b.WriteString(csi + "?69h" + slrm(7, 28) + stbm(20, 21))
	b.WriteString(cup(20, 7) + "ABCDEFGHIJKLMNOPQRSTUVWX\rZ")
	b.WriteString(cup(20, 11) + sgr("44") + ich(2) + reset)
	b.WriteString(cup(20, 11) + sgr("42") + dch(1) + reset)
	b.WriteString(slrm(17, 22) + cup(21, 17) + sgr("45") + il(1) + reset)
	b.WriteString(slrm(23, 28) + cup(21, 23) + sgr("48;2;40;90;90") + dl(1) + reset)
	b.WriteString(csi + "?69l" + stbm(1, height))

	// Row 22: VT400 rectangular ops and SL/SR probes (ignored by libghostty-vt).
	b.WriteString(cup(22, 1) + "VT400:ABCDEF  SLSR:123456")
	b.WriteString(csi + "35;22;7;22;10$x")
	b.WriteString(csi + "22;7;22;9;1;22;11;1$v")
	b.WriteString(csi + "22;7;22;8$z")
	b.WriteString(csi + "22;9;22;10${")
	b.WriteString(csi + "2*x")
	b.WriteString(cup(22, 20) + sl(2) + sr(2))
	b.WriteString(cup(22, 27) + "(noop/ok)")

	// Row 23: DECSCA protected erase (1"q / 0"q / 2"q) + SGR 0 persistence + DECSEL (?2K).
	b.WriteString(cup(23, 1))
	b.WriteString(csi + "1\"q" + "DECSEL:[")
	b.WriteString(csi + "0\"q" + "unp")
	b.WriteString(csi + "2\"q" + "2q")
	b.WriteString(csi + "1\"q" + "]PROT")
	b.WriteString(reset + sgr("44") + csi + "?2K" + csi + "0\"q" + reset)
	b.WriteString(cup(23, 21) + sgr("44") + "<-only unp blue (DECSEL ?2K across full 80 cols)" + reset)

	// Row 24: Alt screen (?1049h -> ED 2 w/ 45 -> ?1049l), DECSC/DECRC (ESC 7/8),
	// DECSCA + DECSED 0 (?0J w/ 44), ED 0 (45 to col 80), CUP 99;99 clamp at (24,80).
	b.WriteString(cup(24, 1) + "ALT+7/8:" + sgr("36") + esc + "7")
	b.WriteString(csi + "?1049h")
	b.WriteString(sgr("45") + csi + "2J")
	b.WriteString(cup(12, 5) + "ALT SCREEN ONLY - SHOULD VANISH")
	b.WriteString(csi + "?1049l")
	b.WriteString(esc + "8" + "OK" + reset)
	b.WriteString(cup(24, 12) + csi + "1\"q" + "[P]" + csi + "0\"q" + "XXX" + reset)
	b.WriteString(cup(24, 12) + sgr("44") + csi + "?0J" + csi + "0\"q" + reset)
	b.WriteString(cup(24, 19) + sgr("44") + "DSED0" + reset)
	b.WriteString(cup(24, 26) + sgr("45") + csi + "0J" + reset)
	b.WriteString(cup(24, 27) + sgr("45") + "ED0 (to col 80)" + reset)
	b.WriteString(cup(99, 99) + sgr("45;1") + "Z" + reset) // clamps to (24, 80)

	// Restore all modes, attributes, and scroll margins (no trailing CRLF).
	b.WriteString(csi + "?6l" + csi + "?69l" + csi + "?7h" + csi + "4l" + csi + "0\"q" + reset)
	b.WriteString(stbm(1, height))

	if _, err := os.Stdout.WriteString(b.String()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
