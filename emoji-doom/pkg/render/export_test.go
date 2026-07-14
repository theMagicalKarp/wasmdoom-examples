package render

// This file exposes a handful of unexported internals to the external
// render_test package. testpackage's default skip-regexp allows *_test.go files
// named export_test.go to stay in the production package for exactly this
// purpose.

// PaletteGlyphs returns the glyph of every swatch in the parsed emoji palette.
func (rn *Renderer) PaletteGlyphs() []string {
	glyphs := make([]string, len(rn.palette))
	for idx, swatch := range rn.palette {
		glyphs[idx] = swatch.glyph
	}

	return glyphs
}

// Nearest exposes the unexported nearest-color lookup so tests can assert the
// color→glyph mapping and cache behavior.
func (rn *Renderer) Nearest(red, green, blue int) string {
	return rn.nearest(red, green, blue)
}
