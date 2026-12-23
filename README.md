# ghostty-svg

Render terminal escape sequences to SVG using `libghostty-vt` compiled to pure Go via WebAssembly and `wasm2go`.

## Installation

```sh
go install github.com/myaaaaaaaaa/ghostty-svg@latest
```

## Avoiding rasterization seams

SVG engines will not show seams between adjacent blocks as long as the final rasterized cell dimensions are integers:

- `8×16` cell at `150%` zoom → `12×24` px cells (seamless)
- `8×16` cell at `110%` zoom → `8.8×17.6` px cells (visible seams)

For simplicity, rasterize at whole-number multiples (`100%`, `200%`, `300%`, `1000%`, etc.) to guarantee integer cell dimensions and seamless rendering without having to coordinate both cell size and zoom level.