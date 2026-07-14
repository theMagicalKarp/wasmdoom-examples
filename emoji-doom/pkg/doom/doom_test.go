package doom_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
)

// TestInstantiate exercises the real integration: instantiate the embedded
// wasmdoom artifact with wazero and confirm the engine ABI emoji-doom drives is
// present. NewDoom fails if any required export is missing. Booting DOOM would
// additionally need a WAD, which CI doesn't have, so we stop at instantiation.
func TestInstantiate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	engine, err := doom.NewDoom(ctx, doom.WASM)
	if err != nil {
		t.Fatalf("NewDoom failed: %v", err)
	}

	err = engine.Close(ctx)
	if err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

func TestGameModeForWad(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		doom.WadDoom1:   doom.ModeShareware,
		"DOOM1.WAD":     doom.ModeShareware, // case-insensitive
		"doom.wad":      doom.ModeRegistered,
		"doom2.wad":     doom.ModeCommercial,
		"tnt.wad":       doom.ModeCommercial,
		"plutonia.wad":  doom.ModeCommercial,
		"freedoom1.wad": doom.ModeRetail,
		"doomu.wad":     doom.ModeRetail,
		"mystery.wad":   doom.ModeIndetermined,
	}
	for name, want := range cases {
		if got := doom.GameModeForWad(name); got != want {
			t.Errorf("GameModeForWad(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestEncodeArgv(t *testing.T) {
	t.Parallel()

	// empty list -> single terminating NUL
	got, err := doom.EncodeArgv(nil)
	if err != nil || string(got) != "\x00" {
		t.Errorf("EncodeArgv(nil) = %q, %v; want \"\\x00\", nil", got, err)
	}

	// tokens are NUL-separated with a final terminating NUL
	got, err = doom.EncodeArgv([]string{doom.FlagMode, doom.ModeShareware})
	if err != nil || string(got) != "-mode\x00shareware\x00\x00" {
		t.Errorf("EncodeArgv([-mode shareware]) = %q, %v", got, err)
	}

	// over-capacity flags are rejected
	_, err = doom.EncodeArgv([]string{string(make([]byte, doom.ArgvBufCap))})
	if err == nil {
		t.Error("expected error for flags exceeding argv buffer cap")
	}
}

func TestOptionsArgv(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		opts    doom.Options
		wadBase string
		want    []string
	}{
		{
			name: "defaults derive mode from wad",
			opts: doom.Options{
				Mode: "", Skill: 0, Episode: 0, Turbo: 0,
				Warp: "", NoMonsters: false, Respawn: false, Fast: false,
			},
			wadBase: doom.WadDoom1,
			want:    []string{doom.FlagMode, doom.ModeShareware},
		},
		{
			name: "mode override wins over wad",
			opts: doom.Options{
				Mode: doom.ModeCommercial, Skill: 0, Episode: 0, Turbo: 0,
				Warp: "", NoMonsters: false, Respawn: false, Fast: false,
			},
			wadBase: doom.WadDoom1,
			want:    []string{doom.FlagMode, doom.ModeCommercial},
		},
		{
			name: "warp splits into episode+map tokens",
			opts: doom.Options{
				Mode: "", Skill: 0, Episode: 0, Turbo: 0,
				Warp: "1 3", NoMonsters: false, Respawn: false, Fast: false,
			},
			wadBase: doom.WadDoom1,
			want:    []string{doom.FlagMode, doom.ModeShareware, "-warp", "1", "3"},
		},
		{
			name: "bools emit bare flags, zero numerics omitted",
			opts: doom.Options{
				Mode: "", Skill: 4, Episode: 0, Turbo: 150,
				Warp: "", NoMonsters: true, Respawn: false, Fast: true,
			},
			wadBase: doom.WadDoom1,
			want:    []string{doom.FlagMode, doom.ModeShareware, "-skill", "4", "-turbo", "150", "-nomonsters", "-fast"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.opts.Argv(tc.wadBase); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Argv() = %v, want %v", got, tc.want)
			}
		})
	}
}
