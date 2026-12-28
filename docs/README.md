# GoKeen Documentation

GoKeen is a Linux-first Go game built on SDL2 and Vulkan. It combines an
ECS-based first-person/third-person session simulation (solo play, LAN
multiplayer, editor playtest), a separate reusable level editor, portal and
moving-platform mechanics, scripted cameras/events, procedural audio/FX, and a
Blender-only offline asset pipeline.

## Quick Start

From the repository root:

```sh
make generate      # rebuild pack + audio/level sources from raw assets/*.blend
make test          # go test ./... and toolchain tests
make vet           # go vet ./...
make build         # binaries in build/
make check         # generate, tests, vet, build, lint, asset/level/pack checks
make run           # open the main menu
```

Raw editable assets live under repository `assets/` as `.blend` files. The
embedded runtime pack is generated at `source/assets/pack/gokeen.gkp`; no
glTF/bin/PNG mirrors are checked into `source/assets/`.

Run `go run -C source ./cmds/gokeen` and choose **Campaign Mode → Keen 1:
Marooned on Mars → New Game** for the [ten-level campaign](../keen1-plan.md#campaign-routes).
Continue resumes at the start of the saved course. Level Select replays unlocked
courses independently. Direct game runs bypass the menu and the campaign save.
The editor is a separate binary:

```sh
go run -C source ./cmds/gokeen -level arena -yorps 6 -gargs 2
go run -C source ./cmds/gokeen -level portal_test -yorps 0 -gargs 0
go run -C source ./cmds/gokeen -level elevator_test -yorps 0 -gargs 0
go run -C source ./cmds/gokeen -level keycard_test -yorps 0 -gargs 0
go run -C source ./cmds/gokeen -level pogostick_test
go run -C source ./cmds/gokeen -level dodge_test
go run -C source ./cmds/gokeen -level hazard_test
go run -C source ./cmds/gokeen -level level01
go run -C source ./cmds/gokeen -level keen1_tileset_test
go run -C source ./cmds/gokeen -level campaign_test
go run -C source ./cmds/gokeen -level showcase_test
go run -C source ./cmds/gokeen -level vorticon_elder_test
go run -C source ./cmds/gokeen-editor -level arena       # separate level editor
```

## Controls

### First-person / third-person session

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| `Alt` + movement | Dodge roll in the movement direction, including diagonals |
| Mouse | Look |
| `Space` | Jump; press at pogo touchdown for 3× normal jump height |
| `Ctrl` | Toggle the collected character special, including mid-air |
| `F` / left mouse | Fire pulse rifle |
| `R` | Reload |
| `V` | Toggle first-person / third-person camera |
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
| `M` / `V` | Cycle level mode / default camera view |
| `J` | Edit embedded level script modules |
| `O` | Edit level objectives |
| `P` / `Shift+P` | Toggle live in-process playtest view / stop playtest |
| `Escape` | Editor pause menu |

## Documentation Map

| Document | Contents |
|---|---|
| `architecture.md` | Package layout, engine subsystems, runtime flow, tools, and constraints |
| `gameplay.md` | Level schema, entity/tile mechanics, elevators, portals, shooting, LAN, editor |
| `rendering.md` | Vulkan renderer, post/lighting/shadow pipelines, recursive portal rendering, FX, UI |
| `assets.md` | Raw Blender layout, generalized asset manifests, pack generation, validation |
| `harness.md` | Transactional world harness, policies, path planning, and current limitations |
| `lessons-learned.md` | Current implementation pitfalls and conventions worth preserving |

## Verification

```sh
make check
```

Individual checks are also available:

```sh
make test vet build assetlint assetcheck levelcheck packcheck lint
```

- `assetcheck` verifies the embedded pack's golden SHA-256, raw source manifests
  and `.blend` coverage, generated audio sources, absence of generated mirrors,
  and every level document.
- `levelcheck` validates every JSON file in `levels/data/`.
- `lint` runs `gorify` directly on `source` and `toolchain`; any diagnostic
  makes the target fail with the reported errors.
- `make ci` runs `make check`.

The same full gate is defined for CI in `.github/workflows/ci.yml` (install
Go, Blender, SDL2/Vulkan build dependencies, and `gorify`, then run
`make check`).
