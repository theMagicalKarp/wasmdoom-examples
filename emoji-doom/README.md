# 😈 emoji-doom

Boots the [wasmdoom](https://github.com/theMagicalKarp/wasmdoom) WebAssembly
DOOM engine and plays DOOM in your terminal, rendered as emoji, written in Go
with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[wazero](https://github.com/wazero/wazero).

<p align="center">
  <img src="./docs/assets/recording.gif" alt="recording">
</p>

> [!NOTE]
> The idea of rendering DOOM as emojis was inspired by Bruno Croci's
> [Rendering DOOM with emojis](https://crocidb.com/post/rendering-doom-with-emojis/).

## Quickstart

Run from the repo root:

```sh
mise install                                    # install the toolchain (Go)
mise run emoji-doom:run /path/to/DOOM1.WAD      # boot DOOM and play it as emoji
```

emoji-doom needs a DOOM IWAD to boot; it is not bundled. The shareware
`DOOM1.WAD` is freely redistributable and easy to find online. Pass its path as
an argument (above) or via the `EMOJIDOOM_WAD` env var.

The engine's game mode is inferred from the WAD's **filename** (e.g. `doom1.wad`
→ shareware, `doom2.wad`/`tnt.wad`/`plutonia.wad` → commercial, `doom.wad` →
registered), matching upstream wasmdoom — so keep the IWAD's conventional name.

## Controls

**wasd/arrows** move · **,/.** strafe · **space** fire · **e** use ·
**1–7** weapons · **-/=** view size · **tab** automap (**f/g/m/c/0** follow/grid/
mark/clear/gobig) · **enter/esc** menu · **F1–F12** function keys · **ctrl+c**
quit.

Holding **multiple keys at once** (e.g. forward + strafe) needs a terminal that supports
the kitty keyboard protocol (Ghostty, kitty, WezTerm, foot, recent iTerm2);
elsewhere emoji-doom falls back to single-key input, since a plain terminal
sends no key-up events.

## DOOM command-line flags

You can also forward DOOM's own command-line flags — `-skill`, `-episode`,
`-warp "<episode> <map>"`, `-turbo`, `-nomonsters`, `-respawn`, `-fast`, and
`-mode` (which otherwise is derived from the WAD filename). For example:

```sh
mise run emoji-doom:run wads/doom1.wad -skill 4 -warp "1 3" -nomonsters
```
