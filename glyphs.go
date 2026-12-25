package main

import "fmt"

// renderBlockElement renders Unicode Block Elements (U+2580..U+259F) as
// filled SVG shapes with exact outer cell boundaries and floating-point eighths.
func renderBlockElement(cp rune, x, y, cw, ch float64, fill, opacityAttr string) (string, bool) {
	if cp < 0x2580 || cp > 0x259f {
		return "", false
	}

	vx := func(eighths int) float64 { return x + float64(eighths)*cw/8 }
	vy := func(eighths int) float64 { return y + float64(eighths)*ch/8 }
	x1, y1 := x+cw, y+ch
	xM, yM := vx(4), vy(4)

	rect := func(rx0, ry0, rx1, ry1 float64, extra string) string {
		return svgRect(rx0, ry0, rx1-rx0, ry1-ry0, fill, opacityAttr+extra)
	}
	path := func(d string) string {
		return svgPath(d, fill, opacityAttr)
	}

	// Lower n/8 blocks: U+2581 (1/8) .. U+2588 (8/8).
	if cp >= 0x2581 && cp <= 0x2588 {
		n := int(cp - 0x2580)
		return rect(x, vy(8-n), x1, y1, ""), true
	}
	// Left n/8 blocks: U+2589 (7/8) .. U+258F (1/8).
	if cp >= 0x2589 && cp <= 0x258f {
		n := int(0x2590 - cp)
		return rect(x, y, vx(n), y1, ""), true
	}

	switch cp {
	case 0x2580: // ▀ Upper half block
		return rect(x, y, x1, yM, ""), true
	case 0x2590: // ▐ Right half block
		return rect(xM, y, x1, y1, ""), true
	case 0x2591: // ░ Light shade (25%)
		return rect(x, y, x1, y1, ` fill-opacity="0.25"`), true
	case 0x2592: // ▒ Medium shade (50%)
		return rect(x, y, x1, y1, ` fill-opacity="0.5"`), true
	case 0x2593: // ▓ Dark shade (75%)
		return rect(x, y, x1, y1, ` fill-opacity="0.75"`), true
	case 0x2594: // ▔ Upper one eighth block
		return rect(x, y, x1, vy(1), ""), true
	case 0x2595: // ▕ Right one eighth block
		return rect(vx(7), y, x1, y1, ""), true

	// Single quadrants.
	case 0x2596: // ▖ Lower left
		return rect(x, yM, xM, y1, ""), true
	case 0x2597: // ▗ Lower right
		return rect(xM, yM, x1, y1, ""), true
	case 0x2598: // ▘ Upper left
		return rect(x, y, xM, yM, ""), true
	case 0x259d: // ▝ Upper right
		return rect(xM, y, x1, yM, ""), true

	// Diagonal quadrants (disjoint corner rects).
	case 0x259a: // ▚ Upper left + lower right
		return rect(x, y, xM, yM, "") + rect(xM, yM, x1, y1, ""), true
	case 0x259e: // ▞ Upper right + lower left
		return rect(xM, y, x1, yM, "") + rect(x, yM, xM, y1, ""), true

	// Three-quadrant L-shapes as a single closed contour (no internal seam).
	case 0x2599: // ▙ TL + BL + BR
		return path(fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(x), fmtNum(y), fmtNum(xM), fmtNum(yM), fmtNum(x1), fmtNum(y1), fmtNum(x))), true
	case 0x259b: // ▛ TL + TR + BL
		return path(fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(x), fmtNum(y), fmtNum(x1), fmtNum(yM), fmtNum(xM), fmtNum(y1), fmtNum(x))), true
	case 0x259c: // ▜ TL + TR + BR
		return path(fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(x), fmtNum(y), fmtNum(x1), fmtNum(y1), fmtNum(xM), fmtNum(yM), fmtNum(x))), true
	case 0x259f: // ▟ TR + BL + BR
		return path(fmt.Sprintf("M%s,%sH%sV%sH%sV%sH%sZ",
			fmtNum(xM), fmtNum(y), fmtNum(x1), fmtNum(y1), fmtNum(x), fmtNum(yM), fmtNum(xM))), true
	}

	return "", false
}

// armSpec holds [left, right, up, down] weights: 0=none, 1=light, 2=heavy, 3=double.
type armSpec [4]uint8

var boxMap = map[rune]armSpec{
	0x2500: {1, 1, 0, 0}, 0x2501: {2, 2, 0, 0}, 0x2502: {0, 0, 1, 1}, 0x2503: {0, 0, 2, 2},
	0x250c: {0, 1, 0, 1}, 0x250d: {0, 2, 0, 1}, 0x250e: {0, 1, 0, 2}, 0x250f: {0, 2, 0, 2},
	0x2510: {1, 0, 0, 1}, 0x2511: {2, 0, 0, 1}, 0x2512: {1, 0, 0, 2}, 0x2513: {2, 0, 0, 2},
	0x2514: {0, 1, 1, 0}, 0x2515: {0, 2, 1, 0}, 0x2516: {0, 1, 2, 0}, 0x2517: {0, 2, 2, 0},
	0x2518: {1, 0, 1, 0}, 0x2519: {2, 0, 1, 0}, 0x251a: {1, 0, 2, 0}, 0x251b: {2, 0, 2, 0},
	0x251c: {0, 1, 1, 1}, 0x251d: {0, 2, 1, 1}, 0x251e: {0, 1, 2, 1}, 0x251f: {0, 1, 1, 2},
	0x2520: {0, 1, 2, 2}, 0x2521: {0, 2, 2, 1}, 0x2522: {0, 2, 1, 2}, 0x2523: {0, 2, 2, 2},
	0x2524: {1, 0, 1, 1}, 0x2525: {2, 0, 1, 1}, 0x2526: {1, 0, 2, 1}, 0x2527: {1, 0, 1, 2},
	0x2528: {1, 0, 2, 2}, 0x2529: {2, 0, 2, 1}, 0x252a: {2, 0, 1, 2}, 0x252b: {2, 0, 2, 2},
	0x252c: {1, 1, 0, 1}, 0x252d: {2, 1, 0, 1}, 0x252e: {1, 2, 0, 1}, 0x252f: {2, 2, 0, 1},
	0x2530: {1, 1, 0, 2}, 0x2531: {2, 1, 0, 2}, 0x2532: {1, 2, 0, 2}, 0x2533: {2, 2, 0, 2},
	0x2534: {1, 1, 1, 0}, 0x2535: {2, 1, 1, 0}, 0x2536: {1, 2, 1, 0}, 0x2537: {2, 2, 1, 0},
	0x2538: {1, 1, 2, 0}, 0x2539: {2, 1, 2, 0}, 0x253a: {1, 2, 2, 0}, 0x253b: {2, 2, 2, 0},
	0x253c: {1, 1, 1, 1}, 0x253d: {2, 1, 1, 1}, 0x253e: {1, 2, 1, 1}, 0x253f: {2, 2, 1, 1},
	0x2540: {1, 1, 2, 1}, 0x2541: {1, 1, 1, 2}, 0x2542: {1, 1, 2, 2}, 0x2543: {2, 1, 2, 1},
	0x2544: {1, 2, 2, 1}, 0x2545: {2, 1, 1, 2}, 0x2546: {1, 2, 1, 2}, 0x2547: {2, 2, 2, 1},
	0x2548: {2, 2, 1, 2}, 0x2549: {2, 1, 2, 2}, 0x254a: {1, 2, 2, 2}, 0x254b: {2, 2, 2, 2},
	0x2550: {3, 3, 0, 0}, 0x2551: {0, 0, 3, 3},
	0x2552: {0, 3, 0, 1}, 0x2553: {0, 1, 0, 3}, 0x2554: {0, 3, 0, 3},
	0x2555: {3, 0, 0, 1}, 0x2556: {1, 0, 0, 3}, 0x2557: {3, 0, 0, 3},
	0x2558: {0, 3, 1, 0}, 0x2559: {0, 1, 3, 0}, 0x255a: {0, 3, 3, 0},
	0x255b: {3, 0, 1, 0}, 0x255c: {1, 0, 3, 0}, 0x255d: {3, 0, 3, 0},
	0x255e: {0, 3, 1, 1}, 0x255f: {0, 1, 3, 3}, 0x2560: {0, 3, 3, 3},
	0x2561: {3, 0, 1, 1}, 0x2562: {1, 0, 3, 3}, 0x2563: {3, 0, 3, 3},
	0x2564: {3, 3, 0, 1}, 0x2565: {1, 1, 0, 3}, 0x2566: {3, 3, 0, 3},
	0x2567: {3, 3, 1, 0}, 0x2568: {1, 1, 3, 0}, 0x2569: {3, 3, 3, 0},
	0x256a: {3, 3, 1, 1}, 0x256b: {1, 1, 3, 3}, 0x256c: {3, 3, 3, 3},
	0x2574: {1, 0, 0, 0}, 0x2575: {0, 0, 1, 0}, 0x2576: {0, 1, 0, 0}, 0x2577: {0, 0, 0, 1},
	0x2578: {2, 0, 0, 0}, 0x2579: {0, 0, 2, 0}, 0x257a: {0, 2, 0, 0}, 0x257b: {0, 0, 0, 2},
	0x257c: {1, 2, 0, 0}, 0x257d: {0, 0, 1, 2}, 0x257e: {2, 1, 0, 0}, 0x257f: {0, 0, 2, 1},
}

type dashSpec struct {
	vertical bool
	heavy    bool
	count    int
}

var boxDashMap = map[rune]dashSpec{
	0x2504: {false, false, 3}, 0x2505: {false, true, 3}, 0x2506: {true, false, 3}, 0x2507: {true, true, 3},
	0x2508: {false, false, 4}, 0x2509: {false, true, 4}, 0x250a: {true, false, 4}, 0x250b: {true, true, 4},
	0x254c: {false, false, 2}, 0x254d: {false, true, 2}, 0x254e: {true, false, 2}, 0x254f: {true, true, 2},
}

// renderBoxDrawing renders Unicode Box Drawing characters (U+2500..U+257F) as
// pure filled SVG shapes anchored on exact cell boundaries.
func renderBoxDrawing(cp rune, x, y, cw, ch float64, fill, opacityAttr string) ([]string, bool) {
	if cp < 0x2500 || cp > 0x257f {
		return nil, false
	}

	t1 := max(1.0, min(cw, ch)/8)
	t2 := 2 * t1
	dg := t1 // gap between double-line rails

	x1, y1 := x+cw, y+ch
	cx0, cx1 := x+(cw-t1)/2, x+(cw+t1)/2
	cy0, cy1 := y+(ch-t1)/2, y+(ch+t1)/2
	hx0, hx1 := x+(cw-t2)/2, x+(cw+t2)/2
	hy0, hy1 := y+(ch-t2)/2, y+(ch+t2)/2

	dxL, dxR := cx0-dg, cx1+dg
	dyT, dyB := cy0-dg, cy1+dg

	rect := func(rx0, ry0, rx1, ry1 float64) string {
		return svgRect(rx0, ry0, rx1-rx0, ry1-ry0, fill, opacityAttr)
	}

	// Dashed horizontal / vertical lines.
	if ds, ok := boxDashMap[cp]; ok {
		var els []string
		length := cw
		if ds.vertical {
			length = ch
		}
		for i := range ds.count {
			a := float64(i) * length / float64(ds.count)
			b := (float64(i) + 0.6) * length / float64(ds.count)
			end := min(length, max(a+1, b))
			if ds.vertical {
				vx0, vx1 := cx0, cx1
				if ds.heavy {
					vx0, vx1 = hx0, hx1
				}
				els = append(els, rect(vx0, y+a, vx1, y+end))
			} else {
				hyA, hyB := cy0, cy1
				if ds.heavy {
					hyA, hyB = hy0, hy1
				}
				els = append(els, rect(x+a, hyA, x+end, hyB))
			}
		}
		return els, true
	}

	// Rounded corners (U+256D..U+2570) as pure filled contours matching [cx0,cx1]/[cy0,cy1].
	if cp >= 0x256d && cp <= 0x2570 {
		maxR := min(cx0-x, x1-cx1, cy0-y, y1-cy1)
		ri := max(1.0, min(min(cw, ch)/3, maxR))
		ro := ri + t1
		var d string
		switch cp {
		case 0x256d: // ╭ right + down
			d = fmt.Sprintf("M%s,%sV%sQ%s,%s,%s,%sH%sV%sH%sQ%s,%s,%s,%sV%sZ",
				fmtNum(cx0), fmtNum(y1), fmtNum(cy0+ro),
				fmtNum(cx0), fmtNum(cy0), fmtNum(cx0+ro), fmtNum(cy0),
				fmtNum(x1), fmtNum(cy1), fmtNum(cx1+ri),
				fmtNum(cx1), fmtNum(cy1), fmtNum(cx1), fmtNum(cy1+ri),
				fmtNum(y1))
		case 0x256e: // ╮ left + down
			d = fmt.Sprintf("M%s,%sH%sQ%s,%s,%s,%sV%sH%sV%sQ%s,%s,%s,%sH%sZ",
				fmtNum(x), fmtNum(cy0), fmtNum(cx1-ro),
				fmtNum(cx1), fmtNum(cy0), fmtNum(cx1), fmtNum(cy0+ro),
				fmtNum(y1), fmtNum(cx0), fmtNum(cy1+ri),
				fmtNum(cx0), fmtNum(cy1), fmtNum(cx0-ri), fmtNum(cy1),
				fmtNum(x))
		case 0x256f: // ╯ left + up
			d = fmt.Sprintf("M%s,%sV%sQ%s,%s,%s,%sH%sV%sH%sQ%s,%s,%s,%sV%sZ",
				fmtNum(cx1), fmtNum(y), fmtNum(cy1-ro),
				fmtNum(cx1), fmtNum(cy1), fmtNum(cx1-ro), fmtNum(cy1),
				fmtNum(x), fmtNum(cy0), fmtNum(cx0-ri),
				fmtNum(cx0), fmtNum(cy0), fmtNum(cx0), fmtNum(cy0-ri),
				fmtNum(y))
		case 0x2570: // ╰ right + up
			d = fmt.Sprintf("M%s,%sH%sQ%s,%s,%s,%sV%sH%sV%sQ%s,%s,%s,%sH%sZ",
				fmtNum(x1), fmtNum(cy1), fmtNum(cx0+ro),
				fmtNum(cx0), fmtNum(cy1), fmtNum(cx0), fmtNum(cy1-ro),
				fmtNum(y), fmtNum(cx1), fmtNum(cy0-ri),
				fmtNum(cx1), fmtNum(cy0), fmtNum(cx1+ri), fmtNum(cy0),
				fmtNum(x1))
		}
		return []string{svgPath(d, fill, opacityAttr)}, true
	}

	// Diagonals (U+2571..U+2573) as pure filled polygons clipped to the cell box.
	if cp >= 0x2571 && cp <= 0x2573 {
		var els []string
		if cp == 0x2571 || cp == 0x2573 {
			d := fmt.Sprintf("M%s,%sL%s,%sH%sV%sL%s,%sH%sZ",
				fmtNum(x), fmtNum(y1-t1), fmtNum(x1-t1), fmtNum(y),
				fmtNum(x1), fmtNum(y+t1), fmtNum(x+t1), fmtNum(y1), fmtNum(x))
			els = append(els, svgPath(d, fill, opacityAttr))
		}
		if cp == 0x2572 || cp == 0x2573 {
			d := fmt.Sprintf("M%s,%sH%sL%s,%sV%sH%sL%s,%sZ",
				fmtNum(x), fmtNum(y), fmtNum(x+t1), fmtNum(x1), fmtNum(y1-t1),
				fmtNum(y1), fmtNum(x1-t1), fmtNum(x), fmtNum(y+t1))
			els = append(els, svgPath(d, fill, opacityAttr))
		}
		return els, true
	}

	spec, ok := boxMap[cp]
	if !ok {
		return nil, false
	}

	l, r, u, d := spec[0], spec[1], spec[2], spec[3]
	var els []string

	emitAxis := func(neg, pos, pNeg, pPos uint8, start, end, c0, c1, h0, h1, d0, d1, pd0, pd1, pc0, pc1, ph0, ph1 float64, makeRect func(a0, b0, a1, b1 float64) string) {
		band := func(w uint8) (float64, float64) {
			if w == 2 {
				return h0, h1
			}
			return c0, c1
		}

		// Double-line rails along this axis.
		if neg == 3 || pos == 3 {
			emitRail := func(r0, r1 float64, negSide bool) {
				nearArm, farArm := pNeg, pPos
				if !negSide {
					nearArm, farArm = pPos, pNeg
				}
				switch {
				case neg == 3 && pos == 3:
					if nearArm == 3 {
						els = append(els, makeRect(start, r0, pd0+t1, r1))
						els = append(els, makeRect(pd1-t1, r0, end, r1))
					} else {
						els = append(els, makeRect(start, r0, end, r1))
					}
				case neg == 3:
					stop := pc1
					if nearArm == 3 {
						stop = pd0 + t1
					} else if farArm == 3 {
						stop = pd1
					}
					els = append(els, makeRect(start, r0, stop, r1))
				case pos == 3:
					s := pc0
					if nearArm == 3 {
						s = pd1 - t1
					} else if farArm == 3 {
						s = pd0
					}
					els = append(els, makeRect(s, r0, end, r1))
				}
			}

			emitRail(d0, d0+t1, true)
			emitRail(d1-t1, d1, false)
			return
		}

		// Single/heavy straight-through line merged into one rect.
		if neg > 0 && neg == pos {
			b0, b1 := band(neg)
			els = append(els, makeRect(start, b0, end, b1))
			return
		}

		// Outer extent of perpendicular junction for terminating single/heavy arms.
		pOutMin, pOutMax := pc0, pc1
		if pNeg == 3 || pPos == 3 {
			pOutMin, pOutMax = pd0, pd1
		} else if pNeg == 2 || pPos == 2 {
			pOutMin, pOutMax = ph0, ph1
		}

		if neg > 0 {
			b0, b1 := band(neg)
			stop := pc1
			if pos == 0 && (pNeg > 0 || pPos > 0) {
				if pNeg == 3 || pPos == 3 {
					stop = pOutMin + t1
				} else {
					stop = pOutMax
				}
			}
			els = append(els, makeRect(start, b0, stop, b1))
		}
		if pos > 0 {
			b0, b1 := band(pos)
			s := pc0
			if neg == 0 && (pNeg > 0 || pPos > 0) {
				if pNeg == 3 || pPos == 3 {
					s = pOutMax - t1
				} else {
					s = pOutMin
				}
			}
			els = append(els, makeRect(s, b0, end, b1))
		}
	}

	// Horizontal axis (L/R), perpendicular is vertical (U/D).
	emitAxis(l, r, u, d, x, x1, cy0, cy1, hy0, hy1, dyT, dyB, dxL, dxR, cx0, cx1, hx0, hx1, rect)
	// Vertical axis (U/D), perpendicular is horizontal (L/R).
	emitAxis(u, d, l, r, y, y1, cx0, cx1, hx0, hx1, dxL, dxR, dyT, dyB, cy0, cy1, hy0, hy1,
		func(a0, b0, a1, b1 float64) string { return rect(b0, a0, b1, a1) })

	return els, true
}
