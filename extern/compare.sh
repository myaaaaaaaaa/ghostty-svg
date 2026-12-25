#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "Usage: $0 <output-dir>" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

mkdir -p "$1"
OUT_DIR="$(cd "$1" && pwd)"

# Locate Chrome/Chromium for SVG-to-PNG conversion and VHS v0.
find_chrome() {
  if [[ -n "${CHROME_EXECUTABLE:-}" ]] && [[ -x "$CHROME_EXECUTABLE" ]]; then
    printf '%s\n' "$CHROME_EXECUTABLE"
    return 0
  fi
  for candidate in google-chrome chromium chromium-browser; do
    if command -v "$candidate" >/dev/null 2>&1; then
      command -v "$candidate"
      return 0
    fi
  done
  if [[ -x "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ]]; then
    printf '%s\n' "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    return 0
  fi
  return 1
}

CHROME="$(find_chrome)" || {
  echo "Error: Chrome or Chromium is required (set CHROME_EXECUTABLE if installed elsewhere)." >&2
  exit 1
}

# Locate ImageMagick (v7 `magick` or v6 `convert`/`identify`).
if command -v magick >/dev/null 2>&1; then
  IM_CONVERT=(magick)
  IM_IDENTIFY=(magick identify)
elif command -v convert >/dev/null 2>&1 && command -v identify >/dev/null 2>&1; then
  IM_CONVERT=(convert)
  IM_IDENTIFY=(identify)
else
  echo "Error: ImageMagick (magick or convert/identify) is required." >&2
  exit 1
fi

for cmd in go ffmpeg ttyd foot weston weston-screenshooter; do
  if ! command -v "$cmd" >/dev/null 2>&1; then
    echo "Error: '$cmd' is required on PATH." >&2
    exit 1
  fi
done

VTE_PYTHON="/usr/bin/python3"
if [[ ! -x "$VTE_PYTHON" ]] || ! "$VTE_PYTHON" -c 'import gi; gi.require_version("Gtk", "3.0"); gi.require_version("Vte", "2.91"); from gi.repository import Gtk, Vte' >/dev/null 2>&1; then
  echo "Error: $VTE_PYTHON with PyGObject, GTK 3, and VTE 2.91 is required (python3-gi gir1.2-gtk-3.0 gir1.2-vte-2.91)." >&2
  exit 1
fi

if [[ -z "${DISPLAY:-}" ]] && ! command -v xvfb-run >/dev/null 2>&1; then
  echo "Error: DISPLAY is unset and 'xvfb-run' is not installed (xvfb)." >&2
  exit 1
fi

VTE_CMD=("$VTE_PYTHON" "$SCRIPT_DIR/vte_shot.py")
if [[ -z "${DISPLAY:-}" && -z "${WAYLAND_DISPLAY:-}" ]]; then
  VTE_CMD=(xvfb-run -a "${VTE_CMD[@]}")
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

# Render an SVG file to PNG at the requested pixel dimensions using headless Chrome.
svg_to_png() {
  local svg_file="$1"
  local png_file="$2"
  local width="$3"
  local height="$4"
  local err_log="$TMP_DIR/chrome.err"

  rm -f "$png_file"
  if ! "$CHROME" \
    --headless=new \
    --disable-gpu \
    --hide-scrollbars \
    --window-size="${width},${height}" \
    --screenshot="$png_file" \
    "file://$svg_file" 2>"$err_log"; then
    cat "$err_log" >&2
    return 1
  fi
}

# Extract width and height integers from the root <svg> tag.
svg_dims() {
  local svg_file="$1"
  local header w h
  header="$(head -n 5 "$svg_file")"
  w="$(printf '%s\n' "$header" | sed -n 's/.*width="\([0-9][0-9]*\)".*/\1/p' | head -n 1)"
  h="$(printf '%s\n' "$header" | sed -n 's/.*height="\([0-9][0-9]*\)".*/\1/p' | head -n 1)"
  if [[ -z "$w" || -z "$h" ]]; then
    echo "Error: could not parse SVG dimensions from $svg_file" >&2
    return 1
  fi
  printf '%s %s\n' "$w" "$h"
}

# Resize a PNG to exact target dimensions using ImageMagick, optionally cropping first.
ensure_resolution() {
  local src="$1"
  local dst="$2"
  local target_w="$3"
  local target_h="$4"
  local crop="${5:-}"
  local cur
  cur="$("${IM_IDENTIFY[@]}" -format '%wx%h' "$src")"
  if [[ -z "$crop" && "$cur" == "${target_w}x${target_h}" ]]; then
    if [[ "$src" != "$dst" ]]; then
      mv -f "$src" "$dst"
    fi
  else
    local args=("$src")
    if [[ -n "$crop" ]]; then
      args+=(-crop "$crop" +repage)
    fi
    args+=(-resize "${target_w}x${target_h}!" "$dst")
    "${IM_CONVERT[@]}" "${args[@]}"
    if [[ "$src" != "$dst" ]]; then
      rm -f "$src"
    fi
  fi
}

# Write a single VHS tape compatible with both v0.12.1 and v2.0.1.
# - `Set Columns 80` / `Set Rows 24` keeps the 80x24 samples from wrapping.
# - `Set Padding 0` / `Set Margin 0` / `Set BorderRadius 0` disables VHS framing.
# - `Wait` ensures bash is ready before typing the command.
# - `printf '\033[?25l'` runs before `cat` so the cursor is hidden before heavy rendering.
# - `Sleep 5s` gives VHS v0's xterm.js canvas renderer generous time to finish.
# - `sleep 10` keeps bash from printing a prompt over row 24 before Screenshot.
# - `Sleep 100ms` after `Show` ensures v0.12.1 captures at least one frame.
write_vhs_tape() {
  local vt_file="$1"
  local raw_png="$2"
  local tape_file="$3"

  cat >"$tape_file" <<EOF
Set Shell "bash"
Set Columns 80
Set Rows 24
Set Padding 0
Set Margin 0
Set BorderRadius 0
Set CursorBlink false
Set TypingSpeed 1ms

Hide
Wait
Type "clear && printf '\033[?25l' && cat '${vt_file}' && sleep 10"
Enter
Sleep 5s
Show

Screenshot "${raw_png}"
Sleep 100ms
EOF
}

shopt -s nullglob
samples=("$REPO_ROOT"/samples/*.go)
shopt -u nullglob

if [[ ${#samples[@]} -eq 0 ]]; then
  echo "Error: no samples found in $REPO_ROOT/samples/*.go" >&2
  exit 1
fi

VHS_V0_MOD="github.com/charmbracelet/vhs@v0.12.1"
VHS_V2_MOD="charm.land/vhs/v2@v2.0.1"
LATEST_MOD="github.com/myaaaaaaaaa/ghostty-svg@latest"

for sample_path in "${samples[@]}"; do
  sample="$(basename "$sample_path" .go)"
  vt_file="$TMP_DIR/${sample}.vt"
  echo "==> Sample: $sample"

  (cd "$REPO_ROOT" && go run "$sample_path") >"$vt_file"

  # ghostty-svg (local working tree)
  local_svg="$TMP_DIR/${sample}-local.svg"
  local_png="$OUT_DIR/${sample}-ghostty-svg-local.png"
  (cd "$REPO_ROOT" && go run .) <"$vt_file" >"$local_svg"
  read -r target_w target_h <<<"$(svg_dims "$local_svg")"
  svg_to_png "$local_svg" "$local_png" "$target_w" "$target_h"
  echo "    ghostty-svg-local:  $local_png (${target_w}x${target_h})"

  # ghostty-svg (@latest)
  latest_svg="$TMP_DIR/${sample}-latest.svg"
  latest_raw="$TMP_DIR/${sample}-latest.png"
  latest_png="$OUT_DIR/${sample}-ghostty-svg-latest.png"
  (cd "$REPO_ROOT" && go run "$LATEST_MOD") <"$vt_file" >"$latest_svg"
  read -r latest_w latest_h <<<"$(svg_dims "$latest_svg")"
  svg_to_png "$latest_svg" "$latest_raw" "$latest_w" "$latest_h"
  ensure_resolution "$latest_raw" "$latest_png" "$target_w" "$target_h"
  echo "    ghostty-svg-latest: $latest_png (${target_w}x${target_h})"

  # Shared tape file for both VHS v0 and v2.
  tape_file="$TMP_DIR/${sample}.tape"
  vhs_raw="$TMP_DIR/${sample}-vhs.png"
  write_vhs_tape "$vt_file" "$vhs_raw" "$tape_file"

  # charmbracelet vhs v0.12.1
  vhs_v0_png="$OUT_DIR/${sample}-vhs-v0.png"
  rm -f "$vhs_raw"
  CHROME_EXECUTABLE="$CHROME" go run "$VHS_V0_MOD" "$tape_file" >/dev/null
  raw_dim="$("${IM_IDENTIFY[@]}" -format '%wx%h' "$vhs_raw")"
  ensure_resolution "$vhs_raw" "$vhs_v0_png" "$target_w" "$target_h"
  echo "    vhs-v0:             $vhs_v0_png (${raw_dim} -> ${target_w}x${target_h})"

  # charmbracelet vhs v2.0.1
  vhs_v2_png="$OUT_DIR/${sample}-vhs-v2.png"
  rm -f "$vhs_raw"
  go run "$VHS_V2_MOD" "$tape_file" >/dev/null
  raw_dim="$("${IM_IDENTIFY[@]}" -format '%wx%h' "$vhs_raw")"
  # VHS v2.0.1 still reserves legacy ttyd/scrollbar space (25px W, 10px H) in
  # fitGrid and centers the 80x24 grid (14x25 cells) inside 1150x614.
  vhs_v2_crop="1120x600+15+7"
  if [[ "$raw_dim" != "1150x614" ]]; then
    echo "    warning: unexpected vhs-v2 size ${raw_dim}; skipping crop ${vhs_v2_crop}" >&2
    vhs_v2_crop=""
  fi
  ensure_resolution "$vhs_raw" "$vhs_v2_png" "$target_w" "$target_h" "$vhs_v2_crop"
  if [[ -n "$vhs_v2_crop" ]]; then
    echo "    vhs-v2:             $vhs_v2_png (${raw_dim} -> crop ${vhs_v2_crop} -> ${target_w}x${target_h})"
  else
    echo "    vhs-v2:             $vhs_v2_png (${raw_dim} -> ${target_w}x${target_h})"
  fi

  # vte (PyGObject + GTK3)
  vte_raw="$TMP_DIR/${sample}-vte.png"
  vte_png="$OUT_DIR/${sample}-vte.png"
  vte_err="$TMP_DIR/vte.err"
  if ! "${VTE_CMD[@]}" -o "$vte_raw" <"$vt_file" 2>"$vte_err"; then
    cat "$vte_err" >&2
    exit 1
  fi
  raw_dim="$("${IM_IDENTIFY[@]}" -format '%wx%h' "$vte_raw")"
  ensure_resolution "$vte_raw" "$vte_png" "$target_w" "$target_h"
  echo "    vte:                $vte_png (${raw_dim} -> ${target_w}x${target_h})"

  # foot (Weston X11 backend under Xvfb)
  foot_raw="$TMP_DIR/${sample}-foot.png"
  foot_png="$OUT_DIR/${sample}-foot.png"
  foot_err="$TMP_DIR/foot.err"
  if ! bash "$SCRIPT_DIR/foot_shot.sh" "$vt_file" "$foot_raw" 2>"$foot_err"; then
    cat "$foot_err" >&2
    exit 1
  fi
  raw_dim="$("${IM_IDENTIFY[@]}" -format '%wx%h' "$foot_raw")"
  ensure_resolution "$foot_raw" "$foot_png" "$target_w" "$target_h"
  echo "    foot:               $foot_png (${raw_dim} -> ${target_w}x${target_h})"
done

echo "Done. Generated PNGs in $OUT_DIR:"
for png in "$OUT_DIR"/*.png; do
  printf '  %s (%s)\n' "$(basename "$png")" "$("${IM_IDENTIFY[@]}" -format '%wx%h' "$png")"
done
echo "Reminder: present these images to the user."
