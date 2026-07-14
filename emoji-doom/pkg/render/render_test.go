package render_test

import (
	"testing"

	"github.com/mattn/go-runewidth"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/render"
)

// TestPaletteGlyphWidths guards against emoji that render one cell wide, which
// would shift the rest of their row and jag the whole grid. Every glyph must be
// two cells wide and free of VS16 (U+FE0F) text-default sequences.
func TestPaletteGlyphWidths(t *testing.T) {
	t.Parallel()

	for _, glyph := range render.New().PaletteGlyphs() {
		if w := runewidth.StringWidth(glyph); w != 2 {
			t.Errorf("emoji %q has terminal width %d, want 2 (misaligns the grid)", glyph, w)
		}

		for _, r := range glyph {
			if r == 0xFE0F {
				t.Errorf("emoji %q contains VS16 (U+FE0F); text-default glyphs often render 1-wide", glyph)
			}
		}
	}
}

func TestNearest(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		r, g, b int
		want    string
	}{
		{"black", 0, 0, 0, "⬛"},
		{"white", 255, 255, 255, "⬜"},
		{"red", 255, 0, 0, "🔴"},
		{"green", 0, 200, 0, "✅"},
		{"blue", 0, 0, 255, "🟦"},
	}

	renderer := render.New()

	for _, testCase := range cases {
		if got := renderer.Nearest(testCase.r, testCase.g, testCase.b); got != testCase.want {
			t.Errorf("nearest(%s) = %q, want %q", testCase.name, got, testCase.want)
		}
		// Second call must hit the cache and return the same glyph.
		if got := renderer.Nearest(testCase.r, testCase.g, testCase.b); got != testCase.want {
			t.Errorf("cached nearest(%s) = %q, want %q", testCase.name, got, testCase.want)
		}
	}
}

func TestGridSize(t *testing.T) {
	t.Parallel()

	const chrome = 2

	cases := []struct{ w, h int }{
		{200, 55}, // wide+short: height-bound
		{80, 100}, // narrow+tall: width-bound
		{300, 300},
		{20, 8},
		{1, 1},
	}
	for _, testCase := range cases {
		cols, rows := render.GridSize(testCase.w, testCase.h, chrome)
		// Never exceeds the available cell area (no cropping, no scroll).
		if cols*2 > testCase.w && testCase.w >= 2 {
			t.Errorf("GridSize(%d,%d): cols*2=%d exceeds width %d", testCase.w, testCase.h, cols*2, testCase.w)
		}

		if rows > testCase.h-chrome && testCase.h-chrome >= 1 {
			t.Errorf("GridSize(%d,%d): rows=%d exceeds avail height %d", testCase.w, testCase.h, rows, testCase.h-chrome)
		}

		if cols < 1 || rows < 1 {
			t.Errorf("GridSize(%d,%d) = (%d,%d): must be >= 1", testCase.w, testCase.h, cols, rows)
		}
	}

	// No hard cap: a large terminal must yield a proportionally large grid.
	if cols, _ := render.GridSize(400, 400, 2); cols <= 64 {
		t.Errorf("expected cols > 64 on a large terminal, got %d", cols)
	}
}
