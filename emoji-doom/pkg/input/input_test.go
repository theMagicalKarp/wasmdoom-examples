package input_test

import (
	"testing"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/input"
)

func TestLookup(t *testing.T) {
	t.Parallel()

	cases := []struct {
		key      string
		wantCode int
		wantOK   bool
	}{
		{"up", doom.KeyUp, true},
		{"w", doom.KeyUp, true},
		{"a", doom.KeyStrafeLeft, true},
		{",", doom.KeyStrafeLeft, true},
		{"space", doom.KeyFire, true},
		{"e", doom.KeyUse, true},
		{"enter", doom.KeyMenuConfirm, true},
		{"q", doom.KeyMenuOpen, true},
		{"-", doom.KeyViewSizeDown, true},
		{"=", doom.KeyViewSizeUp, true},
		{"f", doom.KeyAutomapFollow, true},
		{"0", doom.KeyAutomapGoBig, true},
		{"3", doom.KeyWeapon1 + 2, true},
		{"f1", doom.KeyF1, true},
		{"f12", doom.KeyF1 + 11, true},
		{"f13", 0, false},
		{"f0", 0, false},
		{"z", 0, false},
		{"8", 0, false}, // weapons only 1-7
	}
	for _, tc := range cases {
		code, ok := input.New().Lookup(tc.key)
		if ok != tc.wantOK || (ok && code != tc.wantCode) {
			t.Errorf("Lookup(%q) = (%#x, %v), want (%#x, %v)", tc.key, code, ok, tc.wantCode, tc.wantOK)
		}
	}
}
