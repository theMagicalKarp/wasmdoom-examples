# wasmdoom-examples

A repo of small, self-contained fun projects that all consume the
[wasmdoom](https://github.com/theMagicalKarp/wasmdoom) WebAssembly DOOM engine.

## Quickstart

```sh
mise install                                    # install the toolchain
mise run emoji-doom:run /path/to/DOOM1.WAD      # boot DOOM and play it as emoji
```

## Subprojects

| Project                     | Language                                                                                                   | What it is                                                                                                                                           |
| --------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| [`emoji-doom/`](emoji-doom) | Go ([Bubble Tea](https://github.com/charmbracelet/bubbletea) + [wazero](https://github.com/wazero/wazero)) | Boots the wasm engine and plays DOOM in your terminal, rendered as emoji. See its [README](emoji-doom/README.md) for controls, WAD setup, and flags. |
