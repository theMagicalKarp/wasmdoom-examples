# wasmdoom-examples

A monorepo of small, self-contained fun projects — in a variety of languages —
that all consume the [wasmdoom](https://github.com/theMagicalKarp/wasmdoom)
WebAssembly DOOM engine.

## Quickstart

```sh
mise install            # install the toolchain (Go)
mise run emoji-doom:run # fetches the wasm (if needed) and launches the TUI
```

## Subprojects

| Project                     | Language                                                                                                   | What it is                                                     |
| --------------------------- | ---------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| [`emoji-doom/`](emoji-doom) | Go ([Bubble Tea](https://github.com/charmbracelet/bubbletea) + [wazero](https://github.com/wazero/wazero)) | Reference TUI: embeds the wasm engine and reports its exports. |
