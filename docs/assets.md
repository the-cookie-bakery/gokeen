# GoKeen Asset Structure and Conventions

This document is the canonical reference for source asset layout, naming, and
generation. All asset references stay inside `source/`; runtime code never
references paths outside it.

## Asset Sets

Editable source assets live under `source/assets/` and are divided into asset
sets:

```text
source/assets/
  common/     shared assets used across level styles (style id: shared)
  arena/      first complete style asset set (style id: arena)
  keen1/      backported Keen 1 style asset set (style id: keen1)
  pack/       generated runtime pack (gokeen.gkp), embedded with go:embed
```

- `common/` is the shared base asset set. Its `style.json` declares the style
  id `shared`, and other styles inherit its assets through `fallback_style`.
- `arena/` is the first complete style asset set. Its `style.json` declares
  the style id `arena` and falls back to `shared`. It is a full style, not a
  loose collection of tiles: it owns its blocks, props, and future
  items/enemies/specials.
- `keen1/` is the backported Keen 1 style asset set. Its `style.json` declares
  style id `keen1`, name `"Keen 1: Marooned on Mars"`, `series: "keen"`,
  `episode: 1`, and `fallback_style: "shared"`.
- The folder name and style ID are intentionally distinct only for the shared
  base: the `common/` folder backs the `shared` style ID; `arena/` and `keen1/`
  folders back matching style IDs. Level JSON always references a style ID,
  not a folder name.

## Directory Layout

Every asset set uses a fixed category structure:

```text
source/assets/<asset-set>/
  style.json
  assets.json
  blocks/
    <asset-name>/
      <asset-name>.gltf
      <asset-name>.bin
      textures/
        <asset-name>1.png
  items/
    <asset-name>/
      ...
  props/
    <asset-name>/
      ...
  enemies/
    <asset-name>/
      ...
  specials/
    <asset-name>/
      ...
```

Additional categories are used where appropriate by `common/`:

- `characters/` for player characters (`keen`).
- `audio/` for shared non-model sounds (`ambience`, `effect`, `ui`).

Current examples:

```text
source/assets/common/
  style.json
  assets.json
  blocks/
  characters/keen/
    keen.gltf
    keen.bin
    keen_die.wav
    keen_hurt.wav
    keen_respawn.wav
    textures/
      keen1.png
      keen2.png
      keen3.png
      keen4.png
  enemies/garg/
    garg.gltf
    garg.bin
    garg_*.wav
    textures/garg1.png
  enemies/yorp/
    yorp.gltf
    yorp.bin
    yorp_*.wav
    textures/yorp1.png
  items/gun/
    gun.gltf
    gun.bin
    dryfire.wav
    laser_fire.wav
    laser_headshot.wav
    laser_impact_flesh.wav
    laser_impact_world.wav
    reload_done.wav
    reload_start.wav
  items/key/
    key.gltf
    key.bin
    textures/key1.png
  items/pizza/
    pizza.gltf
    pizza.bin
  items/pogo/
    pogo.gltf
    pogo.bin
  items/soda/
    soda.gltf
    soda.bin
    textures/soda1.png
  props/exit_sign/
    exit_sign.gltf
    exit_sign.bin
    textures/exit_sign1.png
  audio/
    ambience/arena.wav
    effect/hitmarker.wav
    effect/spawn.wav
    ui/*.wav

source/assets/arena/
  style.json
  assets.json
  blocks/
    border/    border.gltf, border.bin, textures/border1.png
    cover/     cover.gltf, cover.bin, textures/cover1.png
    floor/     floor.gltf, floor.bin, textures/floor1.png
    high/      high.gltf, high.bin, textures/high1.png
    overlook/  overlook.gltf, overlook.bin, textures/overlook1.png
    ramp/      ramp.gltf, ramp.bin, textures/ramp1.png
    spawn/     spawn.gltf, spawn.bin, textures/spawn1.png
    tunnel/    tunnel.gltf, tunnel.bin, textures/tunnel1.png
    wall/      wall.gltf, wall.bin, textures/wall1.png
  props/
    light-alien/ light-alien.gltf, light-alien.bin, textures/light-alien1.png
    light-cool/  light-cool.gltf, light-cool.bin, textures/light-cool1.png
    skyline/     skyline.gltf, skyline.bin, textures/skyline1.png
  items/
  enemies/
  specials/

source/assets/keen1/
  style.json
  assets.json
  blocks/
    blue-column-2x2/       blue-column-2x2.gltf, .bin, textures/
    blue-platform/         blue-platform.gltf, .bin, textures/
    level0/                level0.gltf, .bin, textures/
    level1-blockblue/      level1-blockblue.gltf, .bin, textures/
    level1-exit-blue/      level1-exit-blue.gltf, .bin, textures/
    level1-funkyblue/      level1-funkyblue.gltf, .bin, textures/
    level1-platform-1a/    level1-platform-1a.gltf, .bin, textures/
    ...                    (all split Level 1 materials and standalone block models)
  specials/
    exit/                  exit.gltf, exit.bin, textures/
  items/
  props/
  enemies/
```

## Asset Folder Convention

Every leaf asset follows the same shape:

- Folder name equals the asset basename:
  `blocks/floor/`, `enemies/garg/`, `props/light-cool/`.
- The mesh source is `<asset-name>.gltf`.
- The binary buffer is `<asset-name>.bin`, referenced by the glTF buffer URI
  as `<asset-name>.bin`.
- Textures live in `textures/` and are named `<asset-name><N>.png`, starting
  at `1` and increasing without gaps:
  `keen1.png`, `keen2.png`, ...; `floor1.png`; `light-cool1.png`.
- glTF image URIs are relative to the asset folder:
  `textures/<asset-name><N>.png`.
- Audio tied to an asset group is colocated in that group folder (for example
  `enemies/garg/garg_alert.wav` or `items/gun/laser_fire.wav`).
- Asset filenames and paths are lowercase ASCII and relative; absolute paths,
  `..` traversal, and references outside `source/` are rejected.

The glTF exporter regenerates the `textures/` directory for an asset on every
export, so stale or long-named texture files cannot remain.

## Category Meaning

- `blocks/`: structural tileset blocks and solid level geometry pieces.
- `items/`: pickups, weapons, and item models.
- `props/`: non-structural or visual-only decorative meshes such as light
  fixtures and skyline towers.
- `enemies/`: enemy character/enemy models and related audio.
- `specials/`: gameplay markers and authored point-of-interest assets such as
  spawn points, exit doors, transport doors, and poles.
- `characters/`: playable character models and related audio.
- `audio/`: shared non-model sounds that do not belong to another asset group.

For the arena style, blocks are split into individual assets rather than one
combined visual mesh:

- `blocks/{floor,high,ramp,wall,cover,tunnel,overlook,spawn,border}`
- `props/{light-cool,light-alien,skyline}`

The arena collision mesh is runtime-only and separate from the visible split
assets. Visual-only props are marked non-collidable through geometry
visibility, not by adding collision geometry.

## Style Files

Each asset set has `style.json` at its root:

```json
{
  "format_version": 1,
  "id": "arena",
  "name": "Practice Arena",
  "series": "gokeen",
  "fallback_style": "shared",
  "tiles": { "...": "arena/material/tile/..." },
  "lights": { "...": "arena/material/light/..." }
}
```

`style.json` defines:

- style ID and display name
- series/episode metadata
- optional `fallback_style` for asset/material lookup
- semantic tile-kind to material mappings
- semantic light-type to visible/hidden material mappings

`TileMaterial` and `LightMaterial` resolve through the fallback chain. A level
must declare `style`; missing styles or materials are validation errors.

## Source Manifests

Each asset set root has an `assets.json` manifest in format version 2:

```json
{
  "format_version": 2,
  "style": "arena",
  "assets": [
    {
      "id": "arena/mesh/block/floor",
      "kind": "mesh",
      "style": "arena",
      "category": "block",
      "group": "floor",
      "path": "blocks/floor/floor.gltf",
      "mesh_id": "arena/mesh/block/floor"
    }
  ]
}
```

Rules:

- Canonical asset IDs are `<style>/<kind>/<category>/<name>`.
- `path` is relative to the asset-set root (`common/` or `arena/`).
- Manifest paths, glTF buffers, glTF images, and audio must stay inside the
  asset-set directory; assetcheck rejects escaping paths and missing files.
- `legacy_source` fields and external legacy paths are not part of source
  manifests.
- IDs are stable and namespaced; do not add flat IDs or manifest v1 files.
- `category` values must be one of the canonical asset categories used by the
  pack validator (`block`, `character`, `enemy`, `item`, `special`, `tile`,
  `prop`, `door`, `light`, `ui`, `audio`, `environment`, `effect`, `level`,
  `debug`).

## Generation and Validation

The source pack `source/assets/pack/gokeen.gkp` is the deterministic runtime
pack embedded into the binary via `go:embed`.

Regenerate sources, level data, and the pack with:

```sh
go generate ./assets
```

`gokeen-assetconv`:

- loads the existing source pack,
- rebuilds procedural arena meshes/materials/textures and synthesized audio,
- loads `style.json` from `common/`, `arena/`, and `keen1/`,
- exports shared, arena, and keen1 model sources as glTF + `.bin` + numbered
  textures,
- writes per-asset-set `assets.json` manifests,
- rewrites `source/levels/data/arena.json`,
- writes the deterministic pack and asset report.

Validation:

```sh
go run ./cmd/gokeen-assetcheck
go run ./cmd/gokeen-levelcheck
go test ./...
```

`gokeen-assetcheck` verifies pack integrity, manifest references, relative
paths, glTF buffers/geometry, texture basename numbering, unexpected texture
files, and level references.

## Adding or Moving an Asset

1. Place it under the correct asset set and category:
   `source/assets/<set>/<category>/<asset-name>/`.
2. Use the asset name as the folder and mesh basename:
   `<asset-name>.gltf` and `<asset-name>.bin`.
3. Put its textures in `textures/<asset-name><N>.png`.
4. Regenerate with `go generate ./assets` so manifests, levels, and pack update.
5. Run `gokeen-assetcheck`, `gokeen-levelcheck`, and tests.
6. Never reference files outside `source/`.
