# GoKeen Assets

This document defines the current source-asset layout, style system, generated
runtime pack, and validation rules. All runtime asset references stay inside
`source/`; paths escaping the source root are rejected.

## Asset Sets

```text
source/assets/
  common/    shared assets (style id: shared)
  arena/     arena style assets (style id: arena)
  keen1/     Keen 1 backport style assets (style id: keen1)
  pack/      generated embedded runtime pack (gokeen.gkp)
```

- **`common/`** backs style id `shared`. It contains shared characters, enemies,
  items, props, audio, and common dependencies inherited by other styles.
- **`arena/`** backs style id `arena`, falling back to `shared`. It owns split
  arena block meshes (`floor`, `high`, `ramp`, `wall`, `cover`, `tunnel`,
  `overlook`, `spawn`, `border`), props (`light-cool`, `light-alien`,
  `skyline`), and the style/material mappings.
- **`keen1/`** backs style id `keen1` ("Keen 1: Marooned on Mars", series keen,
  episode 1), falling back to `shared`. It contains backported Level 1 block
  models, material-split level geometry, textures, and `specials/exit`.

Style IDs are used by level JSON and asset IDs. Folder names equal style IDs
except `common/` backing `shared`.

## Directory Convention

```text
source/assets/<asset-set>/
  style.json
  assets.json
  <category>/<asset-name>/
    <asset-name>.gltf
    <asset-name>.bin
    textures/
      <asset-name><N>.png
```

Categories:

- `blocks/`: structural blocks/tileset geometry.
- `items/`: pickups, weapons, item models.
- `props/`: non-structural/visual-only meshes.
- `enemies/`: enemy meshes and related audio.
- `characters/`: playable character meshes and related audio.
- `specials/`: gameplay markers/special assets (spawns, exits, doors, poles).
- `audio/`: shared non-model audio (ambience/effect/ui).

Asset source rules:

- Folder name equals asset basename.
- Mesh files are `<asset-name>.gltf` + `<asset-name>.bin`.
- Textures are `textures/<asset-name><N>.png`, numbered from 1 without gaps.
- glTF buffer/image URIs are relative to the asset folder.
- Audio tied to an asset group is colocated in that group folder.
- Paths/names are lowercase ASCII and relative; absolute paths, `..`, and
  escapes are rejected.
- The exporter recreates `textures/` on export so stale textures cannot remain.

## Style Files

Each set has `style.json` with:

- `format_version`, style `id`, display `name`, optional series/episode.
- optional `fallback_style` for asset/material lookup.
- semantic tile-kind → material mappings.
- semantic light-type → visible/hidden material mappings.

`TileMaterial` and `LightMaterial` resolve through the fallback chain. Levels
must declare `style`; unknown styles/materials fail validation.

Example shape:

```json
{
  "format_version": 1,
  "id": "arena",
  "name": "Practice Arena",
  "series": "gokeen",
  "fallback_style": "shared",
  "tiles": { "floor": "arena/material/tile/floor", "...": "..." },
  "lights": { "warm": { "hidden": "...", "visible": "..." } }
}
```

## Source Manifests

Each set root has manifest v2 `assets.json`:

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

- Canonical IDs are `<style>/<kind>/<category>/<name>`.
- `path` is relative to the asset-set root.
- `legacy_source`/external legacy paths are not part of source manifests.
- IDs are stable/namespaced; flat IDs and manifest v1 files are invalid.
- Categories must be recognized by the pack validator (`block`, `character`,
  `enemy`, `item`, `special`, `tile`, `prop`, `door`, `light`, `ui`, `audio`,
  `environment`, `effect`, `level`, `debug`).

## Runtime Pack

The runtime pack `source/assets/pack/gokeen.gkp` is deterministic, content-hash
checked, embedded with `go:embed`, and contains meshes, materials, textures,
skeletons, clips, audio, styles, and validation metadata. `assets.Store`
provides typed lookups (`MeshID`, `MaterialID`, `TextureID`, `SkeletonID`,
`ClipID`, `AudioClipID`); missing IDs are errors.

### Runtime-Generated Gameplay Visuals

Some current gameplay visuals are not pack assets:

- grid tiles are compiled to visual/collision meshes at level load from the
  level style's materials (`levels.BuildTileMeshes`).
- transport door frames and elevator platforms are runtime solid-box instances
  (`Renderer.AddSolidBoxInstance`) with colors/emissive values.
- portal surfaces and shimmer fallback are shaders/pipelines, not mesh assets.

## Generation and Validation

From `source/`:

```sh
make generate          # go generate ./assets ./shaders
go run ./cmd/gokeen-assetconv   # (invoked by generation pipeline)
go run ./cmd/gokeen-assetcheck
go run ./cmd/gokeen-levelcheck
go test ./...
```

`gokeen-assetconv` loads the existing pack, rebuilds procedural arena/audio
sources, exports style assets to glTF + `.bin` + numbered textures, writes
manifests, updates `levels/data/arena.json`, and writes a deterministic pack +
asset report.

`gokeen-assetcheck` verifies pack validation/round-trip, source manifest paths
and references, glTF buffers/indices/UVs/bounds/material references, texture
naming/unexpected files, audio format constraints, and level asset references.

`gokeen-levelcheck` validates backport-manifest levels and every JSON file in
`levels/data`, including `arena`, `portal_test`, and `elevator_test`, plus mesh
grid conformance for referenced geometry.

## Adding or Moving an Asset

1. Place files under the correct set/category/asset folder.
2. Use the asset name as folder/glTF/buffer basename.
3. Put textures under `textures/<asset-name><N>.png`.
4. Regenerate with `make generate` so manifests/pack/exports update.
5. Run assetcheck, levelcheck, and tests.
6. Never reference files outside `source/`.
