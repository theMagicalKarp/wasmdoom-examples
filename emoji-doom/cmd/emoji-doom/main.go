// Command emoji-doom plays DOOM in your terminal, rendering each wasmdoom
// framebuffer as a grid of emoji.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/internal/tui"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
)

// errUsage carries the help text shown when no usable WAD is provided. It is a
// static sentinel so usageError can wrap it (rather than build a dynamic error).
var errUsage = errors.New(`emoji-doom plays DOOM in your terminal, rendered as emoji, but it needs a DOOM
IWAD to boot. Pass one with -wad, as the first argument, or via EMOJIDOOM_WAD:

    emoji-doom /path/to/DOOM1.WAD
    emoji-doom -wad /path/to/DOOM1.WAD -skill 4 -warp "1 3"
    EMOJIDOOM_WAD=/path/to/DOOM1.WAD emoji-doom

The shareware DOOM1.WAD is freely redistributable and easy to find online
(e.g. bundled with the 'doom-wad-shareware' package on many Linux distros)`)

func run() error {
	var opts doom.Options

	wadPath := registerFlags(&opts)

	path, err := resolveWAD(*wadPath)
	if err != nil {
		return err
	}

	wad, err := readWAD(path)
	if err != nil {
		return err
	}

	ctx := context.Background()

	engine, err := doom.NewDoom(ctx, doom.WASM)
	if err != nil {
		return fmt.Errorf("create engine: %w", err)
	}

	defer func() { _ = engine.Close(ctx) }()

	err = engine.LoadWAD(ctx, wad)
	if err != nil {
		return fmt.Errorf("load WAD: %w", err)
	}

	base := filepath.Base(path)

	err = engine.Init(ctx, opts.Argv(base))
	if err != nil {
		return fmt.Errorf("boot engine: %w", err)
	}

	mode := opts.Mode
	if mode == "" {
		mode = doom.GameModeForWad(base)
	}

	// Alt-screen and keyboard enhancements are declared by the model's View in
	// Bubble Tea v2, so the program itself takes no such options.
	return runProgram(tui.New(engine, mode))
}

// registerFlags declares the CLI flags on the default flag set, filling opts,
// and returns the -wad flag value. It parses os.Args as a side effect.
func registerFlags(opts *doom.Options) *string {
	wadPath := flag.String("wad", "", "path to a DOOM IWAD (overrides the positional arg and $EMOJIDOOM_WAD)")

	// DOOM engine flags — each maps to a wasmdoom argv option via doom.Options.
	flag.StringVar(&opts.Mode, "mode", "",
		"game mode override (shareware/registered/commercial/retail); "+
			"default derived from the WAD filename")
	flag.IntVar(&opts.Skill, "skill", 0, "skill level 1-5 (-skill)")
	flag.IntVar(&opts.Episode, "episode", 0, "starting episode (-episode)")
	flag.IntVar(&opts.Turbo, "turbo", 0, "movement speed percentage 10-400 (-turbo)")
	flag.StringVar(&opts.Warp, "warp", "", `warp to a level: "<map>" or "<episode> <map>" (-warp)`)
	flag.BoolVar(&opts.NoMonsters, "nomonsters", false, "start with no monsters (-nomonsters)")
	flag.BoolVar(&opts.Respawn, "respawn", false, "monsters respawn (-respawn)")
	flag.BoolVar(&opts.Fast, "fast", false, "fast monsters (-fast)")
	flag.Parse()

	return wadPath
}

// runProgram runs the Bubble Tea program and surfaces any engine error the
// session ended with.
func runProgram(m *tui.Model) error {
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return fmt.Errorf("run program: %w", err)
	}

	fm, ok := final.(*tui.Model)
	if !ok {
		return nil
	}

	err = fm.Err()
	if err != nil {
		return fmt.Errorf("engine session ended with an error: %w", err)
	}

	return nil
}

// resolveWAD determines the IWAD path from the -wad flag (preferred), the first
// positional argument, or the EMOJIDOOM_WAD env var, in that order. Any flags
// that follow the positional WAD path are parsed too, so both
// "emoji-doom -skill 4 WAD" and "emoji-doom WAD -skill 4" work.
func resolveWAD(wadFlag string) (string, error) {
	if wadFlag != "" {
		return wadFlag, nil
	}

	args := flag.Args()
	if len(args) == 0 {
		env := os.Getenv("EMOJIDOOM_WAD")
		if env == "" {
			return "", usageError("no WAD given")
		}

		return env, nil
	}

	if len(args) > 1 {
		// Pick up any flags placed after the positional WAD.
		err := flag.CommandLine.Parse(args[1:])
		if err != nil {
			return "", fmt.Errorf("parse trailing flags: %w", err)
		}
	}

	return args[0], nil
}

// readWAD reads and validates the IWAD bytes.
func readWAD(path string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, usageError(fmt.Sprintf("cannot read WAD %q: %v", path, err))
	}

	if len(data) < 4 || (string(data[:4]) != "IWAD" && string(data[:4]) != "PWAD") {
		return nil, usageError(fmt.Sprintf("%q is not a DOOM WAD (missing IWAD/PWAD header)", path))
	}

	return data, nil
}

// usageError wraps the static usage help with a specific reason.
func usageError(reason string) error {
	return fmt.Errorf("%s\n\n%w", reason, errUsage)
}

func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "emoji-doom:", err)
		os.Exit(1)
	}
}
