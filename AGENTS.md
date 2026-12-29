# Agents Guide

## Coding philosophy

- **Treat Wasm memory as a single-shot arena:** Each CLI run creates a fresh Wasm instance (`vtwasm.New`), invokes `run` once, and lets Go's GC reclaim the entire linear memory afterward. Do not call `ghostty_free` or `ghostty_terminal_free` in `vt-wasm-src/main.c` — skipping teardown keeps the wrapper simpler and allows `-Osmall` to drop unused destructor code from the Wasm binary (and generated Go code).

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

Do **not** commit these generated files (`vt-wasm-src/ghostty-vt-slim.wasm` or `vt-wasm/*.gen.*`) manually. Instead, commit only your source changes and remind the user to run the **Regenerate vt-wasm** GitHub Actions workflow (`.github/workflows/regenerate-vt-wasm.yml`).

If a change alters the Wasm ABI, `main` will be briefly broken until the user clicks the workflow button. This is intentional and considered the least terrible way to synchronize generated bindings.

## SVG rendering: use fills, not strokes

Use filled shapes (`<rect>`, closed `<path>` contours) instead of SVG strokes (`stroke`, `stroke-width`, etc.) when rendering glyphs, box drawing, and decorations. Even if stroke and fill coordinates line up mathematically, vector engines can rasterize them with slight offsets that cause 1-pixel misalignments, which are especially noticeable at lower resolutions.

## Comparing against golden files (past versions)

After making and testing your changes, always compare the current working tree against a pushed tag (e.g., `@v0.0.1` or `@latest`), using `go run` with the full module path (Go rejects relative paths like `.@latest`). This helps catch unintentional changes in behavior when refactoring, and also makes it easier to audit intentional changes.

```sh
# Compare checksums (stderr messages from `go run` do not affect the piped SVG)
go run ./samples/tui.go | go run . | sha256sum
go run ./samples/tui.go | go run github.com/myaaaaaaaaa/ghostty-svg@v0.0.1 | sha256sum

# Or inspect the exact diff directly
diff -u \
  <(go run ./samples/tui.go | go run .) \
  <(go run ./samples/tui.go | go run github.com/myaaaaaaaaa/ghostty-svg@latest)
```

Keep the sample generator local (`./samples/...`) on both sides so samples don't need to stay in sync across versions and new samples can be run through older renderers. To compare across multiple samples, repeat with `./samples/halfblock-art.go` (and flags like `-opt` or alternate `-cell` sizes).

## Visual comparison against external tools

`extern/compare.sh` renders all `samples/*.go` through various terminal screenshot tools, resizing outputs with ImageMagick to match `ghostty-svg`'s resolution:

- `ghostty-svg` (local and `@latest`, converted to PNG via headless Chrome)
- Charmbracelet VHS (`v0.12.1` and `v2.0.1`)
- VTE (`extern/vte_shot.py` via PyGObject/GTK3)
- `foot` (`extern/foot_shot.sh` via Weston under Xvfb)

Because this is heavyweight (it downloads/builds VHS v0 and v2, launches headless Chrome, and requires extra system packages), **only run it upon user request**. If visual comparison seems appropriate, recommend running it to the user.

External terminal screenshot tools in `extern/` are purely used for reference, so prefer making them take longer (e.g., generous sleeps/waits) when it improves stability—the fast and lean screenshotter is this project (`ghostty-svg`).

Before running `extern/compare.sh`, install its dependencies (Ubuntu/Debian) and ensure Chrome/Chromium is available (or set `CHROME_EXECUTABLE`):

```sh
sudo apt-get update && sudo apt-get install -y imagemagick ffmpeg ttyd python3-gi gir1.2-gtk-3.0 gir1.2-vte-2.91 xvfb foot weston
```

`extern/compare.sh` accepts a single argument: the output directory.

```sh
bash extern/compare.sh ~/compare
```

After running, present the generated PNG images to the user in a markdown artifact using one carousel per sample (flipping through the tools for each sample).
