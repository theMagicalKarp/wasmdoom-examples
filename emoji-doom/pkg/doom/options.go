package doom

import (
	"strconv"
	"strings"
)

// flagMode is the wasmdoom argv flag that selects the game mode.
const flagMode = "-mode"

// Options are the emoji-doom-exposed subset of the DOOM command-line flags that
// the wasmdoom engine recognizes (parsed by D_DoomMain). Each field maps to one
// argv flag; Argv translates a populated Options into the token list handed to
// Init.
type Options struct {
	// Mode overrides the game mode. When empty, Argv derives it from the WAD
	// filename via GameModeForWad.
	Mode string

	Skill   int    // -skill 1..5 (0 = omit)
	Episode int    // -episode n (0 = omit)
	Turbo   int    // -turbo 10..400 percent (0 = omit)
	Warp    string // -warp "<map>" or "<episode> <map>" (empty = omit)

	NoMonsters bool // -nomonsters
	Respawn    bool // -respawn
	Fast       bool // -fast
}

// Argv renders the options into wasmdoom's argv token list. wadBase is the WAD's
// base filename, used to derive -mode when Mode is unset. The engine is always
// told a -mode; the remaining flags are emitted only when set.
func (o Options) Argv(wadBase string) []string {
	mode := o.Mode
	if mode == "" {
		mode = GameModeForWad(wadBase)
	}

	argv := []string{flagMode, mode}

	if o.Skill > 0 {
		argv = append(argv, "-skill", strconv.Itoa(o.Skill))
	}

	if o.Episode > 0 {
		argv = append(argv, "-episode", strconv.Itoa(o.Episode))
	}

	if o.Warp != "" {
		argv = append(argv, "-warp")
		argv = append(argv, strings.Fields(o.Warp)...)
	}

	if o.Turbo > 0 {
		argv = append(argv, "-turbo", strconv.Itoa(o.Turbo))
	}

	if o.NoMonsters {
		argv = append(argv, "-nomonsters")
	}

	if o.Respawn {
		argv = append(argv, "-respawn")
	}

	if o.Fast {
		argv = append(argv, "-fast")
	}

	return argv
}
