package tui

// This file exposes a handful of unexported Model internals to the external
// tui_test package. testpackage's default skip-regexp allows *_test.go files
// named export_test.go to stay in the production package for exactly this
// purpose.

// NewViewModel builds a Model carrying only the presentation state View reads
// (mode, terminal size, and the current frame). The engine is left nil, which
// View never touches.
func NewViewModel(mode string, width, height int, frame string) *Model {
	model := New(nil, mode)
	model.width = width
	model.height = height
	model.frame = frame

	return model
}

// EnableKeyReleases turns on key-release (kitty protocol) mode, as if the
// terminal had reported support for it.
func (m *Model) EnableKeyReleases() {
	m.keyReleases = true
}

// Down reports whether the given wasmdoom keycode is currently held.
func (m *Model) Down(code int) bool {
	return m.down[code]
}

// HeldKeys returns how many keys are currently held in key-release mode.
func (m *Model) HeldKeys() int {
	return len(m.down)
}
