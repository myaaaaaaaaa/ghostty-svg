package main

import (
	"fmt"
	"strings"

	vtwasm "github.com/myaaaaaaaaa/ghostty-svg/vt-wasm"
)

const (
	styleBold   = 1 << 0
	styleItalic = 1 << 1
)

func main() {
	const cols, rows = 10, 4
	e := vtwasm.XenvStruct{
		Input: "Hello!\r\nHello WasmWorld\r\n\x1b[1;3;38;2;100;200;255;48;5;235mBoldItal",
	}

	m := vtwasm.New(&e)
	m.Xrun(cols, rows)

	for y := range rows {
		var line strings.Builder
		for x := range cols {
			c := e.Cells[vtwasm.Coord{X: x, Y: y}]
			if c.String == "" {
				line.WriteByte('.')
			} else {
				line.WriteString(c.String)
			}
		}
		first := e.Cells[vtwasm.Coord{X: 0, Y: y}]
		fmt.Printf(
			"Row %d: %s (wrap=%t, bold=%t, italic=%t, fg=#%06x, bg=#%06x)\n",
			y,
			line.String(),
			first.Wrap,
			first.Flags&styleBold != 0,
			first.Flags&styleItalic != 0,
			first.FgRGB,
			first.BgRGB,
		)
	}
}
