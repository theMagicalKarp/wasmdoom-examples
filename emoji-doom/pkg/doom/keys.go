package doom

// wasmdoom keycodes, mirroring lib/wasmdoom-keys.ts (WASMDOOM_KEYS). These are
// the raw codes fed to KeyDown/KeyUp; the terminal-key-string mapping lives in
// pkg/input.
const (
	KeyRight = 0xae // also TURN_RIGHT
	KeyLeft  = 0xac // also TURN_LEFT
	KeyUp    = 0xad // also MOVE_FORWARD
	KeyDown  = 0xaf // also MOVE_BACKWARD

	KeyStrafeLeft  = 0x2c
	KeyStrafeRight = 0x2e
	KeyFire        = 0x9d // 0x80 + 0x1d
	KeyUse         = 0x20

	KeyMenuConfirm = 0x0d // enter
	KeyMenuOpen    = 0x1b // esc / q
	KeyMenuBack    = 0x7f // backspace
	KeyAutomap     = 0x09 // tab

	KeyViewSizeUp   = 0x3d // '='
	KeyViewSizeDown = 0x2d // '-'

	KeyAutomapFollow    = 0x66 // f
	KeyAutomapGrid      = 0x67 // g
	KeyAutomapMark      = 0x6d // m
	KeyAutomapClearMark = 0x63 // c
	KeyAutomapGoBig     = 0x30 // 0

	KeyWeapon1 = 0x31 // 1..7 are contiguous: 0x31..0x37

	// KeyF1 is the base of the contiguous function keys F1..F12 (0x80+0x3b).
	KeyF1 = 0x80 + 0x3b
)

// Mouse-button bitmask values fed to SendMouse, mirroring WASMDOOM_MOUSE_BUTTONS
// in lib/wasmdoom-keys.ts.
const (
	MouseFire   = 1 << 0
	MouseStrafe = 1 << 1
	MouseUse    = 1 << 2
)
