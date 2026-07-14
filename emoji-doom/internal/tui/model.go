// Package tui is the Bubble Tea front-end for emoji-doom: it drives the wasmdoom
// engine at DOOM's native tick rate, feeds it keyboard input, and renders each
// framebuffer as a grid of emoji.
package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/doom"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/input"
	"github.com/theMagicalKarp/wasmdoom-examples/emoji-doom/pkg/render"
)

const (
	tickRate     = time.Second / 35 // DOOM's native 35 Hz simulation rate
	chromeRows   = 2                // title + controls lines above the frame
	keyHoldTicks = 4                // fallback auto-release ~115ms after last press

	defaultCols = 40 // initial grid width before the first WindowSizeMsg
	defaultRows = 30 // initial grid height before the first WindowSizeMsg
)

type tickMsg time.Time

func doTick() tea.Cmd {
	return tea.Tick(tickRate, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Model is the Bubble Tea model driving one emoji-doom session.
type Model struct {
	doom     *doom.Doom
	renderer *render.Renderer
	keys     *input.Mapper
	mode     string

	width, height int // terminal size in cells, for centering
	cols, rows    int
	frame         string

	// keyReleases is true once the terminal confirms it reports key
	// release/repeat events (the kitty keyboard protocol). When true we drive
	// KeyDown/KeyUp directly from real press/release events, so multiple keys can
	// be held at once. When false we fall back to the hold-timer below, which
	// (like a plain terminal) can only sustain one key at a time.
	keyReleases bool
	down        map[int]bool // codes currently held, in key-release mode

	// pressed maps a held wasmdoom keycode to the tick at which it should
	// auto-release, used only in the fallback (no key-release) mode. Terminals
	// without the kitty protocol emit no key-up events, so a press releases
	// itself shortly after; auto-repeat from a held key refreshes the deadline.
	pressed map[int]int
	tickN   int

	err error
}

// New builds a Model for an already-booted engine.
func New(engine *doom.Doom, mode string) *Model {
	return &Model{
		doom:        engine,
		renderer:    render.New(),
		keys:        input.New(),
		mode:        mode,
		width:       0,
		height:      0,
		cols:        defaultCols,
		rows:        defaultRows,
		frame:       "",
		keyReleases: false,
		down:        make(map[int]bool),
		pressed:     make(map[int]int),
		tickN:       0,
		err:         nil,
	}
}

// Err reports any engine error that terminated the session.
func (m *Model) Err() error { return m.err }

// Init starts the render/simulation tick loop.
func (m *Model) Init() tea.Cmd { return doTick() }

// Update advances the engine on each tick and translates keyboard and resize
// messages into engine input and grid geometry.
//
//nolint:ireturn // the tea.Model interface requires Update to return tea.Model
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.tickN++
		m.releaseExpiredKeys()

		err := m.doom.Tick(context.Background())
		if err != nil {
			m.err = err

			return m, tea.Quit
		}

		err = m.renderFrame()
		if err != nil {
			m.err = err

			return m, tea.Quit
		}

		return m, doTick()

	case tea.KeyboardEnhancementsMsg:
		m.keyReleases = msg.SupportsEventTypes()

		return m, nil

	case tea.KeyPressMsg:
		return m, m.handleKeyDown(msg)

	case tea.KeyReleaseMsg:
		m.handleKeyUp(msg.String())

		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.cols, m.rows = render.GridSize(msg.Width, msg.Height, chromeRows)

		return m, nil
	}

	return m, nil
}

// View renders the current frame, centered, asking the terminal to report key
// repeat/release events so multiple keys can be held at once.
func (m *Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	// Ask the terminal to report key repeat/release events so multiple keys can
	// be held at once. Terminals that don't support it simply won't respond, and
	// we fall back to the hold-timer.
	view.KeyboardEnhancements.ReportEventTypes = true

	return view
}

func (m *Model) handleKeyDown(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		return tea.Quit
	}

	code, ok := m.keys.Lookup(key)
	if !ok {
		return nil
	}

	if m.keyReleases {
		// Real release events drive KeyUp, so hold the key until then. A genuine
		// (non-repeat) press for a code we still think is held means its release
		// was lost — clear the stale hold so this press registers instead of
		// being swallowed by the dedupe below. Without this a single dropped
		// release (easy at startup: the terminal can leak the launch keystroke
		// into the freshly-grabbed session) wedges that key down for the whole
		// session, silently eating every later press of it.
		if m.down[code] && !msg.IsRepeat {
			_ = m.doom.KeyUp(context.Background(), code)
			delete(m.down, code)
		}
		// Dedupe key-repeat presses that arrive while a key is genuinely held.
		if !m.down[code] {
			err := m.doom.KeyDown(context.Background(), code)
			if err != nil {
				m.err = err

				return tea.Quit
			}

			m.down[code] = true
		}

		return nil
	}
	// Fallback: no key-up events, so schedule an auto-release.
	if _, held := m.pressed[code]; !held {
		err := m.doom.KeyDown(context.Background(), code)
		if err != nil {
			m.err = err

			return tea.Quit
		}
	}

	m.pressed[code] = m.tickN + keyHoldTicks

	return nil
}

func (m *Model) handleKeyUp(key string) {
	code, ok := m.keys.Lookup(key)
	if !ok {
		return
	}

	if m.down[code] {
		_ = m.doom.KeyUp(context.Background(), code)
		delete(m.down, code)
	}
}

// releaseExpiredKeys drives auto-release for the fallback (no key-release) mode.
// In key-release mode m.pressed is never populated, so this is a no-op.
func (m *Model) releaseExpiredKeys() {
	for code, deadline := range m.pressed {
		if m.tickN >= deadline {
			_ = m.doom.KeyUp(context.Background(), code)
			delete(m.pressed, code)
		}
	}
}

func (m *Model) renderFrame() error {
	frameBuf, err := m.doom.Framebuffer(context.Background())
	if err != nil {
		return fmt.Errorf("read framebuffer: %w", err)
	}

	palette, err := m.doom.Palette(context.Background())
	if err != nil {
		return fmt.Errorf("read palette: %w", err)
	}

	m.frame = m.renderer.Frame(frameBuf, palette, m.cols, m.rows)

	return nil
}

// render builds the centered emoji frame as a styled string.
func (m *Model) render() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	controlStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	title := titleStyle.Render("emoji-doom 👾") + controlStyle.Render(" ["+m.mode+"]")
	controls := controlStyle.Render("wasd/arrows move · space fire · e use · enter/esc menu · ctrl+c quit")
	header := title + "  " + controls

	// Before the first WindowSizeMsg we don't know the terminal size; render
	// plainly until it arrives.
	if m.width == 0 || m.height == 0 {
		return header + "\n" + m.frame
	}

	// Keep the help line attached above the frame, then center the whole group
	// both horizontally and vertically in the terminal.
	group := lipgloss.JoinVertical(lipgloss.Center, header, m.frame)

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, group)
}
