package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	vtwasm "github.com/myaaaaaaaaa/ghostty-svg/vt-wasm"
)

// Style flags matching Ghostty's include/ghostty/vt/style.h.
const (
	flagBold          uint32 = 1 << 0
	flagItalic        uint32 = 1 << 1
	flagFaint         uint32 = 1 << 2
	flagInverse       uint32 = 1 << 4
	flagInvisible     uint32 = 1 << 5
	flagStrikethrough uint32 = 1 << 6
	flagOverline      uint32 = 1 << 7
	underlineShift           = 8
	underlineMask     uint32 = 0x7 << underlineShift
)

// Underline styles matching Ghostty's include/ghostty/vt/sgr.h.
const (
	ulNone   uint32 = 0
	ulSingle uint32 = 1
	ulDouble uint32 = 2
	ulCurly  uint32 = 3
	ulDotted uint32 = 4
	ulDashed uint32 = 5
)

// Wide cell states matching Ghostty's include/ghostty/vt/screen.h.
const (
	wideWide       uint32 = 1
	wideSpacerTail uint32 = 2
	wideSpacerHead uint32 = 3
)

type svgConfig struct {
	cols       int
	rows       int
	cellW      int
	cellH      int
	fontFamily string
	fontSize   float64
	opt        bool
}

func (cfg svgConfig) pixelSize() (int, int) {
	return cfg.cols * cfg.cellW, cfg.rows * cfg.cellH
}

var xmlEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
	"'", "&#39;",
)

func escapeXML(s string) string {
	return xmlEscaper.Replace(s)
}

func hexColor(rgb uint32) string {
	return fmt.Sprintf("#%06x", rgb&0xffffff)
}

// fmtNum formats a float concisely with up to 3 decimal places, stripping
// trailing zeros and normalizing -0 to 0.
func fmtNum(v float64) string {
	r := math.Round(v*1000) / 1000
	if r == 0 {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}

func isXMLTextRune(r rune) bool {
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || (r >= 0xd800 && r <= 0xdfff) || (r >= 0xfdd0 && r <= 0xfdef) || r&0xfffe == 0xfffe {
		return false
	}
	return r <= 0x10ffff
}

func filterXMLText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if isXMLTextRune(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func cellColors(c vtwasm.Cell) (fg, bg uint32) {
	if c.Flags&flagInverse != 0 {
		return c.BgRGB, c.FgRGB
	}
	return c.FgRGB, c.BgRGB
}

func cellBGAt(cells map[vtwasm.Coord]vtwasm.Cell, x, y int, fallback uint32) uint32 {
	if cell, ok := cells[vtwasm.Coord{X: x, Y: y}]; ok {
		_, bg := cellColors(cell)
		return bg
	}
	return fallback
}

func svgRect(x, y, w, h float64, fill, extra string) string {
	return fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" fill="%s"%s/>`,
		fmtNum(x), fmtNum(y), fmtNum(w), fmtNum(h), fill, extra)
}

func svgPath(d, fill, extra string) string {
	return fmt.Sprintf(`<path d="%s" fill="%s"%s/>`, d, fill, extra)
}

func renderDecorations(x, y, w, ch float64, ulStyle uint32, ulFill, fgFill string, flags uint32, opacityAttr string) []string {
	var els []string
	t := max(1.0, ch/16)
	ulY := y + ch - max(t, ch/8)
	hbar := func(rx, ry, rw float64, fill string) string {
		return svgRect(rx, ry, rw, t, fill, opacityAttr)
	}

	switch ulStyle {
	case ulSingle:
		els = append(els, hbar(x, ulY, w, ulFill))
	case ulDouble:
		topY := max(y, ulY-2*t)
		els = append(els, hbar(x, topY, w, ulFill))
		els = append(els, hbar(x, ulY, w, ulFill))
	case ulDotted:
		step := 2 * t
		for dx := 0.0; dx < w; dx += step {
			els = append(els, hbar(x+dx, ulY, min(t, w-dx), ulFill))
		}
	case ulDashed:
		dash := max(1.0, w/2)
		els = append(els, hbar(x, ulY, dash, ulFill))
	case ulCurly:
		amp := max(1.0, ch/10)
		baseY := max(y, min(y+ch-t-amp, ulY))
		q1X := x + w/4
		midX := x + w/2
		q3X := x + 3*w/4
		endX := x + w
		upY := max(y, baseY-amp)
		downY := min(y+ch-t, baseY+amp)
		d := fmt.Sprintf(
			"M%s,%sQ%s,%s,%s,%sQ%s,%s,%s,%sV%sQ%s,%s,%s,%sQ%s,%s,%s,%sZ",
			fmtNum(x), fmtNum(baseY),
			fmtNum(q1X), fmtNum(upY), fmtNum(midX), fmtNum(baseY),
			fmtNum(q3X), fmtNum(downY), fmtNum(endX), fmtNum(baseY),
			fmtNum(baseY+t),
			fmtNum(q3X), fmtNum(downY+t), fmtNum(midX), fmtNum(baseY+t),
			fmtNum(q1X), fmtNum(upY+t), fmtNum(x), fmtNum(baseY+t),
		)
		els = append(els, svgPath(d, ulFill, opacityAttr))
	}

	if flags&flagStrikethrough != 0 {
		els = append(els, hbar(x, y+(ch-t)/2, w, fgFill))
	}
	if flags&flagOverline != 0 {
		els = append(els, hbar(x, y, w, fgFill))
	}

	return els
}

func renderTextElement(text string, x, y, w, ch float64, fgFill string, flags uint32, fontSize float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<text x="%s" y="%s" fill="%s"`,
		fmtNum(x+w/2), fmtNum(y+ch/2+fontSize*0.35), fgFill)
	if flags&flagBold != 0 {
		b.WriteString(` font-weight="bold"`)
	}
	if flags&flagItalic != 0 {
		b.WriteString(` font-style="italic"`)
	}
	if flags&flagFaint != 0 {
		b.WriteString(` fill-opacity="0.5"`)
	}
	b.WriteByte('>')
	b.WriteString(escapeXML(text))
	b.WriteString(`</text>`)
	return b.String()
}

func mostFrequentBG(cells map[vtwasm.Coord]vtwasm.Cell, cols, rows int) uint32 {
	counts := make(map[uint32]int)
	for r := range rows {
		for c := range cols {
			cell, ok := cells[vtwasm.Coord{X: c, Y: r}]
			if !ok {
				continue
			}
			_, bg := cellColors(cell)
			counts[bg]++
		}
	}

	var baseBG uint32
	bestCount := -1
	for rgb, count := range counts {
		if count > bestCount || (count == bestCount && rgb < baseBG) {
			bestCount = count
			baseBG = rgb
		}
	}
	return baseBG
}

func buildBackgroundPNG(out *strings.Builder, cells map[vtwasm.Coord]vtwasm.Cell, cfg svgConfig, baseBG uint32) {
	width, height := cfg.pixelSize()
	img := image.NewRGBA(image.Rect(0, 0, cfg.cols, cfg.rows))
	for r := range cfg.rows {
		for c := range cfg.cols {
			bg := cellBGAt(cells, c, r, baseBG)
			img.SetRGBA(c, r, color.RGBA{
				R: uint8(bg >> 16),
				G: uint8(bg >> 8),
				B: uint8(bg),
				A: 0xff,
			})
		}
	}

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		panic(fmt.Sprintf("encode background png: %v", err))
	}
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
	fmt.Fprintf(out,
		`  <image x="0" y="0" width="%d" height="%d" preserveAspectRatio="none" image-rendering="pixelated" href="data:image/png;base64,%s"/>`+"\n",
		width, height, encoded,
	)
}

func buildBackgroundRects(out *strings.Builder, cells map[vtwasm.Coord]vtwasm.Cell, cfg svgConfig, baseBG uint32) {
	width, height := cfg.pixelSize()
	bgEls := []string{
		svgRect(0, 0, float64(width), float64(height), hexColor(baseBG), ""),
	}
	for r := range cfg.rows {
		y := float64(r * cfg.cellH)
		// Coalesce horizontal runs of matching non-base background cells on exact integer boundaries.
		runStart := 0
		runBG := baseBG
		for c := 0; c <= cfg.cols; c++ {
			effBG := baseBG
			if c < cfg.cols {
				effBG = cellBGAt(cells, c, r, baseBG)
			}
			if effBG != runBG {
				if runBG != baseBG {
					bgEls = append(bgEls, svgRect(
						float64(runStart*cfg.cellW), y, float64((c-runStart)*cfg.cellW), float64(cfg.cellH), hexColor(runBG), "",
					))
				}
				runStart = c
				runBG = effBG
			}
		}
	}
	writeGroup(out, `shape-rendering="crispEdges"`, bgEls)
}

func buildSVG(cells map[vtwasm.Coord]vtwasm.Cell, cfg svgConfig) string {
	width, height := cfg.pixelSize()
	ch := float64(cfg.cellH)
	baseBG := mostFrequentBG(cells, cfg.cols, cfg.rows)

	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		width, height, width, height)

	if cfg.opt {
		buildBackgroundPNG(&out, cells, cfg, baseBG)
	} else {
		buildBackgroundRects(&out, cells, cfg, baseBG)
	}

	var glyphEls []string
	var decoEls []string
	var textEls []string

	for r := range cfg.rows {
		y := float64(r * cfg.cellH)

		// Render block elements, box drawing, decorations, and centered text.
		for c := range cfg.cols {
			cell, ok := cells[vtwasm.Coord{X: c, Y: r}]
			if !ok || cell.Flags&flagInvisible != 0 || cell.Wide == wideSpacerTail || cell.Wide == wideSpacerHead {
				continue
			}

			x := float64(c * cfg.cellW)
			effFG, _ := cellColors(cell)
			fgFill := hexColor(effFG)
			ulFill := fgFill
			if cell.UlRGB >= 0 {
				ulFill = hexColor(uint32(cell.UlRGB))
			}
			opacityAttr := ""
			if cell.Flags&flagFaint != 0 {
				opacityAttr = ` opacity="0.5"`
			}
			ulStyle := (cell.Flags & underlineMask) >> underlineShift
			span := 1
			if cell.Wide == wideWide {
				span = 2
			}
			w := float64(span * cfg.cellW)

			if ulStyle != ulNone || cell.Flags&(flagStrikethrough|flagOverline) != 0 {
				decoEls = append(decoEls, renderDecorations(x, y, w, ch, ulStyle, ulFill, fgFill, cell.Flags, opacityAttr)...)
			}
			if cell.String == "" || cell.String == " " || cell.String == "\x00" {
				continue
			}

			if r, size := utf8.DecodeRuneInString(cell.String); size == len(cell.String) {
				if els, ok := renderGlyph(r, x, y, w, ch, fgFill, opacityAttr); ok {
					glyphEls = append(glyphEls, els...)
					continue
				}
			}

			text := filterXMLText(cell.String)
			if text == "" {
				continue
			}
			textEls = append(textEls, renderTextElement(text, x, y, w, ch, fgFill, cell.Flags, cfg.fontSize))
		}
	}

	writeGroup(&out, "", glyphEls)
	writeGroup(&out, "", decoEls)
	writeGroup(&out,
		fmt.Sprintf(`font-family="%s" font-size="%s" text-anchor="middle"`, escapeXML(cfg.fontFamily), fmtNum(cfg.fontSize)),
		textEls,
	)

	out.WriteString("</svg>\n")
	return out.String()
}

func writeGroup(out *strings.Builder, attrs string, els []string) {
	if len(els) == 0 {
		return
	}
	if attrs == "" {
		out.WriteString("  <g>\n")
	} else {
		fmt.Fprintf(out, "  <g %s>\n", attrs)
	}
	for _, el := range els {
		out.WriteString("    ")
		out.WriteString(el)
		out.WriteByte('\n')
	}
	out.WriteString("  </g>\n")
}
