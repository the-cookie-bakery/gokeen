# GoKeen Documentation

GoKeen is a Linux-first Go game built on SDL2 and Vulkan. It combines a
first-person session simulation (solo play, LAN multiplayer, editor playtest),
a level editor, portal and moving-platform mechanics, procedural audio/FX, a
legacy third-person Keen mode, and offline legacy-asset conversion tools.

## Quick Start

From `source/`:

```sh
make generate      # regenerate assets, shaders, and embedded pack data
make test          # go test ./...
make vet           # go vet ./...
make build         # binaries in source/build/
make run           # open the main menu
```

Direct game runs bypass the menu:

```sh
go run ./cmd/gokeen -level arena -yorps 6 -gargs 2
go run ./cmd/gokeen -level portal_test -yorps 0 -gargs 0
go run ./cmd/gokeen -level elevator_test -yorps 0 -gargs 0
go run ./cmd/gokeen -level level1             # legacy third-person path
go run ./cmd/gokeen -level map -fly           # free-fly level viewer
go run ./cmd/gokeen -level level1 -pogo -autofire
```

## Controls

### First-person session / arena

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| Mouse | Look |
| `Space` | Jump (or pogo bounce when enabled) |
| `F` / left mouse | Fire pulse rifle |
| `R` | Reload |
| `Escape` | Pause overlay |

### Editor (`-edit` or Levels / Editor)

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` / mouse | Fly and look (noclip) |
| `Q` / `E`, `Shift` | Down / up, boost |
| Mouse wheel | Placement distance |
| `1`–`9` | Choose palette entry |
| `Shift` + wheel | Cycle all palette entries |
| `F` / Enter / click | Place tile or entity on the 1 m grid |
| `Tab` / `[` `]` | Cycle selected entity |
| `R` | Edit selected entity properties |
| `C` / `Backspace` | Clone at cursor / delete selected |
| `Ctrl+S` / `Ctrl+Z` / `Ctrl+Y` | Save / undo / redo |
| `P` | Playtest in first-person session mode |
| `Escape` | Editor pause menu |

### Legacy third-person levels

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| Mouse | Look |
| `Space` | Jump / pogo bounce while deployed |
| `Ctrl` | Deploy or retract pogo (once owned) |
| `F` / left mouse | Fire projectile laser |
| `K` | Debug kill/respawn |
| `Escape` | Quit |

## Documentation Map

| Document | Contents |
|---|---|
| `architecture.md` | Package layout, engine subsystems, runtime flow, tools, and constraints |
| `gameplay.md` | Level schema, entity/tile mechanics, elevators, portals, shooting, LAN, editor |
| `rendering.md` | Vulkan renderer, post/lighting/shadow pipelines, recursive portal rendering, FX, UI |
| `assets.md` | Asset sets, styles, manifests, pack generation, validation |
| `lessons-learned.md` | Current implementation pitfalls and conventions worth preserving |

## Verification

```sh
cd source
go test ./...
go vet ./...
go run ./cmd/gokeen-levelcheck
go run ./cmd/gokeen-assetcheck
```

`gokeen-levelcheck` validates every level JSON in the level directory, including
`arena`, `portal_test`, and `elevator_test`.
