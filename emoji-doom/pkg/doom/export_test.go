package doom

// This file exposes a handful of unexported internals to the external
// doom_test package. testpackage's default skip-regexp allows *_test.go files
// named export_test.go to stay in the production package for exactly this
// purpose.

const (
	// WadDoom1 is the shareware IWAD filename mapped to ModeShareware.
	WadDoom1 = wadDoom1
	// FlagMode is the wasmdoom argv flag that selects the game mode.
	FlagMode = flagMode
	// ArgvBufCap is the fixed capacity of wasmdoom's argv staging buffer.
	ArgvBufCap = argvBufCap
)

// EncodeArgv exposes encodeArgv so the external test package can exercise the
// argv serialization directly.
func EncodeArgv(flags []string) ([]byte, error) {
	return encodeArgv(flags)
}
