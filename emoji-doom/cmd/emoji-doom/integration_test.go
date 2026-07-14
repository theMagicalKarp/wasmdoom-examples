package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/render"
)

// TestBootAndRenderFrame is a full end-to-end integration test: boot the engine
// with a real IWAD, tick past the initial black screen, and confirm we render a
// varied emoji frame (not a blank/uniform screen). It skips unless EMOJIDOOM_WAD
// points at a WAD, so CI — which has no WAD — passes without it.
func TestBootAndRenderFrame(t *testing.T) {
	t.Parallel()

	path := os.Getenv("EMOJIDOOM_WAD")
	if path == "" {
		t.Skip("set EMOJIDOOM_WAD to a DOOM IWAD to run the boot integration test")
	}

	ctx := context.Background()
	engine := bootEngine(t, path)

	// Tick a few seconds of game time to move past the initial blank frame into
	// the title screen.
	for i := range 105 {
		err := engine.Tick(ctx)
		if err != nil {
			t.Fatalf("Tick %d: %v", i, err)
		}
	}

	pixels, err := engine.Framebuffer(ctx)
	if err != nil {
		t.Fatalf("Framebuffer: %v", err)
	}

	palette, err := engine.Palette(ctx)
	if err != nil {
		t.Fatalf("Palette: %v", err)
	}

	frame := render.New().Frame(pixels, palette, 40, 30)

	distinct := countDistinctRunes(frame)
	if distinct < 3 {
		t.Fatalf("expected a varied emoji frame, got %d distinct runes:\n%s", distinct, frame)
	}

	t.Logf("rendered title frame (%d distinct runes):\n%s", distinct, frame)

	if !strings.Contains(frame, "\n") {
		t.Fatal("frame has no rows")
	}
}

// bootEngine loads the WAD at path and boots the engine, registering cleanup and
// failing the test on any error.
func bootEngine(t *testing.T, path string) *doom.Doom {
	t.Helper()

	wad, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatalf("read WAD: %v", err)
	}

	ctx := context.Background()

	engine, err := doom.NewDoom(ctx, doom.WASM)
	if err != nil {
		t.Fatalf("NewDoom: %v", err)
	}

	t.Cleanup(func() { _ = engine.Close(ctx) })

	err = engine.LoadWAD(ctx, wad)
	if err != nil {
		t.Fatalf("LoadWAD: %v", err)
	}

	opts := doom.Options{
		Mode: "", Skill: 0, Episode: 0, Turbo: 0,
		Warp: "", NoMonsters: false, Respawn: false, Fast: false,
	}

	err = engine.Init(ctx, opts.Argv(filepath.Base(path)))
	if err != nil {
		t.Fatalf("Init: %v", err)
	}

	return engine
}

// countDistinctRunes counts the distinct non-newline runes in a rendered frame.
func countDistinctRunes(frame string) int {
	distinct := map[rune]bool{}

	for _, r := range frame {
		if r != '\n' {
			distinct[r] = true
		}
	}

	return len(distinct)
}
