// Command ghostty-svg reads VT escape sequences from stdin and writes an SVG
// screenshot to stdout using libghostty-vt compiled to pure Go via wasm2go.
package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	vtwasm "github.com/myaaaaaaaaa/ghostty-svg/vt-wasm"
)

type dims struct{ w, h int }

func (d *dims) String() string {
	return fmt.Sprintf("%dx%d", d.w, d.h)
}

func (d *dims) Set(raw string) error {
	wStr, hStr, ok := strings.Cut(strings.ToLower(raw), "x")
	if !ok {
		return fmt.Errorf("expected WxH (e.g. 80x24)")
	}
	w, err := strconv.Atoi(wStr)
	if err != nil || w < 1 {
		return fmt.Errorf("width must be an integer >= 1")
	}
	h, err := strconv.Atoi(hStr)
	if err != nil || h < 1 {
		return fmt.Errorf("height must be an integer >= 1")
	}
	d.w, d.h = w, h
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("ghostty-svg", flag.ContinueOnError)
	fs.SetOutput(stderr)

	size := dims{w: 80, h: 24}
	cell := dims{w: 10, h: 20}
	var (
		fontFamily string
		fontSize   float64
		opt        bool
	)

	fs.Var(&size, "size", "Terminal dimensions in cells (WxH)")
	fs.Var(&cell, "cell", "Cell dimensions in pixels (WxH)")
	fs.StringVar(&fontFamily, "font-family", "monospace", "SVG font-family")
	fs.Float64Var(&fontSize, "font-size", 16, "SVG font-size in pixels")
	fs.BoolVar(&opt, "opt", false, "Enable SVG optimizations (inline pixelated PNG background)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: ghostty-svg [options] < input.vt > output.svg")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Render terminal VT escape sequences from stdin to an SVG on stdout.")
		fmt.Fprintln(stderr, "")
		fmt.Fprintln(stderr, "Options:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument: %s", fs.Arg(0))
	}
	if math.IsNaN(fontSize) || math.IsInf(fontSize, 0) || fontSize <= 0 {
		return fmt.Errorf("invalid -font-size %v: must be > 0", fontSize)
	}

	input, err := io.ReadAll(stdin)
	if err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}

	e := vtwasm.XenvStruct{Input: string(input)}
	m := vtwasm.New(&e)
	m.Xrun(int32(size.w), int32(size.h))

	cfg := svgConfig{
		cols:       size.w,
		rows:       size.h,
		cellW:      cell.w,
		cellH:      cell.h,
		fontFamily: fontFamily,
		fontSize:   fontSize,
		opt:        opt,
	}

	_, err = io.WriteString(stdout, buildSVG(e.Cells, cfg))
	return err
}
