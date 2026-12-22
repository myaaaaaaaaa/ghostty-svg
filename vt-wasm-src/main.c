#include <ghostty/vt.h>
#include <stdbool.h>
#include <stdint.h>

__attribute__((import_module("env"), import_name("getc")))
extern int host_getc(void);

__attribute__((import_module("env"), import_name("putcp")))
extern void host_putcp(uint32_t codepoint);

__attribute__((import_module("env"), import_name("putcell")))
extern void host_putcell(
    uint32_t x,
    uint32_t y,
    uint32_t flags,
    uint32_t fg_rgb,
    uint32_t bg_rgb,
    int32_t ul_rgb,
    uint32_t wide,
    uint32_t wrap);

static uint32_t pack_rgb(GhosttyColorRgb c) {
  return ((uint32_t)c.r << 16) | ((uint32_t)c.g << 8) | (uint32_t)c.b;
}

static uint32_t resolve_style_color(
    GhosttyStyleColor c,
    const GhosttyColorRgb palette[256],
    uint32_t fallback) {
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
void run(uint32_t init_cols, uint32_t init_rows) {
  uint16_t term_cols = init_cols == 0 ? 80 : (init_cols > 65535 ? 65535 : (uint16_t)init_cols);
  uint16_t term_rows = init_rows == 0 ? 24 : (init_rows > 65535 ? 65535 : (uint16_t)init_rows);

  GhosttyTerminal terminal;
  if (ghostty_terminal_new(NULL, &terminal, term_cols, term_rows) != GHOSTTY_SUCCESS) {
    return;
  }

  // Enable DEC mode 2027 so multi-codepoint grapheme clusters stay together.
  const uint8_t mode_2027[] = "\x1b[?2027h";
  ghostty_terminal_vt_write(terminal, mode_2027, sizeof(mode_2027) - 1);

  int ch;
  while ((ch = host_getc()) >= 0) {
    uint8_t byte = (uint8_t)ch;
    ghostty_terminal_vt_write(terminal, &byte, 1);
  }

  GhosttyColorRgb palette[256];
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLOR_PALETTE, palette);

  GhosttyColorRgb fg_color;
  uint32_t default_fg = 0xffffff;
  if (ghostty_terminal_get(
          terminal, GHOSTTY_TERMINAL_DATA_COLOR_FOREGROUND, &fg_color) ==
      GHOSTTY_SUCCESS) {
    default_fg = pack_rgb(fg_color);
  }

  GhosttyColorRgb bg_color;
  uint32_t default_bg = 0x000000;
  if (ghostty_terminal_get(
          terminal, GHOSTTY_TERMINAL_DATA_COLOR_BACKGROUND, &bg_color) ==
      GHOSTTY_SUCCESS) {
    default_bg = pack_rgb(bg_color);
  }

  uint16_t cols = 0, rows = 0;
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_COLS, &cols);
  ghostty_terminal_get(terminal, GHOSTTY_TERMINAL_DATA_ROWS, &rows);

  uint32_t *cp_buf = NULL;
  size_t cp_cap = 0;

  for (uint16_t row = 0; row < rows; row++) {
    GhosttyGridRef row_ref = {0};
    GhosttyPoint row_pt = {
      .tag = GHOSTTY_POINT_TAG_ACTIVE,
      .value = { .coordinate = { .x = 0, .y = row } },
    };
    ghostty_terminal_grid_ref(terminal, row_pt, &row_ref);

    GhosttyRow grid_row;
    ghostty_grid_ref_row(&row_ref, &grid_row);

    bool wrap = false;
    ghostty_row_get(grid_row, GHOSTTY_ROW_DATA_WRAP, &wrap);

    for (uint16_t col = 0; col < cols; col++) {
      GhosttyGridRef ref = {0};
      GhosttyPoint pt = {
        .tag = GHOSTTY_POINT_TAG_ACTIVE,
        .value = { .coordinate = { .x = col, .y = row } },
      };
      if (ghostty_terminal_grid_ref(terminal, pt, &ref) != GHOSTTY_SUCCESS) {
        continue;
      }

      GhosttyCell cell;
      if (ghostty_grid_ref_cell(&ref, &cell) != GHOSTTY_SUCCESS) {
        continue;
      }

      size_t cp_count = 0;
      GhosttyResult gr;
      while ((gr = ghostty_grid_ref_graphemes(&ref, cp_buf, cp_cap, &cp_count)) ==
             GHOSTTY_OUT_OF_SPACE) {
        if (cp_buf != NULL) {
          ghostty_free(NULL, (uint8_t *)cp_buf, cp_cap * sizeof(uint32_t));
        }
        cp_cap = cp_count;
        cp_buf = (uint32_t *)ghostty_alloc(NULL, cp_cap * sizeof(uint32_t));
        if (cp_buf == NULL) {
          cp_cap = 0;
          break;
        }
      }
      if (gr == GHOSTTY_SUCCESS) {
        for (size_t i = 0; i < cp_count; i++) {
          host_putcp(cp_buf[i]);
        }
      }

      GhosttyCellWide wide = GHOSTTY_CELL_WIDE_NARROW;
      ghostty_cell_get(cell, GHOSTTY_CELL_DATA_WIDE, &wide);

      GhosttyStyle style;
      ghostty_grid_ref_style(&ref, &style);

      uint32_t fg_rgb = resolve_style_color(style.fg_color, palette, default_fg);

      uint32_t bg_rgb;
      GhosttyCellContentTag content_tag = GHOSTTY_CELL_CONTENT_CODEPOINT;
      ghostty_cell_get(cell, GHOSTTY_CELL_DATA_CONTENT_TAG, &content_tag);
      if (content_tag == GHOSTTY_CELL_CONTENT_BG_COLOR_RGB) {
        GhosttyColorRgb cell_bg = {0};
        ghostty_cell_get(cell, GHOSTTY_CELL_DATA_COLOR_RGB, &cell_bg);
        bg_rgb = pack_rgb(cell_bg);
      } else if (content_tag == GHOSTTY_CELL_CONTENT_BG_COLOR_PALETTE) {
        GhosttyColorPaletteIndex bg_idx = 0;
        ghostty_cell_get(cell, GHOSTTY_CELL_DATA_COLOR_PALETTE, &bg_idx);
        bg_rgb = pack_rgb(palette[bg_idx]);
      } else {
        bg_rgb = resolve_style_color(style.bg_color, palette, default_bg);
      }

      int32_t ul_rgb = -1;
      if (style.underline_color.tag != GHOSTTY_STYLE_COLOR_NONE) {
        ul_rgb = (int32_t)resolve_style_color(style.underline_color, palette, fg_rgb);
      }

      host_putcell(
          col,
          row,
          style.flags,
          fg_rgb,
          bg_rgb,
          ul_rgb,
          (uint32_t)wide,
          wrap ? 1 : 0);
    }
  }

  if (cp_buf != NULL) {
    ghostty_free(NULL, (uint8_t *)cp_buf, cp_cap * sizeof(uint32_t));
  }

  ghostty_terminal_free(terminal);
}
