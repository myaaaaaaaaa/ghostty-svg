#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "Usage: $0 <input.vt> <output.png>" >&2
  exit 1
fi

VT_FILE="$(realpath "$1")"
OUT_PNG="$(realpath -m "$2")"
WIDTH="${FOOT_WIDTH:-800}"
HEIGHT="${FOOT_HEIGHT:-456}"

# Re-exec under Xvfb before creating any temp dir so nothing leaks on exec.
# We use weston --backend=x11 under Xvfb instead of --backend=headless because
# weston 13's headless backend exposes no wl_seat and foot 1.16.2 exits with
# "no seats available".
if [[ -z "${DISPLAY:-}" ]]; then
  exec xvfb-run -a -s "-screen 0 $((WIDTH + 64))x$((HEIGHT + 64))x24" "$0" "$VT_FILE" "$OUT_PNG"
fi

mkdir -p "$(dirname "$OUT_PNG")"

WORK_DIR="$(mktemp -d)"
export XDG_RUNTIME_DIR="$WORK_DIR/xdg"
CURSOR_DIR="$WORK_DIR/xcursor/blank/cursors"
mkdir -p "$XDG_RUNTIME_DIR" "$WORK_DIR/shots" "$CURSOR_DIR"
chmod 700 "$XDG_RUNTIME_DIR"

WESTON_PID=""
FOOT_PID=""
cleanup() {
  local pids=()
  [[ -n "$FOOT_PID" ]] && pids+=("$FOOT_PID")
  [[ -n "$WESTON_PID" ]] && pids+=("$WESTON_PID")
  if [[ ${#pids[@]} -gt 0 ]]; then
    kill "${pids[@]}" 2>/dev/null || true
    wait "${pids[@]}" 2>/dev/null || true
  fi
  rm -rf "$WORK_DIR"
}
trap cleanup EXIT

# Generate a 68-byte 1x1 transparent XCursor (v1 header, TOC, single ARGB=0
# image chunk) so foot's client-side I-beam pointer stays hidden.
printf 'Xcur\x10\x00\x00\x00\x00\x00\x01\x00\x01\x00\x00\x00\x02\x00\xfd\xff\x01\x00\x00\x00\x1c\x00\x00\x00\x24\x00\x00\x00\x02\x00\xfd\xff\x01\x00\x00\x00\x01\x00\x00\x00\x01\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00' >"$CURSOR_DIR/xterm"
for name in text ibeam left_ptr default pointer watch wait; do
  ln -sf xterm "$CURSOR_DIR/$name"
done

SOCKET="foot-weston-$$"
weston \
  --backend=x11 \
  --renderer=pixman \
  --shell=kiosk-shell.so \
  --width="$WIDTH" \
  --height="$HEIGHT" \
  --socket="$SOCKET" \
  --no-config \
  --idle-time=0 \
  --debug \
  --log="$WORK_DIR/weston.log" >/dev/null 2>&1 &
WESTON_PID=$!

for _ in $(seq 1 100); do
  [[ -S "$XDG_RUNTIME_DIR/$SOCKET" ]] && break
  if ! kill -0 "$WESTON_PID" 2>/dev/null; then
    echo "Error: weston exited unexpectedly" >&2
    cat "$WORK_DIR/weston.log" >&2 || true
    exit 1
  fi
  sleep 0.05
done
if [[ ! -S "$XDG_RUNTIME_DIR/$SOCKET" ]]; then
  echo "Error: weston socket did not appear" >&2
  cat "$WORK_DIR/weston.log" >&2 || true
  exit 1
fi

XCURSOR_PATH="$WORK_DIR/xcursor" XCURSOR_THEME=blank WAYLAND_DISPLAY="$SOCKET" foot \
  -c /dev/null \
  -f "${FOOT_FONT:-monospace:size=12}" \
  -o pad=0x0 \
  -o csd.preferred=none \
  -o colors.background=171717 \
  -o colors.foreground=dddddd \
  -o cursor.blink=no \
  -d info \
  sh -c 'printf "\033[?25l"; cat -- "$1"; sleep 30' _ "$VT_FILE" \
  2>"$WORK_DIR/foot.log" &
FOOT_PID=$!

# Generous settle wait for foot + weston to finish rendering.
sleep 2

WAYLAND_DISPLAY="$SOCKET" env -C "$WORK_DIR/shots" weston-screenshooter

shopt -s nullglob
shots=("$WORK_DIR/shots"/wayland-screenshot-*.png)
shopt -u nullglob
if [[ ${#shots[@]} -ne 1 ]]; then
  echo "Error: expected 1 screenshot, got ${#shots[@]}" >&2
  cat "$WORK_DIR/foot.log" >&2 || true
  cat "$WORK_DIR/weston.log" >&2 || true
  exit 1
fi

mv -f "${shots[0]}" "$OUT_PNG"
grep -E "cell width=" "$WORK_DIR/foot.log" >&2 || true
