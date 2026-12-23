//go:build ignore

// tui.go emits an 80x24 VT escape-sequence dashboard TUI to stdout.
package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

const (
	esc   = "\x1b"
	csi   = esc + "["
	reset = csi + "0m"
)

type rgb struct{ r, g, b uint8 }

func (c rgb) fg() string  { return fmt.Sprintf("%s38;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) bg() string  { return fmt.Sprintf("%s48;2;%d;%d;%dm", csi, c.r, c.g, c.b) }
func (c rgb) hex() string { return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b) }

// Catppuccin Mocha palette.
var (
	colorBase     = rgb{30, 30, 46}
	colorMantle   = rgb{24, 24, 37}
	colorCrust    = rgb{17, 17, 27}
	colorSurface0 = rgb{49, 50, 68}
	colorSurface1 = rgb{69, 71, 90}
	colorOverlay0 = rgb{108, 112, 134}
	colorText     = rgb{205, 214, 244}
	colorSubtext  = rgb{166, 173, 200}
	colorBlue     = rgb{137, 180, 250}
	colorSapphire = rgb{116, 199, 236}
	colorTeal     = rgb{148, 226, 213}
	colorGreen    = rgb{166, 227, 161}
	colorYellow   = rgb{249, 226, 175}
	colorPeach    = rgb{250, 179, 135}
	colorRed      = rgb{243, 139, 168}
	colorMauve    = rgb{203, 166, 247}
	colorPink     = rgb{245, 194, 231}
)

type boxStyle struct {
	tl, tr, bl, br, h, v string
}

var (
	boxLight   = boxStyle{"┌", "┐", "└", "┘", "─", "│"}
	boxRounded = boxStyle{"╭", "╮", "╰", "╯", "─", "│"}
	boxHeavy   = boxStyle{"┏", "┓", "┗", "┛", "━", "┃"}
	boxDouble  = boxStyle{"╔", "╗", "╚", "╝", "═", "║"}
)

type screen struct {
	buf strings.Builder
}

func (s *screen) write(str string) {
	s.buf.WriteString(str)
}

func (s *screen) at(row, col int, str string) {
	fmt.Fprintf(&s.buf, "%s%d;%dH%s", csi, row, col, str)
}

func (s *screen) fillRow(row, width int, bgColor rgb) {
	s.at(row, 1, bgColor.bg()+colorText.fg()+strings.Repeat(" ", width)+reset)
}

func (s *screen) box(row, col, w, h int, title string, border, titleColor rgb, st boxStyle) {
	bc := border.fg()
	s.at(row, col, bc+st.tl+strings.Repeat(st.h, w-2)+st.tr+reset)
	if title != "" {
		s.at(row, col+2, fmt.Sprintf("%s%s1m %s %s", titleColor.fg(), csi, title, reset))
	}
	for i := 1; i < h-1; i++ {
		s.at(row+i, col, bc+st.v+reset)
		s.at(row+i, col+w-1, bc+st.v+reset)
	}
	s.at(row+h-1, col, bc+st.bl+strings.Repeat(st.h, w-2)+st.br+reset)
}

func progressBar(pct, width int, fill rgb) string {
	eighths := [...]string{"", "▏", "▎", "▍", "▌", "▋", "▊", "▉"}
	totalEighths := int(math.Round(float64(pct) / 100.0 * float64(width*8)))
	full := totalEighths / 8
	rem := totalEighths % 8

	var b strings.Builder
	b.WriteString(fill.fg())
	b.WriteString(strings.Repeat("█", full))
	used := full
	if full < width && rem > 0 {
		b.WriteString(eighths[rem])
		used++
	}
	b.WriteString(colorSurface1.fg())
	b.WriteString(strings.Repeat("░", max(0, width-used)))
	b.WriteString(reset)
	return b.String()
}

func sparkline(values []int, color rgb) string {
	blocks := [...]rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	maxVal := slices.Max(values)

	var b strings.Builder
	b.WriteString(color.fg())
	for _, v := range values {
		idx := min(len(blocks)-1, (v*len(blocks))/maxVal)
		b.WriteRune(blocks[idx])
	}
	b.WriteString(reset)
	return b.String()
}

var zalgoMarks = [...]rune{
	'\u0300', '\u0301', '\u0302', '\u0303', '\u0304', '\u0305', '\u0306', '\u0307',
	'\u0308', '\u0309', '\u030a', '\u030b', '\u030c', '\u0310', '\u0311', '\u0316',
	'\u0317', '\u0318', '\u0319', '\u0323', '\u0324', '\u0325', '\u0326', '\u0327',
	'\u0328', '\u0329', '\u032a', '\u032b', '\u032c', '\u032d', '\u032e', '\u032f',
	'\u0330', '\u0331', '\u0332', '\u0333',
}

func zalgo(base rune, count, seed int) string {
	var b strings.Builder
	b.WriteRune(base)
	for i := 1; i < count; i++ {
		b.WriteRune(zalgoMarks[(i+seed*7)%len(zalgoMarks)])
	}
	return b.String()
}

type metricBar struct {
	row   int
	label string
	pct   int
	color rgb
}

type checkItem struct {
	row         int
	iconColor   rgb
	symbol      string
	label       string
	status      string
	statusColor rgb
}

type logEntry struct {
	row   int
	time  string
	level string
	color rgb
	msg   string
}

func main() {
	var s screen

	// Configure default OSC 10/11 colors and clear the screen.
	s.write(esc + "]10;" + colorText.hex() + "\x07")
	s.write(esc + "]11;" + colorBase.hex() + "\x07")
	s.write(csi + "2J" + csi + "1;1H")

	// Row 1: Top header bar.
	s.fillRow(1, 80, colorMantle)
	s.at(1, 2,
		colorBlue.bg()+colorCrust.fg()+csi+"1m GHOSTTY-VT "+reset+
			colorSurface0.bg()+colorSapphire.fg()+" wasm32-freestanding "+reset+
			colorMantle.bg()+colorSubtext.fg()+"  80x24  "+csi+"3mReleaseSmall"+reset,
	)
	s.at(1, 60,
		colorMantle.bg()+colorTeal.fg()+"● "+colorText.fg()+"465.6 KiB"+reset+
			colorMantle.bg()+" "+colorGreen.fg()+"0 errors"+reset,
	)

	// Row 2: Tab strip.
	s.fillRow(2, 80, colorCrust)
	s.at(2, 2,
		colorBase.bg()+colorMauve.fg()+csi+"1;4:1m 1 Overview "+reset+
			colorCrust.bg()+colorOverlay0.fg()+"  2 Grid   3 Styles   4 Logs   5 Palette"+reset,
	)
	s.at(2, 63, colorCrust.bg()+colorSubtext.fg()+"2026-12-20 08:27"+reset)

	// Rows 3-11: Left panel (Runtime Metrics) & Right panel (Build & Style Check).
	s.box(3, 1, 41, 9, "Runtime Metrics", colorBlue, colorBlue, boxRounded)
	metrics := []metricBar{
		{4, "CPU ", 68, colorBlue},
		{5, "MEM ", 44, colorTeal},
		{6, "WASM", 87, colorMauve},
		{7, "GZIP", 29, colorGreen},
	}
	for _, m := range metrics {
		s.at(m.row, 3, fmt.Sprintf("%s%s %s  %s%3d%%%s",
			colorSubtext.fg(), m.label, progressBar(m.pct, 24, m.color), colorText.fg(), m.pct, reset))
	}
	s.at(8, 1, colorBlue.fg()+"├"+strings.Repeat("─", 39)+"┤"+reset)
	s.at(9, 3, fmt.Sprintf("%sThroughput %s %s12.4MB/s%s",
		colorSubtext.fg(),
		sparkline([]int{2, 3, 5, 4, 7, 8, 6, 9, 10, 7, 8, 10, 9, 11, 8, 6, 7, 9, 10, 12}, colorGreen),
		colorGreen.fg(), reset))
	s.at(10, 3, fmt.Sprintf("%sLatency    %s %s 0.8ms%s",
		colorSubtext.fg(),
		sparkline([]int{9, 8, 6, 5, 4, 5, 3, 3, 4, 2, 3, 2, 2, 3, 1, 2, 2, 1, 2, 1}, colorPeach),
		colorPeach.fg(), reset))

	s.box(3, 43, 38, 9, "Build & Style Check", colorMauve, colorMauve, boxHeavy)
	checks := []checkItem{
		{4, colorGreen, "✓", "exports.run(cols, rows)", "OK", colorGreen},
		{5, colorGreen, "✓", "env.getc() streaming", "OK", colorGreen},
		{6, colorGreen, "✓", "env.putcp() + putcell()", "OK", colorGreen},
		{7, colorTeal, "●", "block vectors U+2580..9F", "32/32", colorTeal},
		{8, colorSapphire, "●", "box vectors U+2500..7F", "128", colorSapphire},
		{9, colorBlue, "◆", "integer coords only", "0 err", colorBlue},
		{10, colorOverlay0, "○", "WASI runtime imports", "NONE", colorSubtext},
	}
	for _, it := range checks {
		s.at(it.row, 45, fmt.Sprintf("%s%s%s %s%-25s%s%s1m%6s%s",
			it.iconColor.fg(), it.symbol, reset,
			colorText.fg(), it.label,
			it.statusColor.fg(), csi, it.status, reset))
	}

	// Rows 12-16: SGR styles & seam-free vector showcase.
	s.box(12, 1, 80, 5, "SGR Styles & Seam-Free Vectors", colorTeal, colorTeal, boxDouble)
	s.at(13, 3,
		csi+"1m"+colorBlue.fg()+"Bold"+reset+" "+
			csi+"3m"+colorMauve.fg()+"Italic"+reset+" "+
			csi+"2m"+colorText.fg()+"Faint"+reset+" "+
			csi+"7m"+colorPeach.fg()+" Inv "+reset+" "+
			csi+"9m"+colorRed.fg()+"Strike"+reset+" "+
			csi+"53m"+colorYellow.fg()+"Over"+reset+" "+
			csi+"4:1m"+colorTeal.fg()+"Single"+reset+" "+
			csi+"4:2m"+colorSapphire.fg()+"Double"+reset+" "+
			csi+"4:3;58;2;243;139;168m"+colorText.fg()+"Curly"+reset+" "+
			csi+"4:4;58;2;166;227;161m"+colorText.fg()+"Dotted"+reset+" "+
			csi+"4:5;58;2;249;226;175m"+colorText.fg()+"Dashed"+reset,
	)
	s.at(14, 3,
		colorSubtext.fg()+"Blocks:   "+
			colorRed.fg()+"▀▁▂▃▄▅▆▇█"+
			colorPeach.fg()+"▉▊▋▌▍▎▏▐"+
			colorYellow.fg()+"░▒▓▔▕"+
			colorGreen.fg()+"▖▗▘▙▚▛▜▝▞▟"+reset+
			"  "+colorSubtext.fg()+"Swatches: "+
			colorRed.fg()+"██"+colorPeach.fg()+"██"+colorYellow.fg()+"██"+colorGreen.fg()+"██"+
			colorTeal.fg()+"██"+colorBlue.fg()+"██"+colorMauve.fg()+"██"+colorPink.fg()+"██"+reset,
	)
	s.at(15, 3,
		colorSubtext.fg()+"Patterns: "+
			colorSurface0.bg()+colorSapphire.fg()+"▞▞▞▞▞▞"+colorMauve.fg()+"▚▚▚▚▚▚"+colorTeal.fg()+"▛▜▙▟▛▜"+reset+
			"  "+colorSubtext.fg()+"Duo: "+
			colorBlue.bg()+colorGreen.fg()+"▄▄"+colorYellow.fg()+"▀▀"+colorRed.fg()+"▌▐"+colorMauve.fg()+"▙▟"+
			colorSurface0.bg()+colorPink.fg()+"░▒▓█"+reset+
			"  "+colorSubtext.fg()+"Fade: "+colorOverlay0.fg()+"▓▓▒▒░░"+reset,
	)

	// Rows 17-22: Event Log panel.
	s.box(17, 1, 80, 6, "Event Log", colorSurface1, colorSubtext, boxLight)
	logs := []logEntry{
		{18, "08:27:01", "INFO", colorBlue, "Loaded c_vt_grid_traverse.wasm (476,754 bytes, 0 WASI imports)"},
		{19, "08:27:01", " OK ", colorGreen, "Parsed OSC 10 (#cdd6f4) and OSC 11 (#1e1e2e) default colors"},
		{20, "08:27:02", " OK ", colorTeal, "Rendered U+2500..257F box & U+2580..259F block vectors"},
		{21, "08:27:02", "DEMO", colorPeach, "Wide/Emoji: 🚀🔥🎉 ❤️ ⚠️ 👍🏽 👨‍💻 🇺🇸 日本語 ok"},
	}
	for _, l := range logs {
		s.at(l.row, 3, fmt.Sprintf("%s%s%s %s%s%s1m%s%s %s%s%s",
			colorOverlay0.fg(), l.time, reset,
			l.color.bg(), colorCrust.fg(), csi, l.level, reset,
			colorText.fg(), l.msg, reset))
	}

	// Row 23: Zalgo grapheme stress test (1..1024 codepoints).
	zalgoSizes := []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024}
	clusters := make([]string, len(zalgoSizes))
	for i, n := range zalgoSizes {
		clusters[i] = zalgo('Z', n, i)
	}
	s.at(23, 2, colorOverlay0.fg()+"Zalgo 1→1024: "+colorRed.fg()+strings.Join(clusters, "  ")+reset)

	// Row 24: Bottom status bar.
	s.fillRow(24, 80, colorMantle)
	s.at(24, 1,
		colorGreen.bg()+colorCrust.fg()+csi+"1m NORMAL "+reset+
			colorSurface0.bg()+colorText.fg()+" libghostty-vt "+colorMauve.fg()+"vt-1.1.0 "+reset+
			colorMantle.bg()+colorSubtext.fg()+"  UTF-8 │ 800x480 │ crispEdges"+reset,
	)
	s.at(24, 65, colorSurface0.bg()+colorYellow.fg()+" Ln 24, Col 80 "+reset)

	_, _ = os.Stdout.WriteString(s.buf.String())
}
