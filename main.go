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

func parsePositiveInt(s, name string) (int, error) {
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 {
		return 0, fmt.Errorf("%s must be an integer >= 1", name)
	}
	return v, nil
}

func (d *dims) Set(raw string) error {
	wStr, hStr, ok := strings.Cut(strings.ToLower(raw), "x")
	if !ok {
		return fmt.Errorf("expected WxH (e.g. 80x24)")
	}
	w, err := parsePositiveInt(wStr, "width")
	if err != nil {
		return err
	}
	h, err := parsePositiveInt(hStr, "height")
	if err != nil {
		return err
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
	cfg := svgConfig{
		fontFamily: "monospace",
		fontSize:   16,
	}

	fs.Var(&size, "size", "Terminal dimensions in cells (WxH)")
	fs.Var(&cell, "cell", "Cell dimensions in pixels (WxH)")
	fs.StringVar(&cfg.fontFamily, "font-family", cfg.fontFamily, "SVG font-family")
	fs.Float64Var(&cfg.fontSize, "font-size", cfg.fontSize, "SVG font-size in pixels")
	fs.BoolVar(&cfg.opt, "opt", false, "Enable SVG optimizations (inline pixelated PNG background)")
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
	if math.IsNaN(cfg.fontSize) || math.IsInf(cfg.fontSize, 0) || cfg.fontSize <= 0 {
		return fmt.Errorf("invalid -font-size %v: must be > 0", cfg.fontSize)
	}

	input, err := io.ReadAll(stdin)
	if err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}

	e := vtwasm.XenvStruct{Input: string(input)}
	m := vtwasm.New(&e)
	m.Xrun(int32(size.w), int32(size.h))

	cfg.cols, cfg.rows = size.w, size.h
	cfg.cellW, cfg.cellH = cell.w, cell.h

	_, err = io.WriteString(stdout, buildSVG(e.Cells, cfg))
	return err
}
