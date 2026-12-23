//go:build ignore

// halfblock-art.go emits an 80x24 truecolor VT sunset mountain
// lake scene using upper half blocks (U+2580), encoding an 80x48 pixel image
// with a distinct background color per cell to stress-test SVG backgrounds.
package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

const (
	cols = 80
	rows = 24
	pxH  = rows * 2
)

type rgb struct{ r, g, b float64 }

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func mix(a, b rgb, t float64) rgb {
	t = max(0, min(1, t))
	return rgb{lerp(a.r, b.r, t), lerp(a.g, b.g, t), lerp(a.b, b.b, t)}
}

func clampByte(v float64) uint8 {
	return uint8(max(0, min(255, math.Round(v))))
}

func skyColor(x, y int) rgb {
	t := float64(y) / 31.0 // horizon at y=31
	night := rgb{16, 18, 48}
	indigo := rgb{52, 34, 98}
	magenta := rgb{158, 58, 122}
	coral := rgb{238, 112, 92}
	gold := rgb{252, 204, 118}

	var col rgb
	switch {
	case t < 0.35:
		col = mix(night, indigo, t/0.35)
	case t < 0.65:
		col = mix(indigo, magenta, (t-0.35)/0.30)
	case t < 0.85:
		col = mix(magenta, coral, (t-0.65)/0.20)
	default:
		col = mix(coral, gold, (t-0.85)/0.15)
	}

	// Subtle horizontal dusk gradient and warm sun glow.
	fx := float64(x)
	fy := float64(y)
	sunX, sunY := 42.0, 26.5
	dx := (fx - sunX) * 0.72 // compensate for tall terminal pixels
	dy := fy - sunY
	dist := math.Hypot(dx, dy)

	if dist < 5.5 {
		col = mix(rgb{255, 250, 210}, rgb{255, 198, 96}, dist/5.5)
	} else {
		glow := math.Exp(-dist * 0.14)
		col = mix(col, rgb{255, 186, 108}, glow*0.55)
	}

	// Deterministic twinkling stars in the upper sky.
	if y < 14 && dist > 8 {
		h := (x*73856093 ^ y*19349663) & 0xff
		if h == 7 || h == 19 || h == 42 {
			brightness := 0.55 + 0.45*float64(14-y)/14.0
			col = mix(col, rgb{255, 252, 240}, brightness)
		}
	}

	return col
}

func mountainFarHeight(x int) float64 {
	fx := float64(x)
	return 24.5 -
		4.2*math.Exp(-math.Pow((fx-15)/10, 2)) -
		6.0*math.Exp(-math.Pow((fx-31)/11, 2)) -
		5.2*math.Exp(-math.Pow((fx-57)/12, 2)) -
		3.8*math.Exp(-math.Pow((fx-72)/8, 2)) +
		0.7*math.Sin(fx*0.45)
}

func mountainNearHeight(x int) float64 {
	fx := float64(x)
	return 28.5 -
		5.8*math.Exp(-math.Pow((fx-8)/11, 2)) -
		4.0*math.Exp(-math.Pow((fx-24)/8, 2)) -
		7.2*math.Exp(-math.Pow((fx-66)/13, 2)) +
		0.55*math.Sin(fx*0.7+1.1)
}

func scenePixel(x, y int) rgb {
	const horizon = 32
	if y >= horizon {
		// Mirror across horizon with horizontal water ripple offset.
		ry := horizon - 1 - (y - horizon)
		depth := float64(y-horizon) / float64(pxH-1-horizon)
		wave := int(math.Round(math.Sin(float64(y)*1.7+float64(x)*0.18) * (0.4 + 1.1*depth)))
		sx := max(0, min(cols-1, x+wave))
		reflected := sceneUpper(sx, max(0, ry))
		waterTint := mix(rgb{38, 46, 86}, rgb{14, 18, 38}, depth)
		col := mix(reflected, waterTint, 0.34+0.36*depth)

		// Sun reflection shimmer column.
		dx := math.Abs(float64(x)-42.0) * 0.72
		ripple := 0.55 + 0.45*math.Sin(float64(y)*2.8+float64(x)*0.45)
		shimmer := math.Exp(-dx*dx*0.18) * (1 - 0.55*depth) * ripple
		col = mix(col, rgb{255, 224, 150}, shimmer*0.72)
		return col
	}
	return sceneUpper(x, y)
}

func sceneUpper(x, y int) rgb {
	fy := float64(y)
	far := mountainFarHeight(x)
	near := mountainNearHeight(x)

	if fy >= near {
		shade := (fy - near) / 10.0
		rim := math.Exp(-math.Abs(fy-near) * 1.4)
		col := mix(rgb{34, 24, 48}, rgb{16, 14, 28}, shade)
		// Warm sunset rim lighting on the side facing the sun.
		if x >= 12 && x <= 74 {
			sunFacing := math.Exp(-math.Abs(float64(x)-42.0) * 0.04)
			col = mix(col, rgb{186, 88, 96}, rim*sunFacing*0.55)
		}
		return col
	}
	if fy >= far {
		shade := (fy - far) / 9.0
		col := mix(rgb{78, 44, 92}, rgb{40, 26, 56}, shade)
		// Faint snow/highlight cap near the highest ridge.
		if fy-far < 1.1 && far < 20.5 {
			col = mix(col, rgb{248, 178, 156}, 0.45)
		}
		return col
	}
	return skyColor(x, y)
}

func main() {
	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")

	for r := range rows {
		fmt.Fprintf(&b, "\x1b[%d;1H", r+1)
		topY := r * 2
		botY := topY + 1
		for x := range cols {
			top := scenePixel(x, topY)
			bot := scenePixel(x, botY)
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm▀",
				clampByte(top.r), clampByte(top.g), clampByte(top.b),
				clampByte(bot.r), clampByte(bot.g), clampByte(bot.b))
		}
	}
	b.WriteString("\x1b[0m")

	if _, err := os.Stdout.WriteString(b.String()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
