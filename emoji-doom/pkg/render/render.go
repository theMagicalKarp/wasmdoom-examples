// Package render turns a wasmdoom 320x200 palette-indexed framebuffer into a
// grid of emoji, picking for each screen block the emoji nearest to the block's
// average color.
package render

import "strings"

// DOOM's native framebuffer is a 320x200 grid of 8-bit palette indices, and the
// palette is 256 entries of 3 bytes (RGB).
const (
	ScreenWidth   = 320
	ScreenHeight  = 200
	fbBytes       = ScreenWidth * ScreenHeight // 64000
	paletteStride = 3                          // bytes per palette entry (RGB)
	paletteBytes  = 256 * paletteStride        // 768
	brightness    = 30
)

// maxColorDist is a sentinel larger than any squared RGB distance, used to seed
// the nearest-color search.
const maxColorDist = 1 << 30

// emojiCellCols is the number of terminal columns one emoji occupies (~2).
const emojiCellCols = 2

// rgbMask keeps the packed 24-bit RGB cache key within uint32 range.
const rgbMask = 0xFFFFFF

// emojiSwatch is one conventional emoji tagged with a representative RGB color.
// Rendering picks, for each screen block, the swatch nearest to the block's
// average color — so DOOM's palette stays recognizable while every pixel is a
// literal emoji.
type emojiSwatch struct {
	glyph   string
	r, g, b int
}

// Renderer converts framebuffers to emoji grids. It memoizes the nearest-emoji
// lookup — a per-block palette scan — keyed by the block's average color, so
// repeated colors (the bulk of a DOOM frame) are resolved once. It is not safe
// for concurrent use.
type Renderer struct {
	cache   map[uint32]string
	palette []emojiSwatch
}

// New returns a Renderer with an empty lookup cache and the emoji palette parsed
// from the embedded swatch table. The table is embedded at build time, so a
// parse failure is a programmer error and panics.
func New() *Renderer {
	swatches, err := parsePalette(paletteData)
	if err != nil {
		panic(err)
	}

	return &Renderer{
		cache:   make(map[uint32]string),
		palette: swatches,
	}
}

// Frame renders a 320x200 palette-indexed framebuffer as a cols x rows grid of
// emoji. Each block is the average color of the source pixels it covers, mapped
// through the current palette and matched to the nearest emoji.
func (rn *Renderer) Frame(pixels, palette []byte, cols, rows int) string {
	if cols < 1 || rows < 1 || len(pixels) < fbBytes || len(palette) < paletteBytes {
		return ""
	}

	var builder strings.Builder

	builder.Grow(rows * (cols*4 + 1)) // emoji are multi-byte; rough reservation

	for blockY := range rows {
		yTop, yBottom := spanBounds(blockY, rows, ScreenHeight)

		for blockX := range cols {
			xLeft, xRight := spanBounds(blockX, cols, ScreenWidth)
			red, green, blue := blockColor(pixels, palette, yTop, yBottom, xLeft, xRight)
			builder.WriteString(rn.nearest(red, green, blue))
		}

		if blockY < rows-1 {
			builder.WriteByte('\n')
		}
	}

	return builder.String()
}

// nearest returns the palette glyph whose color is closest to (r,g,b) by squared
// Euclidean distance in RGB space, consulting (and populating) the cache first.
func (rn *Renderer) nearest(red, green, blue int) string {
	key := uint32((red<<16 | green<<8 | blue) & rgbMask) // r,g,b are averaged bytes in [0,255]
	if glyph, ok := rn.cache[key]; ok {
		return glyph
	}

	best := 0
	bestDist := maxColorDist

	for idx, swatch := range rn.palette {
		dr, dg, db := red-swatch.r+brightness, green-swatch.g+brightness, blue-swatch.b+brightness

		dist := dr*dr + dg*dg + db*db
		if dist < bestDist {
			bestDist = dist
			best = idx
		}
	}

	glyph := rn.palette[best].glyph
	rn.cache[key] = glyph

	return glyph
}

// spanBounds returns the [start, end) source-pixel span the index-th block of
// count blocks covers across size pixels, guaranteeing a non-empty span.
func spanBounds(index, count, size int) (int, int) {
	start := index * size / count

	end := (index + 1) * size / count
	if end <= start {
		end = start + 1
	}

	return start, end
}

// blockColor averages the palette-mapped RGB of the framebuffer pixels in the
// [yTop,yBottom) x [xLeft,xRight) block. The block is always non-empty, so the
// averaging divisor is at least one.
func blockColor(pixels, palette []byte, yTop, yBottom, xLeft, xRight int) (int, int, int) {
	var sumR, sumG, sumB, count int

	for y := yTop; y < yBottom; y++ {
		row := y * ScreenWidth
		for x := xLeft; x < xRight; x++ {
			entry := int(pixels[row+x]) * paletteStride
			sumR += int(palette[entry])
			sumG += int(palette[entry+1])
			sumB += int(palette[entry+2])
			count++
		}
	}

	return sumR / count, sumG / count, sumB / count
}

// Each emoji occupies ~2 terminal columns and renders roughly visually square,
// and DOOM displays at a 4:3 aspect. So a frame that is `cols` emoji wide should
// be cols*frameAspectH/frameAspectW tall to avoid stretching. Tune these if your
// terminal's cell aspect makes the picture look squished or stretched.
const (
	frameAspectW = 4
	frameAspectH = 3
)

// GridSize picks the largest correctly-proportioned (4:3) emoji grid that fits
// entirely within a termWidth x termHeight cell area — a "contain" fit: it grows
// to fill the screen without stretching or cropping, leaving small margins on
// the axis that isn't binding. chromeRows reserves space for the header line.
// It is recomputed on every terminal resize.
func GridSize(termWidth, termHeight, chromeRows int) (int, int) {
	availCols := termWidth / emojiCellCols // each emoji spans ~2 terminal columns
	availRows := termHeight - chromeRows

	if availCols < 1 {
		availCols = 1
	}

	if availRows < 1 {
		availRows = 1
	}

	// Prefer filling the full width; if the aspect-correct height would overflow,
	// fall back to filling the height so the whole frame stays visible.
	cols := availCols

	rows := cols * frameAspectH / frameAspectW
	if rows > availRows {
		rows = availRows

		cols = min(rows*frameAspectW/frameAspectH, availCols)
	}

	if cols < 1 {
		cols = 1
	}

	if rows < 1 {
		rows = 1
	}

	return cols, rows
}
