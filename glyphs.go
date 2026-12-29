package main

import "fmt"

// Quadrant bit flags for 2x2 block elements.
const (
	qTL uint8 = 1 << iota
	qTR
	qBL
	qBR
)

// quadrantMasks maps U+2596..U+259F to 4-bit truth tables over {qTL, qTR, qBL, qBR}.
var quadrantMasks = [10]uint8{
	qBL,             // U+2596 ▖
	qBR,             // U+2597 ▗
	qTL,             // U+2598 ▘
	qTL | qBL | qBR, // U+2599 ▙
	qTL | qBR,       // U+259A ▚
	qTL | qTR | qBL, // U+259B ▛
	qTL | qTR | qBR, // U+259C ▜
	qTR,             // U+259D ▝
	qTR | qBL,       // U+259E ▞
	qTR | qBL | qBR, // U+259F ▟
}

// renderGlyph dispatches custom vector glyphs (block elements and box drawing).
func renderGlyph(cp rune, x, y, cw, ch float64, fill, opacityAttr string) ([]string, bool) {
	if el, ok := renderBlockElement(cp, x, y, cw, ch, fill, opacityAttr); ok {
		return []string{el}, true
	}
	return renderBoxDrawing(cp, x, y, cw, ch, fill, opacityAttr)
}

// renderQuadrants renders any 4-bit 2x2 quadrant mask as a single filled shape
// (or two concatenated rects for disjoint diagonals) with no internal seams.
func renderQuadrants(mask uint8, x, y, cw, ch float64, fill, opacityAttr string) string {
	mask &= 0xf
	if mask == 0 {
		return ""
	}

	x1, y1 := x+cw, y+ch
	xM, yM := x+4*cw/8, y+4*ch/8
	rect := func(rx0, ry0, rx1, ry1 float64) string {
		return svgRect(rx0, ry0, rx1-rx0, ry1-ry0, fill, opacityAttr)
	}
	xSpan := func(row uint8) (float64, float64) {
		switch row {
		case 1:
			return x, xM
		case 2:
			return xM, x1
		default:
			return x, x1
		}
	}

	top, bot := mask&3, (mask>>2)&3
	if bot == 0 {
		t0, t1 := xSpan(top)
		return rect(t0, y, t1, yM)
	}
	if top == 0 {
		b0, b1 := xSpan(bot)
		return rect(b0, yM, b1, y1)
	}

	t0, t1 := xSpan(top)
	if top == bot {
		return rect(t0, y, t1, y1)
	}

	b0, b1 := xSpan(bot)
	if t0 == b0 {
		d := fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(t0), fmtNum(y), fmtNum(t1), fmtNum(yM), fmtNum(b1), fmtNum(y1), fmtNum(b0))
		return svgPath(d, fill, opacityAttr)
	}
	if t1 == b1 {
		d := fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(t0), fmtNum(y), fmtNum(t1), fmtNum(y1), fmtNum(b0), fmtNum(yM), fmtNum(t0))
		return svgPath(d, fill, opacityAttr)
	}

	// Disjoint diagonal quadrants (▚, ▞): keep top and bottom rects on one line.
	return rect(t0, y, t1, yM) + rect(b0, yM, b1, y1)
}

// renderBlockElement renders Unicode Block Elements (U+2580..U+259F) as
// filled SVG shapes with exact outer cell boundaries and floating-point eighths.
func renderBlockElement(cp rune, x, y, cw, ch float64, fill, opacityAttr string) (string, bool) {
	if cp < 0x2580 || cp > 0x259f {
		return "", false
	}

	vx := func(eighths int) float64 { return x + float64(eighths)*cw/8 }
	vy := func(eighths int) float64 { return y + float64(eighths)*ch/8 }
	x1, y1 := x+cw, y+ch
	rect := func(rx0, ry0, rx1, ry1 float64, extra string) string {
		return svgRect(rx0, ry0, rx1-rx0, ry1-ry0, fill, opacityAttr+extra)
	}

	switch {
	case cp == 0x2580: // ▀ Upper half block
		return renderQuadrants(qTL|qTR, x, y, cw, ch, fill, opacityAttr), true
	case cp >= 0x2581 && cp <= 0x2588: // Lower n/8 blocks (1/8..8/8)
		return rect(x, vy(int(0x2588-cp)), x1, y1, ""), true
	case cp >= 0x2589 && cp <= 0x258f: // Left n/8 blocks (7/8..1/8)
		return rect(x, y, vx(int(0x2590-cp)), y1, ""), true
	case cp == 0x2590: // ▐ Right half block
		return renderQuadrants(qTR|qBR, x, y, cw, ch, fill, opacityAttr), true
	case cp >= 0x2591 && cp <= 0x2593: // ░▒▓ Shades (25%, 50%, 75%)
		extra := fmt.Sprintf(` fill-opacity="%s"`, fmtNum(0.25*float64(cp-0x2590)))
		return rect(x, y, x1, y1, extra), true
	case cp == 0x2594: // ▔ Upper one eighth block
		return rect(x, y, x1, vy(1), ""), true
	case cp == 0x2595: // ▕ Right one eighth block
		return rect(vx(7), y, x1, y1, ""), true
	default: // U+2596..U+259F quadrants
		return renderQuadrants(quadrantMasks[cp-0x2596], x, y, cw, ch, fill, opacityAttr), true
	}
}

// armSpec holds [left, right, up, down] weights: 0=none, 1=light, 2=heavy, 3=double.
type armSpec [4]uint8

// boxArms indexes U+2500..U+257F by (cp - 0x2500); zero entries are handled separately or unmapped.
var boxArms = [128]armSpec{
	0x00: {1, 1, 0, 0}, 0x01: {2, 2, 0, 0}, 0x02: {0, 0, 1, 1}, 0x03: {0, 0, 2, 2},
	0x0c: {0, 1, 0, 1}, 0x0d: {0, 2, 0, 1}, 0x0e: {0, 1, 0, 2}, 0x0f: {0, 2, 0, 2},
	0x10: {1, 0, 0, 1}, 0x11: {2, 0, 0, 1}, 0x12: {1, 0, 0, 2}, 0x13: {2, 0, 0, 2},
	0x14: {0, 1, 1, 0}, 0x15: {0, 2, 1, 0}, 0x16: {0, 1, 2, 0}, 0x17: {0, 2, 2, 0},
	0x18: {1, 0, 1, 0}, 0x19: {2, 0, 1, 0}, 0x1a: {1, 0, 2, 0}, 0x1b: {2, 0, 2, 0},
	0x1c: {0, 1, 1, 1}, 0x1d: {0, 2, 1, 1}, 0x1e: {0, 1, 2, 1}, 0x1f: {0, 1, 1, 2},
	0x20: {0, 1, 2, 2}, 0x21: {0, 2, 2, 1}, 0x22: {0, 2, 1, 2}, 0x23: {0, 2, 2, 2},
	0x24: {1, 0, 1, 1}, 0x25: {2, 0, 1, 1}, 0x26: {1, 0, 2, 1}, 0x27: {1, 0, 1, 2},
	0x28: {1, 0, 2, 2}, 0x29: {2, 0, 2, 1}, 0x2a: {2, 0, 1, 2}, 0x2b: {2, 0, 2, 2},
	0x2c: {1, 1, 0, 1}, 0x2d: {2, 1, 0, 1}, 0x2e: {1, 2, 0, 1}, 0x2f: {2, 2, 0, 1},
	0x30: {1, 1, 0, 2}, 0x31: {2, 1, 0, 2}, 0x32: {1, 2, 0, 2}, 0x33: {2, 2, 0, 2},
	0x34: {1, 1, 1, 0}, 0x35: {2, 1, 1, 0}, 0x36: {1, 2, 1, 0}, 0x37: {2, 2, 1, 0},
	0x38: {1, 1, 2, 0}, 0x39: {2, 1, 2, 0}, 0x3a: {1, 2, 2, 0}, 0x3b: {2, 2, 2, 0},
	0x3c: {1, 1, 1, 1}, 0x3d: {2, 1, 1, 1}, 0x3e: {1, 2, 1, 1}, 0x3f: {2, 2, 1, 1},
	0x40: {1, 1, 2, 1}, 0x41: {1, 1, 1, 2}, 0x42: {1, 1, 2, 2}, 0x43: {2, 1, 2, 1},
	0x44: {1, 2, 2, 1}, 0x45: {2, 1, 1, 2}, 0x46: {1, 2, 1, 2}, 0x47: {2, 2, 2, 1},
	0x48: {2, 2, 1, 2}, 0x49: {2, 1, 2, 2}, 0x4a: {1, 2, 2, 2}, 0x4b: {2, 2, 2, 2},
	0x50: {3, 3, 0, 0}, 0x51: {0, 0, 3, 3},
	0x52: {0, 3, 0, 1}, 0x53: {0, 1, 0, 3}, 0x54: {0, 3, 0, 3},
	0x55: {3, 0, 0, 1}, 0x56: {1, 0, 0, 3}, 0x57: {3, 0, 0, 3},
	0x58: {0, 3, 1, 0}, 0x59: {0, 1, 3, 0}, 0x5a: {0, 3, 3, 0},
	0x5b: {3, 0, 1, 0}, 0x5c: {1, 0, 3, 0}, 0x5d: {3, 0, 3, 0},
	0x5e: {0, 3, 1, 1}, 0x5f: {0, 1, 3, 3}, 0x60: {0, 3, 3, 3},
	0x61: {3, 0, 1, 1}, 0x62: {1, 0, 3, 3}, 0x63: {3, 0, 3, 3},
	0x64: {3, 3, 0, 1}, 0x65: {1, 1, 0, 3}, 0x66: {3, 3, 0, 3},
	0x67: {3, 3, 1, 0}, 0x68: {1, 1, 3, 0}, 0x69: {3, 3, 3, 0},
	0x6a: {3, 3, 1, 1}, 0x6b: {1, 1, 3, 3}, 0x6c: {3, 3, 3, 3},
	0x74: {1, 0, 0, 0}, 0x75: {0, 0, 1, 0}, 0x76: {0, 1, 0, 0}, 0x77: {0, 0, 0, 1},
	0x78: {2, 0, 0, 0}, 0x79: {0, 0, 2, 0}, 0x7a: {0, 2, 0, 0}, 0x7b: {0, 0, 0, 2},
	0x7c: {1, 2, 0, 0}, 0x7d: {0, 0, 1, 2}, 0x7e: {2, 1, 0, 0}, 0x7f: {0, 0, 2, 1},
}

type dashSpec struct {
	count    int
	weight   uint8 // 1=light, 2=heavy
	vertical bool
}

// boxDashes indexes dashed U+2500..U+257F codepoints by (cp - 0x2500); zero count means non-dashed.
var boxDashes = [128]dashSpec{
	0x04: {3, 1, false}, 0x05: {3, 2, false}, 0x06: {3, 1, true}, 0x07: {3, 2, true},
	0x08: {4, 1, false}, 0x09: {4, 2, false}, 0x0a: {4, 1, true}, 0x0b: {4, 2, true},
	0x4c: {2, 1, false}, 0x4d: {2, 2, false}, 0x4e: {2, 1, true}, 0x4f: {2, 2, true},
}

// axisGeom stores 1D cell coordinates for light, heavy, and double box-drawing strokes.
type axisGeom struct {
	start, end, span float64
	c0, c1           float64 // light center band (t1)
	h0, h1           float64 // heavy center band (2*t1)
	d0, d1           float64 // double-line outer bounds (c0-t1, c1+t1)
}

func newAxisGeom(start, span, t1 float64) axisGeom {
	t2 := 2 * t1
	c0 := start + (span-t1)/2
	c1 := start + (span+t1)/2
	return axisGeom{
		start: start,
		end:   start + span,
		span:  span,
		c0:    c0,
		c1:    c1,
		h0:    start + (span-t2)/2,
		h1:    start + (span+t2)/2,
		d0:    c0 - t1,
		d1:    c1 + t1,
	}
}

func (g axisGeom) band(weight uint8) (float64, float64) {
	if weight == 2 {
		return g.h0, g.h1
	}
	return g.c0, g.c1
}

// junction returns the perpendicular coordinates where an arm along the other axis terminates:
// the inner edge of the near double rail, outer edge of the far double rail, and far light/heavy edges.
func (g axisGeom) junction(isPos bool, t1 float64) (nearRail, farRail, farLight, farHeavy float64) {
	if isPos {
		return g.d1 - t1, g.d0, g.c0, g.h0
	}
	return g.d0 + t1, g.d1, g.c1, g.h1
}

func (g axisGeom) seg(isPos bool, inner float64) (float64, float64) {
	if isPos {
		return inner, g.end
	}
	return g.start, inner
}

func (g axisGeom) corner(posDir bool) (edge, outer, inner, sign float64) {
	if posDir {
		return g.end, g.c0, g.c1, 1
	}
	return g.start, g.c1, g.c0, -1
}

// renderBoxDrawing renders Unicode Box Drawing characters (U+2500..U+257F) as
// pure filled SVG shapes anchored on exact cell boundaries.
func renderBoxDrawing(cp rune, x, y, cw, ch float64, fill, opacityAttr string) ([]string, bool) {
	if cp < 0x2500 || cp > 0x257f {
		return nil, false
	}

	t1 := max(1.0, min(cw, ch)/8)
	ax := newAxisGeom(x, cw, t1)
	ay := newAxisGeom(y, ch, t1)

	axisRect := func(vertical bool, a0, b0, a1, b1 float64) string {
		if vertical {
			return svgRect(b0, a0, b1-b0, a1-a0, fill, opacityAttr)
		}
		return svgRect(a0, b0, a1-a0, b1-b0, fill, opacityAttr)
	}

	drawDash := func(ds dashSpec) []string {
		along, cross := ax, ay
		if ds.vertical {
			along, cross = ay, ax
		}
		b0, b1 := cross.band(ds.weight)
		els := make([]string, 0, ds.count)
		for i := range ds.count {
			a := float64(i) * along.span / float64(ds.count)
			b := (float64(i) + 0.6) * along.span / float64(ds.count)
			end := min(along.span, max(a+1, b))
			els = append(els, axisRect(ds.vertical, along.start+a, b0, along.start+end, b1))
		}
		return els
	}

	drawRoundedCorner := func(idx int) []string {
		maxR := min(ax.c0-ax.start, ax.end-ax.c1, ay.c0-ay.start, ay.end-ay.c1)
		ri := max(1.0, min(min(ax.span, ay.span)/3, maxR))
		ro := ri + t1

		posY := idx < 2              // ╭, ╮ open downward (+Y); ╯, ╰ open upward (-Y)
		posX := idx == 0 || idx == 3 // ╭, ╰ open rightward (+X); ╮, ╯ open leftward (-X)
		xEdge, ox, ix, sx := ax.corner(posX)
		yEdge, oy, iy, sy := ay.corner(posY)

		var (
			stepA, stepB      string
			aEdge, oa, ia, sa float64
			bEdge, ob, ib, sb float64
			xy                func(a, b float64) string
		)
		if posX == posY {
			// ╭ and ╯ start vertically from top/bottom edge toward horizontal edge.
			stepA, stepB = "V", "H"
			aEdge, oa, ia, sa = yEdge, oy, iy, sy
			bEdge, ob, ib, sb = xEdge, ox, ix, sx
			xy = func(a, b float64) string { return fmtNum(b) + "," + fmtNum(a) }
		} else {
			// ╮ and ╰ start horizontally from left/right edge toward vertical edge.
			stepA, stepB = "H", "V"
			aEdge, oa, ia, sa = xEdge, ox, ix, sx
			bEdge, ob, ib, sb = yEdge, oy, iy, sy
			xy = func(a, b float64) string { return fmtNum(a) + "," + fmtNum(b) }
		}

		d := fmt.Sprintf("M%s%s%sQ%s,%s%s%s%s%s%s%sQ%s,%s%s%sZ",
			xy(aEdge, ob),
			stepA, fmtNum(oa+sa*ro),
			xy(oa, ob), xy(oa, ob+sb*ro),
			stepB, fmtNum(bEdge),
			stepA, fmtNum(ia),
			stepB, fmtNum(ib+sb*ri),
			xy(ia, ib), xy(ia+sa*ri, ib),
			stepA, fmtNum(aEdge),
		)
		return []string{svgPath(d, fill, opacityAttr)}
	}

	drawDiagonal := func(mask rune) []string {
		var els []string
		if mask&1 != 0 { // ╱
			d := fmt.Sprintf("M%s,%sL%s,%sH%sV%sL%s,%sH%sZ",
				fmtNum(ax.start), fmtNum(ay.end-t1), fmtNum(ax.end-t1), fmtNum(ay.start),
				fmtNum(ax.end), fmtNum(ay.start+t1), fmtNum(ax.start+t1), fmtNum(ay.end), fmtNum(ax.start))
			els = append(els, svgPath(d, fill, opacityAttr))
		}
		if mask&2 != 0 { // ╲
			d := fmt.Sprintf("M%s,%sH%sL%s,%sV%sH%sL%s,%sZ",
				fmtNum(ax.start), fmtNum(ay.start), fmtNum(ax.start+t1), fmtNum(ax.end), fmtNum(ay.end-t1),
				fmtNum(ay.end), fmtNum(ax.end-t1), fmtNum(ax.start), fmtNum(ay.start+t1))
			els = append(els, svgPath(d, fill, opacityAttr))
		}
		return els
	}

	drawArms := func(spec armSpec) []string {
		var els []string
		emitAxis := func(arms, perp [2]uint8, along, cross axisGeom, vertical bool) {
			neg, pos := arms[0], arms[1]
			pNeg, pPos := perp[0], perp[1]

			// Double-line rails along this axis.
			if neg == 3 || pos == 3 {
				emitRail := func(r0, r1 float64, nearArm, farArm uint8) {
					switch {
					case neg == 3 && pos == 3:
						if nearArm == 3 {
							els = append(els, axisRect(vertical, along.start, r0, along.d0+t1, r1))
							els = append(els, axisRect(vertical, along.d1-t1, r0, along.end, r1))
						} else {
							els = append(els, axisRect(vertical, along.start, r0, along.end, r1))
						}
					default:
						armIsPos := pos == 3
						nearRail, farRail, farLight, _ := along.junction(armIsPos, t1)
						inner := farLight
						if nearArm == 3 {
							inner = nearRail
						} else if farArm == 3 {
							inner = farRail
						}
						a0, a1 := along.seg(armIsPos, inner)
						els = append(els, axisRect(vertical, a0, r0, a1, r1))
					}
				}

				emitRail(cross.d0, cross.d0+t1, pNeg, pPos)
				emitRail(cross.d1-t1, cross.d1, pPos, pNeg)
				return
			}

			// Single/heavy straight-through line merged into one rect.
			if neg > 0 && neg == pos {
				b0, b1 := cross.band(neg)
				els = append(els, axisRect(vertical, along.start, b0, along.end, b1))
				return
			}

			for _, armIsPos := range [2]bool{false, true} {
				w, opp := neg, pos
				if armIsPos {
					w, opp = pos, neg
				}
				if w == 0 {
					continue
				}
				b0, b1 := cross.band(w)
				nearRail, _, farLight, farHeavy := along.junction(armIsPos, t1)
				inner := farLight
				if opp == 0 && (pNeg > 0 || pPos > 0) {
					if pNeg == 3 || pPos == 3 {
						inner = nearRail
					} else if pNeg == 2 || pPos == 2 {
						inner = farHeavy
					}
				}
				a0, a1 := along.seg(armIsPos, inner)
				els = append(els, axisRect(vertical, a0, b0, a1, b1))
			}
		}

		h := [2]uint8{spec[0], spec[1]}
		v := [2]uint8{spec[2], spec[3]}
		emitAxis(h, v, ax, ay, false)
		emitAxis(v, h, ay, ax, true)
		return els
	}

	switch {
	case boxDashes[cp-0x2500].count > 0: // Dashed lines (U+2504..U+250B, U+254C..U+254F)
		return drawDash(boxDashes[cp-0x2500]), true
	case cp >= 0x256d && cp <= 0x2570: // Rounded corners (U+256D..U+2570)
		return drawRoundedCorner(int(cp - 0x256d)), true
	case cp >= 0x2571 && cp <= 0x2573: // Diagonals (U+2571..U+2573)
		return drawDiagonal(cp - 0x2570), true
	case boxArms[cp-0x2500] != (armSpec{}): // Orthogonal arms & junctions
		return drawArms(boxArms[cp-0x2500]), true
	default:
		panic(fmt.Sprintf("unhandled box drawing codepoint U+%04X", cp))
	}
}
