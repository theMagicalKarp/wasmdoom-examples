package render

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// paletteData is the emoji swatch table, embedded as data so it lives outside
// Go source rather than as package-level state: each non-comment line is
// "<glyph> <r> <g> <b>", grouped by hue. New parses it into the Renderer, so the
// table is owned by a value.
//
//go:embed palette.txt
var paletteData []byte

// colorChannels is the count of R,G,B values after the glyph on a palette line;
// with the glyph itself that makes swatchFields whitespace-separated fields.
const (
	colorChannels = 3
	swatchFields  = colorChannels + 1
)

// errBadSwatch marks a malformed line in the embedded palette table. The table
// is embedded at build time, so reaching this is a programmer error.
var errBadSwatch = errors.New("malformed palette swatch")

// parsePalette parses the embedded swatch table. Blank lines and lines starting
// with '#' are ignored; every other line must be "<glyph> <r> <g> <b>".
func parsePalette(data []byte) ([]emojiSwatch, error) {
	var swatches []emojiSwatch

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		swatch, err := parseSwatch(line)
		if err != nil {
			return nil, err
		}

		swatches = append(swatches, swatch)
	}

	err := scanner.Err()
	if err != nil {
		return nil, fmt.Errorf("read palette: %w", err)
	}

	return swatches, nil
}

// parseSwatch parses one "<glyph> <r> <g> <b>" line into an emojiSwatch.
func parseSwatch(line string) (emojiSwatch, error) {
	fields := strings.Fields(line)
	if len(fields) != swatchFields {
		return emojiSwatch{glyph: "", r: 0, g: 0, b: 0},
			fmt.Errorf("%w: %q has %d fields, want %d", errBadSwatch, line, len(fields), swatchFields)
	}

	channels := [colorChannels]int{}

	for idx, field := range fields[1:] {
		value, err := strconv.Atoi(field)
		if err != nil {
			return emojiSwatch{glyph: "", r: 0, g: 0, b: 0},
				fmt.Errorf("%w: %q: %w", errBadSwatch, line, err)
		}

		channels[idx] = value
	}

	return emojiSwatch{glyph: fields[0], r: channels[0], g: channels[1], b: channels[2]}, nil
}
