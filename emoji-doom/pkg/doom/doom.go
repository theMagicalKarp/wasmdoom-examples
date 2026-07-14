// Package doom wraps the wasmdoom WebAssembly engine, exposing the small slice
// of its ABI that the emoji-doom host drives: stage a WAD, boot, tick, feed
// keyboard/mouse input, and read the framebuffer/palette.
package doom

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// argvBufCap mirrors WD_ARGV_BUF_CAP in wasmdoom's src/wasmdoom.c: the fixed
// capacity of the argv staging buffer.
const argvBufCap = 4096

// DOOM's native framebuffer is a 320x200 grid of 8-bit palette indices, and the
// palette is 256 entries of 3 bytes (RGB).
const (
	ScreenWidth  = 320
	ScreenHeight = 200
	fbBytes      = ScreenWidth * ScreenHeight // 64000
	paletteBytes = 256 * 3                    // 768
)

// Game-mode names wasmdoom recognizes, passed via the "-mode" flag.
const (
	ModeShareware    = "shareware"
	ModeRegistered   = "registered"
	ModeCommercial   = "commercial"
	ModeRetail       = "retail"
	ModeIndetermined = "indetermined"
)

// wadDoom1 is the shareware IWAD filename, mapped to ModeShareware.
const wadDoom1 = "doom1.wad"

// maxUint32 masks a value down to the low 32 bits before narrowing to uint32,
// making the (checked-safe) truncation of wasm pointers and engine-domain ints
// explicit.
const maxUint32 = 0xFFFFFFFF

// Static errors returned by the engine wrapper. err113 wants sentinel errors
// rather than one-off fmt.Errorf values, so callers can match on them.
var (
	errWADPointerRange  = errors.New("wad_alloc returned an out-of-range pointer")
	errArgvPointerRange = errors.New("argv_ptr returned an out-of-range pointer")
	errArgvBufOverflow  = errors.New("flags exceed the argv buffer capacity")
	errFramebufferRange = errors.New("framebuffer pointer out of range")
	errPaletteRange     = errors.New("palette pointer out of range")
	errMissingExport    = errors.New("wasmdoom is missing a required export")
)

// Doom wraps a single instantiated wasmdoom engine and exposes the small slice
// of its ABI that emoji-doom needs: stage a WAD, boot, tick, feed input, and
// read the framebuffer/palette. The wasm module is freestanding (zero imports),
// so it is instantiated with no host functions.
type Doom struct {
	rt  wazero.Runtime
	mod api.Module

	wadAlloc   api.Function
	argvPtr    api.Function
	init       api.Function
	tick       api.Function
	keydown    api.Function
	keyup      api.Function
	sendMouse  api.Function
	getFB      api.Function
	getPalette api.Function
	eventsClr  api.Function
}

// NewDoom compiles and instantiates the embedded wasmdoom engine. It does not
// boot DOOM — call LoadWAD then Init for that.
func NewDoom(ctx context.Context, wasm []byte) (*Doom, error) {
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())

	mod, err := runtime.InstantiateWithConfig(ctx, wasm, wazero.NewModuleConfig())
	if err != nil {
		_ = runtime.Close(ctx)

		return nil, fmt.Errorf("instantiate wasmdoom: %w", err)
	}

	engine := &Doom{
		rt:         runtime,
		mod:        mod,
		wadAlloc:   nil,
		argvPtr:    nil,
		init:       nil,
		tick:       nil,
		keydown:    nil,
		keyup:      nil,
		sendMouse:  nil,
		getFB:      nil,
		getPalette: nil,
		eventsClr:  nil,
	}
	// Cache the exported functions we drive each frame.
	for name, dst := range map[string]*api.Function{
		"wasmdoom_wad_alloc":       &engine.wadAlloc,
		"wasmdoom_argv_ptr":        &engine.argvPtr,
		"wasmdoom_init":            &engine.init,
		"wasmdoom_tick":            &engine.tick,
		"wasmdoom_keydown":         &engine.keydown,
		"wasmdoom_keyup":           &engine.keyup,
		"wasmdoom_send_mouse":      &engine.sendMouse,
		"wasmdoom_get_framebuffer": &engine.getFB,
		"wasmdoom_get_palette":     &engine.getPalette,
		"wasmdoom_events_clear":    &engine.eventsClr,
	} {
		exported := mod.ExportedFunction(name)
		if exported == nil {
			_ = runtime.Close(ctx)

			return nil, fmt.Errorf("%w: %q", errMissingExport, name)
		}

		*dst = exported
	}

	return engine, nil
}

// LoadWAD stages an IWAD in the engine's linear memory. Call before Init.
func (d *Doom) LoadWAD(ctx context.Context, wad []byte) error {
	res, err := d.wadAlloc.Call(ctx, uint64(len(wad)))
	if err != nil {
		return fmt.Errorf("wad_alloc: %w", err)
	}

	ptr := uint32(res[0] & maxUint32) // wasm linear-memory pointers fit in uint32
	if !d.mod.Memory().Write(ptr, wad) {
		return fmt.Errorf("%w for %d bytes", errWADPointerRange, len(wad))
	}

	return nil
}

// Init stages the given command-line flags (e.g. "-mode", "shareware") into the
// argv buffer, then boots the engine. Pass nil for no flags.
func (d *Doom) Init(ctx context.Context, flags []string) error {
	argv, err := encodeArgv(flags)
	if err != nil {
		return err
	}

	res, err := d.argvPtr.Call(ctx)
	if err != nil {
		return fmt.Errorf("argv_ptr: %w", err)
	}

	ptr := uint32(res[0] & maxUint32) // wasm linear-memory pointers fit in uint32
	if !d.mod.Memory().Write(ptr, argv) {
		return errArgvPointerRange
	}

	_, err = d.init.Call(ctx)
	if err != nil {
		return fmt.Errorf("init: %w", err)
	}

	return nil
}

// encodeArgv serializes flags into wasmdoom's argv format: each token followed
// by a NUL, then a final NUL — the empty token that terminates the
// self-terminating list. Mirrors stageArgv in lib/wasmdoom-host.ts. An empty
// list encodes to a single NUL byte.
func encodeArgv(flags []string) ([]byte, error) {
	var buf []byte
	for _, tok := range flags {
		buf = append(buf, tok...)
		buf = append(buf, 0)
	}

	buf = append(buf, 0)
	if len(buf) > argvBufCap {
		return nil, fmt.Errorf("%w: need %d bytes, cap %d", errArgvBufOverflow, len(buf), argvBufCap)
	}

	return buf, nil
}

// GameModeForWad picks the DOOM game mode for an IWAD from its filename,
// mirroring gameModeForWad in lib/wasmdoom-host.ts. wasmdoom's engine is told
// its mode by the host rather than probing the WAD, so the "-mode" flag is
// derived from the filename. Unrecognized names yield ModeIndetermined.
func GameModeForWad(filename string) string {
	switch strings.ToLower(filename) {
	case "doom2.wad", "doom2f.wad", "plutonia.wad", "tnt.wad", "freedoom2.wad":
		return ModeCommercial
	case "doomu.wad", "freedoom1.wad":
		return ModeRetail
	case "doom.wad":
		return ModeRegistered
	case wadDoom1:
		return ModeShareware
	default:
		return ModeIndetermined
	}
}

// Tick advances the simulation one 35 Hz step and drains the output event ring
// so it can't overflow (emoji-doom doesn't consume events).
func (d *Doom) Tick(ctx context.Context) error {
	_, err := d.tick.Call(ctx)
	if err != nil {
		return fmt.Errorf("tick: %w", err)
	}

	_, err = d.eventsClr.Call(ctx)
	if err != nil {
		return fmt.Errorf("events_clear: %w", err)
	}

	return nil
}

// KeyDown feeds a wasmdoom keycode (see keys.go) to the engine as a press.
func (d *Doom) KeyDown(ctx context.Context, code int) error {
	return d.sendKey(ctx, d.keydown, code)
}

// KeyUp feeds a wasmdoom keycode (see keys.go) to the engine as a release.
func (d *Doom) KeyUp(ctx context.Context, code int) error {
	return d.sendKey(ctx, d.keyup, code)
}

// SendMouse feeds one frame of relative mouse input: a button bitmask (see the
// Mouse* constants in keys.go) plus signed x/y motion deltas. Mirrors the
// per-frame wasmdoom_send_mouse(buttons, x, y) call in upstream input.ts.
func (d *Doom) SendMouse(ctx context.Context, buttons, deltaX, deltaY int) error {
	_, err := d.sendMouse.Call(ctx,
		uint64(uint32(buttons&maxUint32)),
		uint64(uint32(deltaX&maxUint32)),
		uint64(uint32(deltaY&maxUint32)),
	)
	if err != nil {
		return fmt.Errorf("send_mouse: %w", err)
	}

	return nil
}

// Framebuffer returns the current 320x200 palette-index frame. The returned
// slice is a view into wasm memory; copy it if you need to retain it past the
// next engine call.
func (d *Doom) Framebuffer(ctx context.Context) ([]byte, error) {
	res, err := d.getFB.Call(ctx)
	if err != nil {
		return nil, fmt.Errorf("get_framebuffer: %w", err)
	}

	ptr := uint32(res[0] & maxUint32) // wasm linear-memory pointers fit in uint32

	buf, ok := d.mod.Memory().Read(ptr, fbBytes)
	if !ok {
		return nil, errFramebufferRange
	}

	return buf, nil
}

// Palette returns the current 256-entry RGB palette (768 bytes). DOOM mutates
// it for effects like the red damage flash, so read it every frame.
func (d *Doom) Palette(ctx context.Context) ([]byte, error) {
	res, err := d.getPalette.Call(ctx)
	if err != nil {
		return nil, fmt.Errorf("get_palette: %w", err)
	}

	ptr := uint32(res[0] & maxUint32) // wasm linear-memory pointers fit in uint32

	buf, ok := d.mod.Memory().Read(ptr, paletteBytes)
	if !ok {
		return nil, errPaletteRange
	}

	return buf, nil
}

// Close releases the engine's wazero runtime and all compiled module state.
func (d *Doom) Close(ctx context.Context) error {
	err := d.rt.Close(ctx)
	if err != nil {
		return fmt.Errorf("close runtime: %w", err)
	}

	return nil
}

// sendKey drives a single-argument keycode call (keydown/keyup), wrapping the
// shared error handling so KeyDown and KeyUp stay one-liners.
func (d *Doom) sendKey(ctx context.Context, fn api.Function, code int) error {
	_, err := fn.Call(ctx, uint64(uint32(code&maxUint32)))
	if err != nil {
		return fmt.Errorf("key call: %w", err)
	}

	return nil
}
