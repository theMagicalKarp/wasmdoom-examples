package tui_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/internal/tui"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
)

func TestViewCentered(t *testing.T) {
	t.Parallel()

	const (
		width  = 100
		height = 30
	)

	frame := "🐸🐸🐸\n🐸🐸🐸\n🐸🐸🐸"
	model := tui.NewViewModel("shareware", width, height, frame)
	lines := strings.Split(model.View().Content, "\n")

	if len(lines) != height {
		t.Fatalf("View() produced %d lines, want %d", len(lines), height)
	}
	// vertical centering leaves blank padding at top and bottom
	if strings.TrimSpace(lines[0]) != "" || strings.TrimSpace(lines[len(lines)-1]) != "" {
		t.Errorf("expected blank top/bottom padding, got top=%q bottom=%q", lines[0], lines[len(lines)-1])
	}
	// horizontal centering puts a left margin before the frame rows
	for _, ln := range lines {
		if strings.Contains(ln, "🐸") && !strings.HasPrefix(ln, " ") {
			t.Errorf("expected left margin before centered frame, got %q", ln)
		}
	}
}

// TestKeyFlow drives real v2 messages through Update against a booted engine,
// checking that key-release mode holds multiple keys at once. Skips without a
// WAD (like the other integration tests).
func TestKeyFlow(t *testing.T) {
	t.Parallel()

	path := os.Getenv("EMOJIDOOM_WAD")
	if path == "" {
		t.Skip("set EMOJIDOOM_WAD to run the key flow test")
	}

	engine := bootEngine(t, path)

	model := tui.New(engine, "shareware")
	model.EnableKeyReleases() // pretend the terminal supports the kitty protocol

	// Hold two movement keys at once (strafe-left 'a' + forward 'w').
	model.Update(tea.KeyPressMsg{Text: "a", Code: 'a', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: false})
	model.Update(tea.KeyPressMsg{Text: "w", Code: 'w', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: false})

	if !model.Down(doom.KeyStrafeLeft) || !model.Down(doom.KeyUp) {
		t.Fatalf("expected both a+w held")
	}
	// A key repeat for a held key must not re-register.
	model.Update(tea.KeyPressMsg{Text: "a", Code: 'a', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: true})

	if model.HeldKeys() != 2 {
		t.Fatalf("repeat changed held set to %d keys", model.HeldKeys())
	}
	// Release one; the other stays down.
	model.Update(tea.KeyReleaseMsg{Text: "a", Code: 'a', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: false})

	if model.Down(doom.KeyStrafeLeft) {
		t.Errorf("strafe-left should be released")
	}

	if !model.Down(doom.KeyUp) {
		t.Errorf("forward should still be held after releasing strafe")
	}
}

// TestKeyRepressRecoversFromLostRelease drives key-release mode and simulates a
// dropped KeyReleaseMsg (the key stays wedged in the held set). A subsequent
// genuine press — not a key-repeat — must re-register instead of being swallowed
// by the held-key dedupe, so e.g. the menu Enter keeps working. Skips without a
// WAD, like the other integration tests.
func TestKeyRepressRecoversFromLostRelease(t *testing.T) {
	t.Parallel()

	path := os.Getenv("EMOJIDOOM_WAD")
	if path == "" {
		t.Skip("set EMOJIDOOM_WAD to run the re-press recovery test")
	}

	engine := bootEngine(t, path)

	model := tui.New(engine, "shareware")
	model.EnableKeyReleases() // pretend the terminal supports the kitty protocol

	// Press Enter; it registers and is held awaiting a release that never comes.
	enter := tea.KeyPressMsg{Text: "", Code: '\r', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: false}
	model.Update(enter)

	if !model.Down(doom.KeyMenuConfirm) {
		t.Fatalf("expected Enter held after first press")
	}
	// The release is dropped, so Enter stays wedged in the held set. A genuine
	// (non-repeat) re-press must recover: it should still be considered held and
	// must not have been silently ignored.
	model.Update(enter)

	if !model.Down(doom.KeyMenuConfirm) {
		t.Fatalf("Enter re-press did not re-register after a lost release")
	}

	if model.HeldKeys() != 1 {
		t.Fatalf("expected exactly Enter held, got %d keys", model.HeldKeys())
	}
	// A key-repeat for the genuinely-held key must still be deduped (no change).
	model.Update(tea.KeyPressMsg{Text: "", Code: '\r', Mod: 0, ShiftedCode: 0, BaseCode: 0, IsRepeat: true})

	if model.HeldKeys() != 1 {
		t.Fatalf("repeat changed held set to %d keys", model.HeldKeys())
	}
}

// bootEngine loads the WAD at path and boots the engine, registering cleanup and
// failing the test on any error.
func bootEngine(t *testing.T, path string) *doom.Doom {
	t.Helper()

	wad, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	engine, err := doom.NewDoom(ctx, doom.WASM)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = engine.Close(ctx) })

	err = engine.LoadWAD(ctx, wad)
	if err != nil {
		t.Fatal(err)
	}

	opts := doom.Options{
		Mode: "", Skill: 0, Episode: 0, Turbo: 0,
		Warp: "", NoMonsters: false, Respawn: false, Fast: false,
	}

	err = engine.Init(ctx, opts.Argv(filepath.Base(path)))
	if err != nil {
		t.Fatal(err)
	}

	return engine
}
