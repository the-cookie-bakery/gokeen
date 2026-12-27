# GoKeen Assets

This document defines the current source-asset layout, style system, generated
runtime pack, and validation rules. All runtime asset references stay inside
`source/`; paths escaping the source root are rejected.

## Raw Blender Assets

Editable raw assets live outside the embedded source tree:

```text
assets/enemies/
  yorp/yorp.blend
  garg/garg.blend
  vorticon/vorticon.blend
```

These `.blend` files are the sole editable source for the reworked Yorp, Garg,
and Vorticon enemies. Each file is self-contained: export meshes, deform rig,
actions, materials, packed textures, and a `gokeen.asset.json` Text datablock.

The conversion boundary is:

- `assets/` is raw and is not embedded in the game.
- `source/assets/` is generated game content. The enemy result lives inside
  `source/assets/pack/gokeen.gkp`, not in loose `.gltf`, `.bin`, or PNG files.
- The converter reads `.blend` files directly through Blender's Python data API.
  It does not use Blender's glTF exporter for these enemies.
- Temporary extraction data is written to a system temp directory and deleted.
  It is never checked in or treated as source.

Run these commands from `source/`:

```sh
REPO_ROOT="$(git rev-parse --show-toplevel)"

# Validate only
go run ./cmd/gokeen-assetimport lint --blender blender "$REPO_ROOT"/assets/enemies/*/*.blend

# Compile only the raw enemies into a standalone runtime pack
go run ./cmd/gokeen-assetimport build --out /tmp/enemies.gkp "$REPO_ROOT"/assets/enemies/*/*.blend

# Rebuild the real embedded pack (also compiles every raw enemy)
make generate

# Complete validation: generation, tests, vet, build, asset lint, checks
make check
```

### Design fidelity

Always compare against the existing design before modeling or reshaping an
enemy. Do not invent anatomy from a single sprite pose when a legacy model or
texture exists.

- **Yorp** (`old_game/NPC/Yorp1h/` and the previous exported Yorp): bright,
  clean lime-green, slightly squat pear body with tapered shoulders; a shorter,
  thicker smooth neck; a large green head ball carrying a dominant white eye
  with a black pupil; wide V-shaped mouth on the lower front with an inset mouth
  cavity, tongue, and ivory square tooth; short stubby green two-toed feet.
  Keep the head/eye large relative to the body (roughly 28% of body width) and
  do not return to the tall round body with a long thin neck. The neck is a
  curved eye stem: `neck_01 → neck_02 → head → eye` bends progressively toward
  the focused Keen (middle bone bends most) and performs a slow left/right idle
  scan when no target is focused. Do not add dark mottling, warts, claws,
  segmented stalks, or extra teeth.
- **Garg** (`old_game/NPC/Garg2/` and `GargUV1e.png`/`GargUV2c.png`): the
  **same bright green** as Yorp on a round/pear body; two thick uneven green
  eye stalks ending in green hoods with white eyes and small red irises; simple
  rounded green feet. Its huge smile is now a real articulated maw: dark inner
  cavity/throat, pink upper/lower gums, tongue driven by `tongue_01`/`tongue_02`,
  and individually rooted ivory teeth. Upper teeth/gums follow the body; lower
  teeth/gums follow `jaw`, so the runtime opens the mouth during focused
  approach/charge and snaps it shut after biting. Do not revert to the old flat
  black oval with floating cube teeth, and keep the round outer silhouette (no
  separate protruding chin, tusks, brows, warts, or segmented body).
- **Vorticon grunt** (no legacy 3D model exists; use the enemy spritesheet):
  lean blue-skinned humanoid, elongated pointed ears, dark navy uniform with
  teal boots and belt, hands with fingers, a real mouth cavity/tongue/ivory
  teeth, and a sidearm held in the right hand.
- The reimplementation may add geometry density, clean smooth silhouettes,
  normal/roughness detail, and better deformation, but must preserve the
  recognizable colors, proportions, facial layout, and silhouette of the
  reference design.

The optional baseline generator is `tools/blender/generate_enemies.py`. Run it
from the repository root if a reproducible starting point is needed:

```sh
blender -b --python tools/blender/generate_enemies.py -- "$PWD"
```

It writes the raw `.blend` files, but the `.blend` files remain authoritative.
Hand edits are expected to be made in Blender and saved with textures packed.

### Scene and collection layout

Every asset uses one scene and two collections:

```text
<asset>                    active scene, Metric units, scale 1.0, 30 fps
  <asset>_export           ONLY objects in this collection are exported
    <asset>_root           unparented Empty at (0, 0, 0), rotation 0, scale 1
      <asset>_rig          one ARMATURE, parented to the root, identity transform
      <asset>_<part>       one or more MESH objects, parented to the root
  <asset>_source           optional sculpt, control rig, reference sheets, etc.
```

Remember:

- In Blender the character stands on `Z = 0`, is centered on `X = 0`, and faces
  **-Y**. The importer converts this to engine space `(X, Y, Z) = (x_blender,
  z_blender, -y_blender)`, so the enemy faces engine **+Z** with Y up.
- Use real-world metres: Yorp is about 1.5 m with its neck, Garg about 1.9 m
  with its stalks, Vorticon about 1.9 m.
- Apply location, rotation, and scale on mesh objects before saving. A negative
  scale is not allowed.
- Only the root, one armature, and skinned meshes belong in `<asset>_export`.
  Reference cameras, lights, sculpts, control rigs, and source objects stay in
  `<asset>_source` and must not be parented into the export root.
- The `.blend` must not link external libraries. Packed textures are copied
  into the `.blend`; the external PNG used before packing is irrelevant.

### Naming contract

All names are lowercase ASCII `snake_case`. Blender auto-suffixes such as
`.001` or `.L` are rejected.

| Item | Required convention | Example |
|---|---|---|
| File and directory | `<asset>/<asset>.blend` | `yorp/yorp.blend` |
| Scene | `<asset>` | `yorp` |
| Export collection | `<asset>_export` | `yorp_export` |
| Root empty | `<asset>_root` | `yorp_root` |
| Armature object | `<asset>_rig` | `yorp_rig` |
| Mesh objects | `<asset>_<part>` | `yorp_body`, `garg_teeth_upper` |
| Bone | `snake_case`; use `_l`/`_r`, not `.L`/`.R` | `leg_l_03`, `eye_l_03` |
| Action | `<asset>_<clip>` | `yorp_walk`, `garg_bite` |
| Material | `<asset>_<surface>` | `yorp_skin`, `vorticon_uniform` |
| Image | `<material>_<slot>` | `yorp_skin_albedo`, `yorp_skin_surface` |
| UV maps | `uv0`, optional `uv1` | `uv0` |

Runtime IDs are derived; authors must not type or override them:

- mesh: `shared/mesh/enemy/<asset>`
- skeleton: `shared/skeleton/enemy/<asset>`
- clip: `shared/clip/enemy/<action-name>`
- material: `shared/material/enemy/<material-name>`
- texture: `shared/texture/enemy/<image-name>`

A mesh object may use more than one material. The extractor splits it into
material sections, and the pack compiler merges sections into runtime submeshes.

### Mesh rules

- Export geometry must be non-empty, skinned, and use smooth or intentional
  flat shading. No loose/degenerate geometry, non-finite values, or bad normals.
- Each mesh has exactly one **Armature** modifier pointing at `<asset>_rig`.
  Apply all other modifiers (Subdivision, Bevel, Solidify, etc.) before export.
- Shape keys, live cloth/hair simulation, and geometry-node output are not part
  of the export contract. Bake or apply them.
- `uv0` is required on every exported mesh object and every UV coordinate must
  be inside the `0..1` atlas range. `uv1` is optional; if absent, the runtime
  fills it with zeros.
- Lowest geometry must touch the ground plane in engine space: Blender minimum
  `Z = 0` within 2.5 cm. Total height must be within 0.4 m..3.0 m and geometry
  must stay within 2 m of the center line.
- Triangle budgets are hard linter limits. Stay below the maximum and avoid
  exporting multi-million-polygon sculpt meshes inside `<asset>_export`.

| Asset | Minimum triangles | Maximum triangles | Typical material count |
|---|---:|---:|---:|
| yorp | 4,000 | 30,000 | 6 (skin, eye, pupil, mouth, tongue, teeth) |
| garg | 8,000 | 50,000 | 7 (skin, eye, iris, mouth, gums, tongue, teeth) |
| vorticon | 8,000 | 60,000 | 9 (skin, uniform, gear, weapon, eye, iris, mouth, tongue, teeth) |

### Skeleton, skinning, and animation rules

The armature, weights, and actions are all inside the `.blend`. The pack
compiler exports the skeleton and sampled clips directly.

Skeleton:

- One `<asset>_rig` armature only. The first bone is `root`; parents must come
  before children. Cross-check the final rest hierarchy in Blender before
  naming role entries.
- Bone names follow the naming contract and are limited to 64 bones total
  because the runtime skinning palette holds 64 matrices.
- Rotate/translate/scale pose bones, not armature objects. Export bones must not
  carry live constraints or drivers; bake control-rig results into actions.
- The root bone stays in place horizontally. Vertical motion and leaning belong
  on `pelvis` or spine bones. Clip root bone horizontal drift must stay below
  2.5 cm (normally zero).
- Every exported vertex must have 1..4 bone weights, each group must match a
  bone name, and weights must sum to 1.0. Do not mix unweighted vertices or
  vertex groups that are not bones.

Rig role metadata in `gokeen.asset.json` tells gameplay and the linter which
bones mean what:

- `body`: the main body/pelvis bone (all assets).
- `legs`: ordered `hip`, `knee`, `end`, optional `foot`, and `side` (`1` for
  `_l`, `-1` for `_r`). Yorp and Garg use three-bone leg chains; Vorticon uses
  thigh/calf/foot.
- `eyes`: `pivot`, `gaze`, optional engine-space `origin`, and `side`. Yorp
  has one eye on its `eye` bone; Garg has independent `eye_l_*` and `eye_r_*`
  chains. The gaze bone's bind direction is Blender `-Y` (engine `+Z`).
- `jaw`: lower-jaw bone when the asset has a moving jaw (Garg, Vorticon).
- `head`: head bone (Vorticon); `arms`: upper/lower/hand chains with sides;
  `weapon`: weapon attachment bone (Vorticon).
- Rig roles must reference existing bones. `rig.eyes` may be empty only for
  assets without independent eye bones (currently a warning on Vorticon).

Actions and clips:

- Actions are Blender actions on `<asset>_rig`, named `<asset>_<clip>` with a
  fake user so they survive save/reload. Set the scene to 30 fps.
- Every action prefixed with `<asset>_` is considered an exported clip. It must
  be declared in manifest `clips`; every declared clip must have an action.
  Unrelated actions with other prefixes may remain in the source collection.
- Clips are sampled at every integer frame from start to end. Keep keyframes on
  integer frames and bake constraints/IK before saving.
- A clip declared `"loop": true` must have its first and last sampled pose
  equal within tolerance. Use whole-number sine cycles so frame 0 and frame N
  match; half cycles fail the loop check.
- Non-loop clips (attack, fire, hurt, die) start and end in valid poses and
  should finish in or near the next state (`die` -> `dead` where applicable).
- Required clip vocabulary:
  - Yorp: `walk`, `think`, `think2`, `idle`, `alert`, `lunge`, `hurt`, `conk`,
    `die`.
  - Garg: `think`, `idle`, `walk`, `run`, `bite`, `hurt`, `die`, `dead`.
  - Vorticon: `idle`, `walk`, `run`, `aim`, `fire`, `hurt`, `die`.
- `die` is the authored off-balance stagger/limp. Keep it short (Yorp/Garg 15
  frames = 0.5 s, Vorticon 18 frames = 0.6 s); the arena runtime adds the
  seeded gravity-driven fall, floor settle, splatter, and dissolve. Do not bake
  the entire floor collapse into `die`, or it will double with the runtime
  simulation.

### Materials and packed textures

Every exported mesh material must be a Blender material named
`<asset>_<surface>` and declared in the manifest. The material must have a
`Principled BSDF` node. Export materials may contain only supported image
texture inputs; bake procedural node trees first.

Each material has exactly two required slots:

1. **`albedo`** — `<material>_albedo`, sRGB image. This is the visible base
   color. Keep the manifest `base_color` at `[1, 1, 1, 1]` when albedo is
   already colored. Subtle clean procedural mottling is fine, but do not replace
   the reference palette with dark photorealistic grime.
2. **`surface`** — `<material>_surface`, Non-Color image. This is a packed
   tangent-space surface map:
   - `R`: normal X, encoded `0..1` (OpenGL tangent-space convention)
   - `G`: normal Y, encoded `0..1`
   - `B`: roughness, `0..1`
   - `A`: metallic, `0..1`
   - Normal Z is reconstructed from X/Y in the shader.

Texture rules:

- Images must be packed into the `.blend` (`Image > Pack`) and referenced by an
  Image Texture node on the matching material. Loose external files are
  unpacked/ignored and fail lint.
- Image datablock name must equal the material slot name above and the node
  name should match it too for easy inspection.
- Format must be PNG, square, power-of-two size from 64 to 2048 pixels. Use
  1024 for hero skin/uniform albedo+surface and 512 for small eye/mouth parts
  where appropriate.
- Colorspace: albedo `sRGB`; surface `Non-Color`.
- Every image declared by a material must exist, be packed, be used by that
  material, and have no other material claiming the same image.
- Runtime materials have two layers: albedo and surface. The shader samples
  albedo at `uv0` and the surface map at `uv0`; normal XY, roughness, and
  metallic modify lighting without requiring extra vertex attributes.
- The unpacked source PNG is not part of the repository; only the packed copy
  in the `.blend` matters. The converter never writes loose texture files into
  `source/assets`.

### `gokeen.asset.json` manifest

Add a Text datablock named `gokeen.asset.json` inside every asset `.blend`.
It must be valid JSON. Required fields and value types are validated, and the
linter requires exact agreement between declared and exported names. Top-level
extension keys are retained as optional extra data. Minimal shape:

```json
{
  "format_version": 1,
  "asset": "yorp",
  "style": "shared",
  "category": "enemy",
  "group": "yorp",
  "blender": "5.3",
  "rig": {
    "body": "pelvis",
    "legs": [
      { "hip": "leg_l_01", "knee": "leg_l_02", "end": "leg_l_03", "side": 1 },
      { "hip": "leg_r_01", "knee": "leg_r_02", "end": "leg_r_03", "side": -1 }
    ],
    "eyes": [
      { "pivot": "eye", "gaze": "eye", "origin": [0.0, 1.42, 0.16], "side": 0 }
    ]
  },
  "clips": {
    "idle": { "loop": true },
    "walk": { "loop": true },
    "die": { "loop": false }
  },
  "materials": {
    "yorp_skin": {
      "albedo": "yorp_skin_albedo",
      "surface": "yorp_skin_surface",
      "base_color": [1.0, 1.0, 1.0, 1.0],
      "specular": [0.34, 0.42, 0.24],
      "shininess": 58,
      "emissive": [0.0, 0.0, 0.0],
      "alpha_mode": "opaque",
      "double_sided": false
    }
  }
}
```

Manifest reminders:

- `asset` is the lowercase asset key (`yorp`, `garg`, `vorticon`); it must match
  the `.blend` filename, scene, export collection prefix, and object prefixes.
- `style` is `shared`, `category` is `enemy`, `group` is the asset key.
- `clips` keys are the suffix after `<asset>_`; `loop` must match the action.
- `materials` keys are full material names; image fields are full image
  datablock names. `alpha_mode` is one of `opaque`, `mask`, `blend`.
- `emissive` is an RGB factor for unlit glow; `specular` and `shininess` remain
  fallback/preview values for legacy lighting.
- `origins` in `rig.eyes` are in engine coordinates `(x, y-up, z-forward)`, not
  Blender coordinates.

### Asset creation process

1. **Inspect the reference first.** For Yorp/Garg, open or render the legacy
   model/texture under `old_game/NPC/` (and the old exported enemy if needed)
   before changing the design. For Vorticon, use the enemy spritesheet. Write
   down the silhouette, dominant colors, eye/mouth layout, and limb count.
2. **Start from a copy or the baseline generator.** Work in
   `assets/enemies/<asset>/<asset>.blend`. If regenerating from
   `generate_enemies.py`, treat the result as a starting point and do design
   review in Blender rather than inventing a new creature.
3. **Block out proportions.** Use the ground plane, facing `-Y`, metric scale,
   and real enemy height. Check silhouette from front, side, and 3/4 views
   against the reference.
4. **Model the export meshes.** Build smooth high-detail geometry, apply
   modifiers, unwrap `uv0` inside `0..1`, and keep each object in
   `<asset>_export` under `<asset>_root`. Keep sculpt/reference objects in
   `<asset>_source`.
5. **Make the materials and pack textures.** Create `<asset>_<surface>`
   materials with Principled BSDF, named albedo and surface images. Bake and
   pack PNGs at the chosen power-of-two resolution. Verify the sRGB/Non-Color
   colorspaces and packed state before continuing.
6. **Build the skeleton and weights.** Create one deform armature named
   `<asset>_rig`; add root, body, limbs, and any eyes/jaw/weapon bones; parent
   mesh objects to `<asset>_root` and add one Armature modifier. Assign 1..4
   normalized weights per vertex and check the rig roles in the manifest.
7. **Author actions.** Create one action per gameplay clip, prefix it with
   `<asset>_`, keep integer keyframes at 30 fps, close every looping clip, keep
   root motion in place, and set fake users. Test playback in Blender from
   several frames.
8. **Write the manifest.** Add/update the `gokeen.asset.json` Text datablock:
   rig roles, complete clip list with loop flags, and complete material/image
   list. Remove stale entries whenever bones, clips, materials, or images are
   renamed.
9. **Lint and fix.** Run `gokeen-assetimport lint` on the affected `.blend(s)`.
   Fix every error. Diagnostics name the offending object, bone, action, image,
   or manifest path; do not bypass them by renaming runtime IDs.
10. **Compile and test.** Run `make generate` from `source/`, then `make
    assetlint` and `make check`. `go run ./cmd/gokeen-assetimport build --out
    /tmp/enemies.gkp ...` is useful for inspecting just the compiled enemy pack.
    Confirm the pack contains the expected mesh, skeleton, clips, materials, and
    textures and that gameplay tests still pass.
11. **Visual acceptance.** Render the `.blend` from front/side/3-4 views and
    compare against the legacy model and spritesheet. The model must read as the
    same character before it is accepted, regardless of triangle count or
    texture resolution.
12. **Do not add generated mirrors.** Never create `.gltf`, `.bin`, loose
    `textures/` output, or copies of the `.blend` inside `source/assets/` for a
    migrated enemy. `make generate` writes only the embedded pack; raw
    `.blend` files stay under `assets/`.

### Creation checklist

- [ ] Scene uses Metric scale 1, 30 fps, active scene `<asset>`.
- [ ] `<asset>_export` contains only root + armature + skinned meshes.
- [ ] Root and armature transforms are applied at the origin.
- [ ] Character faces Blender `-Y`; engine sees `+Z`; feet touch `Z=0`.
- [ ] Mesh/material/action/bone/image names follow the table and are unique.
- [ ] No auto-suffixed names, linked libraries, shape keys, or live constraints.
- [ ] Every mesh has `uv0`, one Armature modifier, valid normals, and 1..4
  normalized weights.
- [ ] Triangle count is within the asset budget.
- [ ] Every material has `albedo` (sRGB) and `surface` (Non-Color) packed PNGs.
- [ ] All actions are on `<asset>_rig`, declared in the manifest, loop correctly,
  and keep the root in place.
- [ ] Rig roles reference real bones and eye gaze directions face forward.
- [ ] `gokeen-assetimport lint` reports zero errors.
- [ ] `make check` passes after regenerating the embedded pack.
- [ ] Visual comparison against the legacy design or spritesheet is accepted.
- [ ] No loose generated enemy files were added under `source/assets/`.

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
- `enemies/`: legacy embedded enemy audio and not-yet-migrated enemy files.
  Migrated Yorp/Garg/Vorticon geometry comes directly from `assets/enemies/*.blend`.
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
go run ./cmd/gokeen-assetimport lint --blender blender ../assets/enemies/*/*.blend
go run ./cmd/gokeen-assetcheck
go run ./cmd/gokeen-levelcheck
go test ./...
```

`gokeen-assetconv` loads the existing pack, compiles raw `.blend` enemies
directly into runtime mesh/material/texture/skeleton/clip records, rebuilds
procedural arena/audio sources, exports remaining legacy style assets to glTF,
writes manifests, updates `levels/data/arena.json`, and writes a deterministic
pack + asset report.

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
