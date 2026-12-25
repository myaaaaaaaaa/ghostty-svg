//go:build ignore

// edge-colors-boxes.go packs two cell-local 80x24 edge-case categories:
//   - (col  0..39, row  0..20): colors-and-palettes (40x21)
//   - (col 41..79, row  0..15): box-drawing (39x16, 1-col divider at col 40)
//
// Fill: (40*21 + 39*16) / (80*24) = 1464 / 1920 = 76.3%.
// Target grid: 80x24 cells, zero trailing CRLF, ends with SGR reset.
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

// --- Category 5: colors-and-palettes (40x21 @ 0,0) ---

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	c := (1 - math.Abs(2*l-1)) * s
	hp := math.Mod(h, 360) / 60
	x := c * (1 - math.Abs(math.Mod(hp, 2)-1))
	var r1, g1, b1 float64
	switch {
	case hp < 1:
		r1, g1, b1 = c, x, 0
	case hp < 2:
		r1, g1, b1 = x, c, 0
	case hp < 3:
		r1, g1, b1 = 0, c, x
	case hp < 4:
		r1, g1, b1 = 0, x, c
	case hp < 5:
		r1, g1, b1 = x, 0, c
	default:
		r1, g1, b1 = c, 0, x
	}
	m := l - c/2
	toByte := func(v float64) uint8 {
		return uint8(max(0, min(255, math.Round((v+m)*255))))
	}
	return toByte(r1), toByte(g1), toByte(b1)
}

func hexDigit(n int) byte {
	return "0123456789ABCDEF"[n&0xf]
}

func sysLabelFG(idx int) int {
	switch idx {
	case 0, 1, 4, 5, 8, 12:
		return 15
	default:
		return 0
	}
}

func writeCheckerRow(b *strings.Builder, rowIdx, width int) {
	for c := range width {
		if (c+rowIdx)%2 == 0 {
			b.WriteString("\x1b[48;2;220;60;90m ")
		} else {
			b.WriteString("\x1b[48;2;40;140;180m ")
		}
	}
	b.WriteString(reset)
}

func writeBGRow(b *strings.Builder, fg int, bgs []int, labels []byte) {
	for j, bg := range bgs {
		fmt.Fprintf(b, "\x1b[%d;%dm%c", fg, bg, labels[j])
	}
	b.WriteString(reset)
}

func buildColorsAndPalettes() []string {
	rows := make([]string, 21)
	bgs := []int{
		40, 41, 42, 43, 44, 45, 46, 47,
		100, 101, 102, 103, 104, 105, 106, 107,
		49,
	}
	bgLabels := []byte("0123456789ABCDEFd")

	var b strings.Builder
	setRow := func(idx int, fn func(*strings.Builder)) {
		b.Reset()
		fn(&b)
		b.WriteString(reset)
		rows[idx] = b.String()
	}

	// Row 0: System colors 0-15 (with hex labels) + 24-step grayscale 232-255.
	setRow(0, func(b *strings.Builder) {
		for i := range 16 {
			fmt.Fprintf(b, "\x1b[38;5;%d;48;5;%dm%c", sysLabelFG(i), i, hexDigit(i))
		}
		for i := 232; i <= 255; i++ {
			fmt.Fprintf(b, "\x1b[48;5;%dm ", i)
		}
	})

	// Rows 1-6: Full 6x6x6 RGB cube (all 216 entries, 16-231).
	for r := range 6 {
		rowStart := 16 + r*36
		setRow(1+r, func(b *strings.Builder) {
			fmt.Fprintf(b, "%03d ", rowStart)
			for i := range 36 {
				fmt.Fprintf(b, "\x1b[48;5;%dm ", rowStart+i)
			}
		})
	}

	// Row 7: Smooth R and G truecolor gradients (18 steps each, exact 0x0f increments).
	setRow(7, func(b *strings.Builder) {
		b.WriteString("R:")
		for i := range 18 {
			fmt.Fprintf(b, "\x1b[48;2;%d;0;0m ", i*15)
		}
		b.WriteString("\x1b[0mG:")
		for i := range 18 {
			fmt.Fprintf(b, "\x1b[48;2;0;%d;0m ", i*15)
		}
	})

	// Row 8: Smooth B and HSL rainbow gradients (18 steps each, exact 0x0f / 20 deg).
	setRow(8, func(b *strings.Builder) {
		b.WriteString("B:")
		for i := range 18 {
			fmt.Fprintf(b, "\x1b[48;2;0;0;%dm ", i*15)
		}
		b.WriteString("\x1b[0mH:")
		for i := range 18 {
			rr, gg, bb := hslToRGB(float64(i*20), 1.0, 0.5)
			fmt.Fprintf(b, "\x1b[48;2;%d;%d;%dm ", rr, gg, bb)
		}
	})

	// Rows 9-16: ANSI 16 fg x bg matrix (30-37 and 90-97 fg x 40-47, 100-107, 49 bg).
	for i := range 8 {
		setRow(9+i, func(b *strings.Builder) {
			fmt.Fprintf(b, "%d", 30+i)
			writeBGRow(b, 30+i, bgs, bgLabels)
			b.WriteString("  ")
			fmt.Fprintf(b, "%d", 90+i)
			writeBGRow(b, 90+i, bgs, bgLabels)
		})
	}

	// Row 17: Default fg 39 x 17 bgs + checkerboard row 0 (16 cells).
	setRow(17, func(b *strings.Builder) {
		b.WriteString("39")
		writeBGRow(b, 39, bgs, bgLabels)
		b.WriteString("  CHK")
		writeCheckerRow(b, 0, 16)
	})

	// Row 18: Invalid/empty indexed SGR + ITU 38:0/1/3/4 + checkerboard row 1.
	setRow(18, func(b *strings.Builder) {
		b.WriteString("IX:")
		b.WriteString("\x1b[44;32m\x1b[38;5;256mA\x1b[0m")
		b.WriteString("\x1b[44;32m\x1b[38;5;999mB\x1b[0m")
		b.WriteString("\x1b[44;32m\x1b[38;5;mC\x1b[0m")
		b.WriteString("\x1b[44;37m\x1b[48;5;256ma\x1b[0m")
		b.WriteString("\x1b[44;30m\x1b[48;5;999mb\x1b[0m")
		b.WriteString("\x1b[44;37m\x1b[48;5;mc\x1b[0m")
		b.WriteString(" IT:")
		b.WriteString("\x1b[32m\x1b[38:0m0\x1b[0m")
		b.WriteString("\x1b[32m\x1b[38:1m1\x1b[0m")
		b.WriteString("\x1b[32m\x1b[38:3::10:20:30m3\x1b[0m")
		b.WriteString("\x1b[32m\x1b[38:4::10:20:30:40m4\x1b[0m")
		b.WriteString("ok  alt")
		writeCheckerRow(b, 1, 16)
	})

	// Row 19: Bold-as-bright side-by-side + 10-cell same-bg horizontal run.
	setRow(19, func(b *strings.Builder) {
		b.WriteString("BB:")
		for i := range 8 {
			fmt.Fprintf(b, "\x1b[1;%dm%d", 30+i, i)
		}
		b.WriteString("\x1b[0m ")
		for i := range 8 {
			fmt.Fprintf(b, "\x1b[%dm%d", 90+i, i)
		}
		b.WriteString("\x1b[0m ")
		for i := range 8 {
			fmt.Fprintf(b, "\x1b[1;38;5;%dm%d", i, i)
		}
		b.WriteString("\x1b[0m \x1b[48;2;34;68;102;37mRUN-10CELL")
	})

	// Row 20: Truecolor semicolon vs ITU colon forms + mixed SGR + 16-cell run.
	setRow(20, func(b *strings.Builder) {
		b.WriteString("F:")
		b.WriteString("\x1b[38;2;235;95;42mS\x1b[0m")
		b.WriteString("\x1b[38:2::235:95:42m:\x1b[0m")
		b.WriteString("\x1b[38:2:0:235:95:42m0\x1b[0m")
		b.WriteString("\x1b[38:2:1:235:95:42m1\x1b[0m")
		b.WriteString("\x1b[38:2:235:95:42mR\x1b[0m")
		b.WriteString(" B:")
		b.WriteString("\x1b[48;2;235;95;42mS\x1b[0m")
		b.WriteString("\x1b[48:2::235:95:42m:\x1b[0m")
		b.WriteString("\x1b[48:2:0:235:95:42m0\x1b[0m")
		b.WriteString("\x1b[48:2:1:235:95:42m1\x1b[0m")
		b.WriteString("\x1b[48:2:235:95:42mR\x1b[0m")
		b.WriteString(" MIX:\x1b[1;38:2::255:128:0;48:5:24;4:3;58:2::0:255:255;3mMIX\x1b[0m ")
		b.WriteString("\x1b[48;2;64;128;64;38;2;255;255;255m=SAME-BG-RUN-16=")
	})

	return rows
}

// --- Category 6: box-drawing (39x16 @ 41,0) ---

type rgb struct{ r, g, b uint8 }

func (c rgb) fg() string { return fmt.Sprintf("%s38;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) bg() string { return fmt.Sprintf("%s48;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) ul() string { return fmt.Sprintf("%s58;2;%d;%d;%dm", csi, c.r, c.g, c.b) }

func buildBoxDrawing() []string {
	cSurface := rgb{49, 50, 68}
	cText := rgb{205, 214, 244}
	cMuted := rgb{147, 153, 178}
	cBlue := rgb{137, 180, 250}
	cCyan := rgb{137, 220, 235}
	cTeal := rgb{148, 226, 213}
	cGreen := rgb{166, 227, 161}
	cYellow := rgb{249, 226, 175}
	cPeach := rgb{250, 179, 135}
	cRed := rgb{243, 139, 168}
	cMauve := rgb{203, 166, 247}
	cNavy := rgb{24, 42, 74}
	cCrimson := rgb{82, 24, 44}
	cForest := rgb{24, 62, 46}
	cPlum := rgb{64, 34, 78}

	var rows [16]strings.Builder

	var matrix [8]string
	emitted := 0
	for r := rune(0x2500); r <= 0x257F; r++ {
		idx := int(r - 0x2500)
		matrix[idx/16] += string(r)
		emitted++
	}
	if emitted != 128 {
		panic(fmt.Sprintf("expected 128 box drawing codepoints, got %d", emitted))
	}

	label := func(s string) string { return cMuted.fg() + s + reset }

	rows[0].WriteString(label("    0123456789ABCDEF BOXMIX RND  DIAG"))

	boxMix := [10]string{
		cBlue.fg() + "┌─┬─┐" + reset + " ",
		cBlue.fg() + "├─┼─┤" + reset + " ",
		cBlue.fg() + "└─┴─┘" + reset + " ",
		cPeach.fg() + "┏━┳━┯┓" + reset,
		cPeach.fg() + "┠─╂─┼┨" + reset,
		cPeach.fg() + "┣━╋━┿┫" + reset,
		cPeach.fg() + "┗━┻━┷┛" + reset,
		cGreen.fg() + "╔═╦═╤╗" + reset,
		cGreen.fg() + "╠═╬═╪╣" + reset,
		cGreen.fg() + "╚═╩═╧╝" + reset,
	}

	rndCol := [10]string{
		cCyan.fg() + "╭──╮" + reset,
		cCyan.fg() + "│" + cYellow.fg() + "╭╮" + cCyan.fg() + "│" + reset,
		cCyan.fg() + "│" + cYellow.fg() + "╰╯" + cCyan.fg() + "│" + reset,
		cCyan.fg() + "╰──╯" + reset,
		label("2x2 "),
		cNavy.bg() + cYellow.fg() + "╭╮" + reset + "  ",
		cNavy.bg() + cYellow.fg() + "╰╯" + reset + "  ",
		cMauve.fg() + "┏┳┓" + reset + " ",
		cMauve.fg() + "┣╋┫" + reset + " ",
		cMauve.fg() + "┗┻┛" + reset + " ",
	}

	diagCol := [8]string{
		cRed.fg() + " ╱╲" + reset,
		cRed.fg() + "╱" + cYellow.fg() + "╳╳" + cRed.fg() + "╲" + reset,
		cRed.fg() + "╲" + cYellow.fg() + "╳╳" + cRed.fg() + "╱" + reset,
		cRed.fg() + " ╲╱" + reset,
		cTeal.fg() + "╱╲╱╲╱╲" + reset,
		cTeal.fg() + "╲╱╲╱╲╱" + reset,
		cCyan.fg() + "╳╳╳╳╳╳" + reset,
		cCyan.fg() + "╳╳╳╳╳╳" + reset,
	}

	for i := range 8 {
		fmt.Fprintf(&rows[i+1], "%s%s %s%s %s %s %s",
			cMuted.fg(), fmt.Sprintf("25%d", i),
			cText.fg(), matrix[i],
			boxMix[i],
			rndCol[i],
			diagCol[i],
		)
	}

	fmt.Fprintf(&rows[9], "%s %s %s %s",
		label("DASH-H     DASH-V   "),
		boxMix[8],
		rndCol[8],
		label("D+SGL"),
	)

	dashH := [3]string{
		label("2 ") + cBlue.fg() + strings.Repeat("\u254c", 4) + cPeach.fg() + strings.Repeat("\u254d", 4) + reset,
		label("3 ") + cGreen.fg() + strings.Repeat("\u2504", 4) + cYellow.fg() + strings.Repeat("\u2505", 4) + reset,
		label("4 ") + cCyan.fg() + strings.Repeat("\u2508", 4) + cRed.fg() + strings.Repeat("\u2509", 4) + reset,
	}
	dashV := cTeal.fg() + "\u254e" + cPeach.fg() + "\u254f" +
		cGreen.fg() + "\u2506" + cYellow.fg() + "\u2507" +
		cCyan.fg() + "\u250a" + cRed.fg() + "\u250b" + reset

	dblSgl := [6]string{
		cYellow.fg() + "╓─╥─╖" + reset,
		cYellow.fg() + "╟─╫─╢" + reset,
		cYellow.fg() + "╙─╨─╜" + reset,
		cTeal.fg() + "╒═╤═╕" + reset,
		cTeal.fg() + "╞═╪═╡" + reset,
		cTeal.fg() + "╘═╧═╛" + reset,
	}

	fmt.Fprintf(&rows[10], "%s %s    %s %s %s",
		dashH[0], dashV, boxMix[9], rndCol[9], dblSgl[0],
	)

	fmt.Fprintf(&rows[11], "%s %s    %s   %s",
		dashH[1], dashV, label("HALF-LINE"), dblSgl[1],
	)

	halfH := [3]string{
		cBlue.fg() + "╶─╴" + reset + "   ",
		cPeach.fg() + "╺━╸" + reset + "   ",
		cBlue.fg() + "─" + cYellow.fg() + "╼" + cPeach.fg() + "━" + cYellow.fg() + "╾" + cBlue.fg() + "─" + reset + " ",
	}
	halfV := [3]string{
		cBlue.fg() + "╷" + cPeach.fg() + "╻" + cBlue.fg() + "│" + cPeach.fg() + "┃" + reset,
		cBlue.fg() + "│" + cPeach.fg() + "┃" + cYellow.fg() + "╽╿" + reset,
		cBlue.fg() + "╵" + cPeach.fg() + "╹┃" + cBlue.fg() + "│" + reset,
	}

	fmt.Fprintf(&rows[12], "%s %s    %s%s  %s",
		dashH[2], dashV, halfH[0], halfV[0], dblSgl[2],
	)

	faintBox := csi + "2m" + cText.fg() + "┌┼┐╳" + reset
	invBox := csi + "7m" + cNavy.bg() + cYellow.fg() + "╔╬╗" + reset
	seamBox := cCrimson.bg() + cCyan.fg() + "╠" +
		cForest.bg() + cPeach.fg() + "═" +
		cNavy.bg() + cRed.fg() + "╪" +
		cPlum.bg() + cGreen.fg() + "═" +
		cCrimson.bg() + cYellow.fg() + "╣" + reset
	fmt.Fprintf(&rows[13], "%s%s %s%s %s%s %s%s  %s",
		label("F:"), faintBox,
		label("I:"), invBox,
		label("C:"), seamBox,
		halfH[1], halfV[1],
		dblSgl[3],
	)

	ulSingleDeco := csi + "4;9;53m" + cRed.ul() + cBlue.fg() + "│┃║┼╋╬╭╰╯╳" + reset
	seamDiag := cNavy.bg() + cRed.fg() + "╱" +
		cCrimson.bg() + cTeal.fg() + "╲" +
		cForest.bg() + cYellow.fg() + "╳" +
		cPlum.bg() + cCyan.fg() + "━" +
		cSurface.bg() + cGreen.fg() + "┃" + reset
	fmt.Fprintf(&rows[14], "%s%s %s%s %s%s  %s",
		label("U:"), ulSingleDeco,
		label("C:"), seamDiag,
		halfH[2], halfV[2],
		dblSgl[4],
	)

	ulCurlyDeco := csi + "4:3;9;53m" + cYellow.ul() + cMauve.fg() + "┼╋╬╯╳" + reset
	faintDash := csi + "2m" + cCyan.fg() + "╌╍┄┅" + reset
	fmt.Fprintf(&rows[15], "%s%s%s%s %s%s %s    %s",
		label("T:"), cText.fg()+"┌\u2500\u0301┐"+reset,
		label(" vs "), cText.fg()+"┌─┐"+reset,
		label("~:"), ulCurlyDeco,
		label("fnt:")+faintDash,
		dblSgl[5],
	)

	out := make([]string, len(rows))
	for i := range rows {
		out[i] = rows[i].String()
	}
	return out
}

func main() {
	var out strings.Builder

	// Draw colors-and-palettes at (row 0..20, col 0..39).
	emitBlockAt(&out, buildColorsAndPalettes(), 0, 0)

	// Draw box-drawing at (row 0..15, col 41..79), clean 1-col divider at col 40.
	emitBlockAt(&out, buildBoxDrawing(), 0, 41)

	out.WriteString(reset)
	if _, err := os.Stdout.WriteString(out.String()); err != nil {
		fmt.Fprintf(os.Stderr, "write stdout: %v\n", err)
		os.Exit(1)
	}
}
