# Go, Keen!

This game is a faithful 3D recreation of the classic Commander Keen MS-DOS
series. It is rebuilt as a first-person and third-person shooter-platformer with
puzzle elements, explorable 3D environments, and recursive portal mechanics.

Instead of copying the original games 1:1 as flat tile maps, it brings
Keen's world into full 3D while keeping the spirit of the originals alive.

Tricky platforming, alien enemies, collectible keycards, switches, hazards,
and clever level layouts. Portals, elevators, and switches extend the classic
platformer formula with spatial puzzles and new ways to read and traverse a
level.

## Features

- First-person and third-person gameplay.
- Shooter-platformer combat in arena mode.
- Co-operative 3D platforming puzzles.
- Single-player and LAN multiplayer.
- Built-in live level editor with integrated playtest mode.
- Procedural audio and effects engine.

And the best of all: Everything works in co-operative mode with multiple players.
Play, puzzle, fight, and create game levels together!

## Requirements

*Go, Keen!* is built with **Go**, **Vulkan**, **SDL2**, and **cgo**. The build
also uses **Blender** and **glslc** (`shaderc`) for asset/shader generation,
**Python 3 + Pillow** for font/keycard tooling, and **gorify** for linting.
The Go version is defined in `go.work` (currently Go 1.27.1).

### Arch Linux

```sh
sudo pacman -S --needed base-devel go sdl2 vulkan-icd-loader vulkan-headers shaderc blender python python-pillow
```

### Debian / Ubuntu

```sh
sudo apt update
sudo apt install build-essential golang-go libsdl2-dev libvulkan-dev glslc blender python3 python3-pil
```

You will also need a working Vulkan driver for your GPU (for example
`vulkan-intel`, `vulkan-radeon`, or `nvidia-utils` on Arch Linux, and
`mesa-vulkan-drivers` on Debian/Ubuntu). `gorify` is required for `make lint`
and `make check`.

## Quick Start

```sh
cd /path/to/gokeen;

make generate      # rebuild the asset pack and generated sources
make build         # build game, editor, showcase, and asset tools
make run           # launch the game
make check         # run generation, tests, vet, build, lint, and all checks
```

Binaries are written to `build/`.

Run a specific level directly:

```sh
go run -C source ./cmds/gokeen -level arena -yorps 6 -gargs 2
go run -C source ./cmds/gokeen -level portal_test
go run -C source ./cmds/gokeen -level elevator_test
go run -C source ./cmds/gokeen -level keycard_test
go run -C source ./cmds/gokeen -level campaign_test
go run -C source ./cmds/gokeen-editor -level arena
```

## Controls

### Gameplay

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| Mouse | Look / aim |
| `Space` | Jump (or pogo bounce when enabled) |
| `F` / left mouse | Fire pulse rifle |
| `R` | Reload |
| `V` | Toggle first-person / third-person camera |
| `Escape` | Pause |

### Level Editor

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` / mouse | Fly and look |
| `Q` / `E`, `Shift` | Down / up, boost |
| Mouse wheel | Placement distance |
| `1`–`9` | Select palette entry |
| `Shift` + wheel | Cycle palette entries |
| `F` / Enter / click | Place tile or entity |
| `Tab` / `[` `]` | Cycle selected entity |
| `R` | Edit selected entity properties |
| `C` / `Backspace` | Clone / delete selected entity |
| `Ctrl+S` / `Ctrl+Z` / `Ctrl+Y` | Save / undo / redo |
| `M` / `V` | Cycle level mode / default camera |
| `J` | Edit embedded level script modules |
| `O` | Edit level objectives |
| `P` / `Shift+P` | Toggle in-process playtest view / stop |
| `Escape` | Editor pause menu |

## Repository Layout

```text
assets/                   Raw editable Blender sources and manifests
docs/                     Design, rendering, gameplay, and asset documentation
references/               Art and animation references
source/                   Game runtime, engine, editor, levels, and embedded pack
  cmds/                   Game, editor, and showcase launchers
  engine/                 Reusable engine packages (ECS, physics, rendering, FX, ...)
  game/                   Gameplay, presentation, scenes, netplay, editor, session
  levels/                 Level schema, built-in registry, and level data
  assets/                 Embedded asset pack and generated sources
toolchain/                Asset compiler, importer, checker, and level validator
tools/                    Pack-owned generators, shared helpers, and inspection utilities
Makefile                  Project build, validation, generation, and lint targets
```

## Documentation

The Documentation is LLM-generated, so that agents can help with development and debugging tasks.

- [docs/README.md](docs/README.md) — quick reference and controls
- [docs/architecture.md](docs/architecture.md) — package layout and subsystem design
- [docs/gameplay.md](docs/gameplay.md) — mechanics, entities, portals, shooting, LAN, editor
- [docs/rendering.md](docs/rendering.md) — Vulkan renderer, post-processing, shadows, portals, FX
- [docs/assets.md](docs/assets.md) — Blender asset pipeline and validation workflows
- [docs/lessons-learned.md](docs/lessons-learned.md) — implementation notes and pitfalls

## Validation

```sh
make test          # Go tests for game and toolchain
make vet           # go vet
make lint          # gorify code style check
make assetlint     # lint every raw .blend asset
make assetcheck    # verify pack hashes, sources, audio, and levels
make levelcheck    # validate every level document
make packcheck     # verify deterministic full pack rebuild
make check         # complete validation gate
```

## License

*Go, Keen!* is a fan-made 3D homage to the Commander Keen series and is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**.
See [LICENSE.txt](LICENSE.txt) for the full license text.

