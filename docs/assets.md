# GoKeen Assets

This document defines the raw Blender source layout, generalized asset
manifests and lint profiles, deterministic pack build, and validation rules.

## Source Layout

All editable geometry lives under repository `assets/` as `.blend` files:

```text
assets/
  enemies/{yorp,garg,vorticon}/*.blend
  characters/keen/{keen,keen_skinned,keen_pogo,keen_dead}.blend
  items/{pogo,gun,key,pizza,soda}/*.blend
  props/exit_sign/exit_sign.blend
  arena/blocks/*/*.blend
  arena/props/{light_cool,light_alien,skyline}/*.blend
  keen1/blocks/*/*.blend
  keen1/specials/exit/exit.blend
  debug/cube/cube.blend
  effect/laser_bolt/laser_bolt.blend
  manifests/{shared,arena,keen1}.json      # generated source manifests
```

`source/assets/` contains only:

- `<style>/style.json` for styles `shared` (directory `common/`), `arena`, and
  `keen1`.
- Procedurally generated, deterministic audio WAV sources under
  `source/assets/common/` plus the generated audio manifest
  `source/assets/common/assets.json`.
- The embedded runtime pack `pack/gokeen.gkp`, its golden hash
  `pack/gokeen.sha256`, and Go pack/asset packages.

Never add `.gltf`, `.glb`, `.bin`, loose `.png`, or `textures/` mirrors under
`source/assets/`; raw `.blend` files pack their PNG textures directly.

## Raw Blender Contract

Each `.blend` file contains:

- active scene named `<asset>`, metric units scale `1.0`, 30 fps.
- export collection `<asset>_export` containing only `<asset>_root`
  (unparented Empty at origin), optional `<asset>_rig` (Armature parented to the
  root), and one or more mesh objects named `<asset>_<part>` parented to the
  root.
- optional `<asset>_source` collection for sculpts/reference material (not
  exported).
- a Text datablock named `gokeen.asset.json` with the asset manifest.
- packed PNG textures referenced by material nodes; no linked libraries.

Static assets omit the armature, armature modifier, vertex groups, and skin
weights. Skinned assets have one Armature modifier per mesh, normalized 1..4
bone weights, and optional actions prefixed with `<asset>_` (or explicitly
named via manifest clip `action`).

Coordinate conversion is fixed: Blender `(x, y, z)` maps to engine
`(x, z, -y)`. Characters face Blender `-Y` (engine `+Z`). Enemy assets must
stand on Blender `Z = 0`; other classes preserve authored offsets used by
existing levels.

### Manifest

```json
{
  "format_version": 1,
  "asset": "floor",
  "style": "arena",
  "category": "block",
  "group": "floor",
  "profile": "block",
  "blender": "5.3",
  "source": "migrated legacy pack asset",
  "metadata": { "original_name": "arena floor" },
  "mesh_id": "arena/mesh/block/floor",
  "mesh_name": "arena floor",
  "skeleton_id": "shared/skeleton/character/keen",
  "materials": {
    "floor_metal": {
      "id": "arena/material/tile/floor",
      "name": "arena floor",
      "albedo": "floor_metal_albedo",
      "surface": "floor_metal_surface",
      "albedo_uv_set": 0,
      "albedo_blend": "replace",
      "albedo_flags": 0,
      "extra_layers": [
        { "image": "floor_metal_layer1", "uv_set": 1, "blend": "multiply", "flags": 65537 }
      ],
      "base_color": [1, 1, 1, 1],
      "specular": [0.2, 0.2, 0.2],
      "shininess": 24,
      "emissive": [0, 0, 0],
      "alpha_mode": "opaque",
      "double_sided": false
    }
  },
  "clips": {
    "walk": {
      "loop": true,
      "id": "shared/clip/character/keen_walk",
      "name": "walk"
    }
  }
}
```

Fields:

- Required: `format_version` (`1`), `asset` (snake_case and matching filename),
  `style`, `category`, `group`, `materials`.
- Optional: `profile` (`enemy`, `character`, `item`, `prop`, `block`; inferred
  from category when omitted), `blender`, `source`, `metadata` (snake_case keys
  with non-empty values), explicit `mesh_id`, `mesh_name`, `skeleton_id`,
  `rig`, `clips`.
- Runtime IDs default to `<style>/mesh/<category>/<group>`,
  `<style>/skeleton/<category>/<asset>`, `<style>/clip/<category>/<action>`,
  `<style>/material/<category>/<material>`,
  `<style>/texture/<category>/<image>`. Explicit `id`/`mesh_id`/`skeleton_id`
  fields preserve stable IDs for existing content and style material mappings.
- Material names must be `<asset>_<surface>` in snake_case. Albedo image name
  must be `<material>_albedo`; optional surface image must be
  `<material>_surface`. Enemy assets require both albedo and packed surface;
  other profiles allow albedo plus optional surface/extra layers.
- Surface maps use `R,G` tangent normal XY (OpenGL +Y), `B` roughness, `A`
  metallic and set `MaterialLayerFlagSurface`. `extra_layers` preserves
  additional UV/blend/flags layers (for example Keen1 UV1 lightmaps).
- Textures are PNG, square power-of-two from 64 to 2048, packed in the blend.

### Asset-class lint profiles

- `enemy`: armature and rig roles required; bones strict snake_case; clips
  required with loop/root-motion checks; strict albedo+surface packed textures;
  Yorp/Garg/Vorticon triangle budgets, ground contact, height, and center checks.
- `character`: static or rigged; optional rig/clips; relaxed mixed-case legacy
  bone names; allows authored model units/offsets; broad triangle budget.
- `item`, `prop`, `block`: static or optional rigged; no ground/scale/center
  limitation; optional clips; broad triangle budget. Asset-specific position and
  size are preserved for existing levels, tiles, and prefabs.

### Enemy design fidelity

Always compare against the existing design before remodeling or reshaping an
enemy. Preserve the recognizable silhouette, colors, facial layout, and
proportions from the legacy reference material:

- **Yorp** (`old_game/NPC/Yorp1h/` reference): bright lime-green squat pear
  body, shorter curved eye-stem neck, large green head ball with dominant white
  eye/black pupil, wide V-shaped mouth cavity with tongue and ivory tooth, two
  stubby green two-toed feet.
- **Garg** (`old_game/NPC/Garg2/` reference): same bright green round/pear body,
  two thick uneven eye stalks with green hoods and white eyes/red irises,
  rounded feet, and an articulated maw with gums, tongue, and rooted ivory teeth.
- **Vorticon grunt** (spritesheet reference): lean blue-skinned humanoid,
  pointed ears, dark navy uniform with teal boots/belt, articulated mouth, and a
  right-hand sidearm.

Enemy runtime IDs remain `shared/mesh/enemy/<asset>`,
`shared/skeleton/enemy/<asset>`, `shared/clip/enemy/<action>`, and
`shared/material/enemy/<material>`. Required clip vocabularies are: Yorp
`walk/think/think2/idle/alert/lunge/hurt/conk/die`; Garg
`think/idle/walk/run/bite/hurt/die/dead`; Vorticon
`idle/walk/run/aim/fire/hurt/die`.

## Deterministic Full Pack Build

From `source/`:

```sh
make generate
```

`source/assets/generate.go` runs `toolchain/assetconv`, which:

1. starts from an empty `assets.Pack` (never reads the previous `gokeen.gkp`),
2. loads `style.json` from `shared`, `arena`, and `keen1`,
3. scans every raw `.blend` under `assets/` in sorted order, runs
   `blenderasset.Extract`/`Lint`/`Compile`, and merges records,
4. adds the procedural arena collision/layout mesh and missing style material
   fallback, and writes `levels/data/arena.json`,
5. synthesizes deterministic audio via `toolchain/internal/content/sfx` and
   writes WAV audition sources + audio manifest,
6. writes raw source manifests to `assets/manifests/<style>.json` and
   `source/build/asset-report.json`,
7. validates and writes `source/assets/pack/gokeen.gkp` atomically, plus the
   golden SHA-256 in `source/assets/pack/gokeen.sha256`.

`make packcheck` repeats the full build into a temporary directory and
byte-compares both the pack and report against the committed outputs.

## Validation Commands

From `source/`:

```sh
make test             # Go tests including golden embedded pack hash
make assetlint        # lint every raw assets/**/*.blend
make assetcheck       # golden hash, raw manifests/.blend coverage, audio, no mirrors, levels
make levelcheck       # validate all levels/data/*.json and mesh grid conformance
make packcheck        # deterministic full rebuild byte comparison
make check            # complete gate
```

`gokeen-assetimport lint` and `gokeen-assetimport build` remain available for
individual `.blend` files:

```sh
go run -C ../toolchain ./assetimport lint --blender blender ../assets/items/gun/gun.blend
go run -C ../toolchain ./assetimport build --blender blender --out /tmp/assets.gkp ../assets/items/gun/gun.blend
```

## Adding or Changing an Asset

1. Edit or create the raw `.blend` under `assets/` following the naming,
   collection, point-of-origin, and packed-texture conventions.
2. Update its `gokeen.asset.json` manifest (rig roles, clips, materials,
   explicit runtime IDs/metadata).
3. Run `make assetlint` and fix all diagnostics.
4. Run `make generate` to rebuild the pack, manifests, arena level, report, and
   golden hash.
5. Run `make check` (including `packcheck`) and verify gameplay/tests.
6. Do not add glTF/bin/PNG mirrors or loose generated files under
   `source/assets/`.
