// Package input maps terminal input — Bubble Tea key strings — to wasmdoom
// keycodes, porting the feasible subset of upstream wasmdoom's
// web/src/input.ts KEY_MAP to a terminal.
package input

import (
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
)

// decimalRadix is the base used when parsing function-key digits ("f12" -> 12).
const decimalRadix = 10

// Mapper resolves Bubble Tea key strings to wasmdoom keycodes. It owns the
// static key table so it stays a value rather than package-level state; build
// one with New and reuse it for the session.
type Mapper struct {
	keys map[string]int
}

// New returns a Mapper with the static key table populated. The contiguous
// ranges (weapon digits 1-7, function keys F1-F12) are resolved in Lookup rather
// than enumerated here.
//
// Keys from upstream input.ts that a terminal cannot express are omitted:
// ShiftLeft (RUN) is a held modifier and terminals emit no key-up, so run
// can't be driven this way.
func New() *Mapper {
	return &Mapper{keys: map[string]int{
		// Movement — arrows and WASD. MOVE_FORWARD/BACKWARD share codes with UP/DOWN.
		"up":    doom.KeyUp,
		"down":  doom.KeyDown,
		"left":  doom.KeyLeft,
		"right": doom.KeyRight,
		"w":     doom.KeyUp,
		"s":     doom.KeyDown,
		"a":     doom.KeyStrafeLeft,
		"d":     doom.KeyStrafeRight,
		",":     doom.KeyStrafeLeft,
		".":     doom.KeyStrafeRight,

		// Combat / interaction.
		"space": doom.KeyFire,
		"e":     doom.KeyUse,

		// Menus and automap.
		"enter":     doom.KeyMenuConfirm,
		"esc":       doom.KeyMenuOpen,
		"q":         doom.KeyMenuOpen,
		"backspace": doom.KeyMenuBack,
		"tab":       doom.KeyAutomap,

		// View size.
		"-": doom.KeyViewSizeDown,
		"=": doom.KeyViewSizeUp,

		// Automap controls.
		"f": doom.KeyAutomapFollow,
		"g": doom.KeyAutomapGrid,
		"m": doom.KeyAutomapMark,
		"c": doom.KeyAutomapClearMark,
		"0": doom.KeyAutomapGoBig,
	}}
}

// Lookup resolves a Bubble Tea key string to a wasmdoom keycode, covering the
// static key table plus the contiguous weapon-select digits 1-7 and function
// keys F1-F12.
func (m *Mapper) Lookup(key string) (int, bool) {
	if code, ok := m.keys[key]; ok {
		return code, true
	}

	if len(key) == 1 && key[0] >= '1' && key[0] <= '7' {
		return doom.KeyWeapon1 + int(key[0]-'1'), true
	}

	if num, ok := functionKey(key); ok {
		return doom.KeyF1 + num, true
	}

	return 0, false
}

// functionKey parses "f1".."f12" into a 0-based offset from F1.
func functionKey(name string) (int, bool) {
	if len(name) < 2 || name[0] != 'f' {
		return 0, false
	}

	num := 0

	for _, c := range name[1:] {
		if c < '0' || c > '9' {
			return 0, false
		}

		num = num*decimalRadix + int(c-'0')
	}

	if num < 1 || num > 12 {
		return 0, false
	}

	return num - 1, true
}
