package vtwasm

//go:generate go tool wasm2go -nohost -embed -pkg vtwasm -o ghostty_vt_slim.gen.go ../vt-wasm-src/ghostty-vt-slim.wasm

type Coord struct{ X, Y int }

type Cell struct {
	String string
	Flags  uint32
	FgRGB  uint32
	BgRGB  uint32
	UlRGB  int32
	Wide   uint32
	Wrap   bool
}

type Xenv = *XenvStruct

type Memory = interface {
	Slice() *[]byte
	Grow(delta, max int64) int64
}

type XenvStruct struct {
	Input string
	Cps   []rune
	Cells map[Coord]Cell
}

func (e *XenvStruct) Xgetc() int32 {
	if len(e.Input) == 0 {
		return -1
	}
	b := e.Input[0]
	e.Input = e.Input[1:]
	return int32(b)
}

func (e *XenvStruct) Xputcp(cp int32) {
	e.Cps = append(e.Cps, rune(cp))
}

func (e *XenvStruct) Xputcell(x, y, flags, fgRGB, bgRGB, ulRGB, wide, wrap int32) {
	if e.Cells == nil {
		e.Cells = make(map[Coord]Cell)
	}
	e.Cells[Coord{int(x), int(y)}] = Cell{
		String: string(e.Cps),
		Flags:  uint32(flags),
		FgRGB:  uint32(fgRGB),
		BgRGB:  uint32(bgRGB),
		UlRGB:  ulRGB,
		Wide:   uint32(wide),
		Wrap:   wrap != 0,
	}
	e.Cps = e.Cps[:0]
}
