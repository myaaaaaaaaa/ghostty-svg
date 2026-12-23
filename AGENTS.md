# Agents Guide

## Testing changes to `vt-wasm-src/`

When modifying `vt-wasm-src/` (e.g., `main.c` or `flake.nix`), rebuild the Wasm binary and regenerate the Go bindings locally to test your changes:

1. Build `vt-wasm-src/ghostty-vt-slim.wasm` with Nix:
   ```sh
   nix run ./vt-wasm-src -- ./vt-wasm-src/ghostty-vt-slim.wasm
   ```

2. Regenerate `vt-wasm/*.gen.*` via `go generate` (runs `go tool wasm2go`):
   ```sh
   rm -f vt-wasm/*.gen.*
   go generate -x ./vt-wasm
   ```

3. Run tests:
   ```sh
   go test ./...
   ```

## Do not commit generated files

Do **not** commit `vt-wasm-src/ghostty-vt-slim.wasm` or `vt-wasm/*.gen.*` manually. Instead, commit only your source changes and remind the user to run the **Regenerate vt-wasm** GitHub Actions workflow (`.github/workflows/regenerate-vt-wasm.yml`).

If a change alters the Wasm ABI, `main` will be briefly broken until the user clicks the workflow button. This is intentional and considered the least terrible way to synchronize generated bindings.

## SVG rendering: use fills, not strokes

Use filled shapes (`<rect>`, closed `<path>` contours) instead of SVG strokes (`stroke`, `stroke-width`, etc.) when rendering glyphs, box drawing, and decorations. Even when stroke and fill coordinates line up mathematically, vector engines rasterize them with slight offsets that cause 1-pixel misalignments, especially at lower resolutions.
