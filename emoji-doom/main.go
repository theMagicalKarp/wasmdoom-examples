// emoji-doom is a small Bubble Tea TUI that loads the shared wasmdoom.wasm
// engine via the wazero WebAssembly runtime and reports what it found.
//
// It's the reference template for subprojects in this monorepo: the wasm
// artifact lives in the repo-root artifacts/ dir and is reached here through
// the ./wasmdoom.wasm leaf-file symlink, then baked into the binary with
// //go:embed. Go only follows leaf-file symlinks in embed patterns when built
// with GODEBUG=embedfollowsymlinks=1, which the repo's mise.toml sets.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"sort"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tetratelabs/wazero"
)

// wasmModule is the wasmdoom engine, embedded at build time through the
// ./wasmdoom.wasm symlink into the shared artifacts/ dir.
//
//go:embed wasmdoom.wasm
var wasmModule []byte

// loadResult holds what we learned by compiling the wasm module.
type loadResult struct {
	sizeBytes int
	exports   []string
	err       error
}

// loadWasm compiles the embedded wasmdoom module without instantiating it.
// Compiling is enough to prove the artifact is a valid, loadable module and to
// enumerate its exported functions; instantiating/booting would additionally
// require a WAD, which is out of scope for this scaffold.
func loadWasm(ctx context.Context) loadResult {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	defer func() { _ = rt.Close(ctx) }()

	compiled, err := rt.CompileModule(ctx, wasmModule)
	if err != nil {
		return loadResult{sizeBytes: len(wasmModule), err: err}
	}
	defer func() { _ = compiled.Close(ctx) }()

	var exports []string
	for name := range compiled.ExportedFunctions() {
		exports = append(exports, name)
	}
	sort.Strings(exports)

	return loadResult{sizeBytes: len(wasmModule), exports: exports}
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	okStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	dimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	expStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("117"))
)

type model struct {
	res loadResult
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	out := titleStyle.Render("emoji-doom 👾") + "\n\n"

	if m.res.err != nil {
		out += errStyle.Render("✗ failed to compile embedded wasmdoom.wasm") + "\n"
		out += dimStyle.Render("  "+m.res.err.Error()) + "\n"
		out += "\n" + dimStyle.Render("q/esc to quit")
		return out
	}

	kb := float64(m.res.sizeBytes) / 1024.0
	out += okStyle.Render(fmt.Sprintf("✓ loaded wasmdoom.wasm (%.0f KB) — %d exported functions",
		kb, len(m.res.exports))) + "\n\n"

	out += dimStyle.Render("a few exports:") + "\n"
	for _, name := range sampleExports(m.res.exports) {
		out += "  " + expStyle.Render(name) + "\n"
	}

	out += "\n" + dimStyle.Render("q/esc to quit")
	return out
}

// sampleExports returns a short, representative slice of export names, favoring
// the well-known wasmdoom_* engine entry points when present.
func sampleExports(all []string) []string {
	preferred := []string{
		"wasmdoom_wad_alloc",
		"wasmdoom_init",
		"wasmdoom_tick",
		"wasmdoom_get_framebuffer",
		"wasmdoom_get_palette",
	}
	set := make(map[string]bool, len(all))
	for _, n := range all {
		set[n] = true
	}

	var out []string
	for _, n := range preferred {
		if set[n] {
			out = append(out, n)
		}
	}
	// Fall back to the first few exports if none of the preferred names exist.
	for i := 0; len(out) < 5 && i < len(all); i++ {
		n := all[i]
		if !contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	res := loadWasm(context.Background())
	if _, err := tea.NewProgram(model{res: res}).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
