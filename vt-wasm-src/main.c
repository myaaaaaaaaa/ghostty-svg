#include <ghostty/vt.h>

__attribute__((import_name("getc"))) int host_getc(void);
__attribute__((import_name("putcp"))) void host_putcp(uint32_t cp);
__attribute__((import_name("putcell"))) void host_putcell(
    uint32_t x,
    uint32_t y,
    uint32_t flags,
    int32_t fg_rgb,
    int32_t bg_rgb,
    int32_t ul_rgb,
    uint32_t wide,
    uint32_t wrap);

static int32_t pack_rgb(GhosttyColorRgb c) {
  return ((int32_t)c.r << 16) | ((int32_t)c.g << 8) | c.b;
}

static int32_t resolve_color(
    GhosttyStyleColor c,
    const GhosttyColorRgb palette[256],
    int32_t fallback) {
  switch (c.tag) {
    case GHOSTTY_STYLE_COLOR_RGB:
      return pack_rgb(c.value.rgb);
    case GHOSTTY_STYLE_COLOR_PALETTE:
      return pack_rgb(palette[c.value.palette]);
    default:
      return fallback;
  }
}

__attribute__((export_name("run")))
void run(uint16_t cols, uint16_t rows) {
  GhosttyTerminal terminal;
  if (ghostty_terminal_new(NULL, &terminal, cols, rows) != GHOSTTY_SUCCESS) {
    return;
  }

  // Enable DEC mode 2027 so multi-codepoint grapheme clusters stay together.
  ghostty_terminal_vt_write(terminal, (const uint8_t *)"\x1b[?2027h", 8);
  for (int ch; (ch = host_getc()) >= 0;) {
    uint8_t byte = (uint8_t)ch;
    ghostty_terminal_vt_write(terminal, &byte, 1);
  }

  GhosttyColorRgb palette[256], fg = {0xff, 0xff, 0xff}, bg = {0, 0, 0};
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLOR_PALETTE, palette);
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND, &fg);
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND, &bg);
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLS, &cols);
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_ROWS, &rows);
  int32_t default_fg = pack_rgb(fg), default_bg = pack_rgb(bg);

  uint32_t *cp_buf = NULL;
  size_t cp_cap = 0;

  for (uint16_t row = 0; row < rows; row++) {
    for (uint16_t col = 0; col < cols; col++) {
      GhosttyPoint pt = {
          .tag = GHOSTTY_POINT_TAG_ACTIVE,
          .value.coordinate = {.x = col, .y = row},
      };
      GhosttyGridRef ref;
      if (ghostty_terminal_grid_ref(terminal, pt, &ref) != GHOSTTY_SUCCESS) {
        continue;
      }

      size_t cp_count = 0;
      GhosttyResult gr = ghostty_grid_ref_graphemes(&ref, cp_buf, cp_cap, &cp_count);
      if (gr == GHOSTTY_OUT_OF_SPACE) {
        cp_buf = (uint32_t *)ghostty_alloc(NULL, (cp_cap = cp_count) * sizeof(*cp_buf));
        gr = ghostty_grid_ref_graphemes(&ref, cp_buf, cp_cap, &cp_count);
      }
      if (gr == GHOSTTY_SUCCESS) {
        for (size_t i = 0; i < cp_count; i++) {
          host_putcp(cp_buf[i]);
        }
      }

      GhosttyRow grid_row;
      ghostty_grid_ref_row(&ref, &grid_row);
      bool wrap = false;
      ghostty_row_get(grid_row, GHOSTTY_ROW_DATA_WRAP, &wrap);

      GhosttyCell cell;
      ghostty_grid_ref_cell(&ref, &cell);
      GhosttyCellWide wide;
      ghostty_cell_get(cell, GHOSTTY_CELL_DATA_WIDE, &wide);

      GhosttyStyle style;
      ghostty_grid_ref_style(&ref, &style);
      int32_t bg_rgb = resolve_color(style.bg_color, palette, default_bg);

      GhosttyCellContentTag tag;
      ghostty_cell_get(cell, GHOSTTY_CELL_DATA_CONTENT_TAG, &tag);
      if (tag == GHOSTTY_CELL_CONTENT_BG_COLOR_RGB) {
        GhosttyColorRgb cell_bg;
        ghostty_cell_get(cell, GHOSTTY_CELL_DATA_COLOR_RGB, &cell_bg);
        bg_rgb = pack_rgb(cell_bg);
      } else if (tag == GHOSTTY_CELL_CONTENT_BG_COLOR_PALETTE) {
        GhosttyColorPaletteIndex idx;
        ghostty_cell_get(cell, GHOSTTY_CELL_DATA_COLOR_PALETTE, &idx);
        bg_rgb = pack_rgb(palette[idx]);
      }

      host_putcell(
          col,
          row,
          style.flags,
          resolve_color(style.fg_color, palette, default_fg),
          bg_rgb,
          resolve_color(style.underline_color, palette, -1),
          (uint32_t)wide,
          wrap);
    }
  }
}
