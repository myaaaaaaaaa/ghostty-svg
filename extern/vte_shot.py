#!/usr/bin/python3
"""Render raw VT escape sequences from stdin to a PNG using VTE (PyGObject + GTK3).

Uses system /usr/bin/python3 so prebuilt python3-gi / gir1.2-gtk-3.0 /
gir1.2-vte-2.91 packages work without compiling PyGObject from source.
"""

import argparse
import sys

import gi

gi.require_version("Gdk", "3.0")
gi.require_version("Gtk", "3.0")
gi.require_version("Pango", "1.0")
gi.require_version("Vte", "2.91")
from gi.repository import Gdk, GLib, Gtk, Pango, Vte

READY_POLL_MS = 25
READY_MAX_TRIES = 200  # 5s max wait for OffscreenWindow allocation
SETTLE_DELAY_MS = 250  # generous delay for VTE to drain feed() and repaint
PUMP_ITERATIONS = 50


def parse_size(raw: str) -> tuple[int, int]:
    parts = raw.lower().split("x", 1)
    if len(parts) != 2:
        raise argparse.ArgumentTypeError("expected WxH (e.g. 80x24)")
    try:
        cols, rows = int(parts[0]), int(parts[1])
    except ValueError as exc:
        raise argparse.ArgumentTypeError("width and height must be integers") from exc
    if cols < 1 or rows < 1:
        raise argparse.ArgumentTypeError("width and height must be >= 1")
    return cols, rows


def pump_events(iterations: int = PUMP_ITERATIONS) -> None:
    for _ in range(iterations):
        while Gtk.events_pending():
            Gtk.main_iteration_do(False)


def render_vt_to_png(
    data: bytes,
    out_path: str,
    cols: int = 80,
    rows: int = 24,
    font_desc: str = "Monospace 12",
    show_cursor: bool = False,
) -> tuple[int, int, int, int]:
    term = Vte.Terminal()
    term.set_scrollback_lines(0)
    term.set_cursor_blink_mode(Vte.CursorBlinkMode.OFF)
    term.set_font(Pango.FontDescription.from_string(font_desc))
    term.set_size(cols, rows)

    bg = Gdk.RGBA()
    bg.parse("#171717")
    fg = Gdk.RGBA()
    fg.parse("#dddddd")
    term.set_colors(fg, bg, None)

    win = Gtk.OffscreenWindow()
    try:
        win.add(term)
        win.show_all()
        pump_events()

        cell_w = term.get_char_width()
        cell_h = term.get_char_height()
        # Account for VTE's theme/widget padding (typically 1px on each side).
        pad = term.get_style_context().get_padding(Gtk.StateFlags.NORMAL)
        width = cols * cell_w
        height = rows * cell_h
        win_w = width + pad.left + pad.right
        win_h = height + pad.top + pad.bottom
        term.set_size_request(win_w, win_h)
        win.resize(win_w, win_h)

        tries = 0
        error: RuntimeError | None = None

        def fail(msg: str) -> bool:
            nonlocal error
            error = RuntimeError(msg)
            Gtk.main_quit()
            return GLib.SOURCE_REMOVE

        def on_ready() -> bool:
            nonlocal tries
            actual_cols = term.get_column_count()
            actual_rows = term.get_row_count()
            if actual_cols != cols or actual_rows != rows:
                tries += 1
                if tries < READY_MAX_TRIES:
                    return GLib.SOURCE_CONTINUE
                return fail(
                    f"VTE grid mismatch: expected {cols}x{rows}, got {actual_cols}x{actual_rows} "
                    f"(win {win_w}x{win_h}, alloc {term.get_allocated_width()}x{term.get_allocated_height()}, "
                    f"cell {cell_w}x{cell_h}, pad l={pad.left} r={pad.right} t={pad.top} b={pad.bottom})"
                )

            payload = data if show_cursor else data + b"\x1b[?25l"
            term.feed(payload)
            tries = 0
            GLib.timeout_add(SETTLE_DELAY_MS, capture)
            return GLib.SOURCE_REMOVE

        def capture() -> bool:
            nonlocal tries
            pump_events()
            pixbuf = win.get_pixbuf()
            if pixbuf is None:
                tries += 1
                if tries < READY_MAX_TRIES:
                    return GLib.SOURCE_CONTINUE
                return fail("OffscreenWindow.get_pixbuf() returned None")
            if pixbuf.get_width() != width or pixbuf.get_height() != height:
                pixbuf = pixbuf.new_subpixbuf(pad.left, pad.top, width, height)
            pixbuf.savev(out_path, "png", [], [])
            Gtk.main_quit()
            return GLib.SOURCE_REMOVE

        GLib.timeout_add(READY_POLL_MS, on_ready)
        Gtk.main()

        if error is not None:
            raise error
        return width, height, cell_w, cell_h
    finally:
        win.destroy()


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Render VT escape sequences from stdin to PNG using VTE."
    )
    parser.add_argument("-o", "--output", required=True, help="Output PNG path")
    parser.add_argument(
        "-s", "--size", type=parse_size, default=(80, 24), help="Terminal size WxH (default: 80x24)"
    )
    parser.add_argument(
        "-f", "--font", default="Monospace 12", help="Pango font description (default: 'Monospace 12')"
    )
    parser.add_argument(
        "--show-cursor", action="store_true", help="Do not hide the cursor before rendering"
    )
    args = parser.parse_args()

    data = sys.stdin.buffer.read()
    cols, rows = args.size
    w, h, cw, ch = render_vt_to_png(
        data,
        args.output,
        cols=cols,
        rows=rows,
        font_desc=args.font,
        show_cursor=args.show_cursor,
    )
    print(f"Wrote {args.output} ({w}x{h}, cell {cw}x{ch})", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
