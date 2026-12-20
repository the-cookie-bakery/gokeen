# GoKeen Implementation Plan

## Purpose

GoKeen is a new implementation of the unfinished Commander Keen 3D prototype
originally written in Blitz3D. The new game is written in Go, uses SDL2 for
window/input/audio platform integration, and renders through Vulkan with custom
shaders.

The project reuses the original game's art and level content by converting the
legacy `.b3d`, `.3ds`, and `.dat` files into new, editable source assets. The
legacy formats are not used at runtime.

See `current-state.md` for the current implemented snapshot, `architecture.md`
for subsystem design, and `tasks.md` for the verified backlog.

## Locked Decisions

The decisions below are targets for the project. See `current-state.md` for what
is implemented right now.

| Area | Decision |
|---|---|
| Language | Go, standard library only, plus `golang.org/x/image` where needed |
| Platform | Linux first; platform code isolated for later Windows/macOS support |
| Window/input/audio | SDL2 through a hand-written cgo bridge |
| Rendering | Vulkan through a hand-written cgo bridge |
| Asset conversion | Offline only; legacy formats never loaded by the game at runtime |
| Editable meshes | glTF 2.0 plus binary buffers and PNG textures |
| Editable levels | JSON with stable IDs and asset references |
| Runtime assets | Generated `.gkp` pack embedded with `go:embed` |
| Lighting | Modern Blinn-Phong, baked lightmaps, dynamic lights, HDR/tone mapping |
| Physics | Custom triangle BVH plus swept capsule character controller |
| Tick rate | 120 Hz fixed simulation; interpolated rendering |
| First milestone target | Level 1 vertical slice |
| Editor readiness | Stable IDs, schemas, round-trippable JSON, dev asset viewer |

## Non-Goals

- Runtime compatibility with Blitz3D data structures.
- Running the original executable or emulating Blitz3D.
- Fabricating missing Levels 3, 4, and 16.
- Building a full level editor during the vertical-slice phase.
- Third-party Go modules for SDL, Vulkan, ECS, or rendering.

## Asset Pipeline

```text
source/assets/pack/gokeen.gkp (existing source pack)
        |
        v
gokeen-assetconv
        |
        +--> source/assets/common/style.json
        +--> source/assets/common/assets.json
        +--> source/assets/common/<category>/<asset-name>/
        |      <asset-name>.gltf, <asset-name>.bin, textures/<asset-name><N>.png
        +--> source/assets/arena/style.json
        +--> source/assets/arena/assets.json
        +--> source/assets/arena/<category>/<asset-name>/
        |      <asset-name>.gltf, <asset-name>.bin, textures/<asset-name><N>.png
        +--> source/assets/keen1/style.json
        +--> source/assets/keen1/assets.json
        +--> source/assets/keen1/<category>/<asset-name>/
        |      <asset-name>.gltf, <asset-name>.bin, textures/<asset-name><N>.png
        +--> source/levels/data/*.json
        +--> build/asset-report.json
        |
        v
source/assets/pack/gokeen.gkp (deterministic runtime pack)
        |
        v
go:embed -> final binary
```

Asset sets and conventions are documented in `assets.md`:

- `common/` is the shared asset set backing style id `shared`.
- `arena/` is the first complete style asset set (style id `arena`, falling
  back to `shared`).
- `keen1/` is the backported Keen 1 style asset set (style id `keen1`, label
  `"Keen 1: Marooned on Mars"`, episode 1, falling back to `shared`).
- Asset folders are `<asset-set>/<category>/<asset-name>/` with matching glTF
  and bin basenames, numbered textures in `textures/`, and per-asset-set
  `style.json`/`assets.json`.

### Legacy Import Rules

- B3D is parsed as little-endian chunked data.
- Materials are resolved per `TRIS` brush, not only from the `MESH` master brush.
- Two UV sets are supported. Texture flag `0x10000` selects the second UV set.
- Texture blend `5` is treated as multiply (legacy lightmap blending).
- Skeletal node/key data is parsed; conversion into glTF skins and animation
  clips is planned.
- Static level geometry is flattened to world space and split for culling.
- 3DS files are parsed as little-endian chunked data.
- Legacy texture paths are resolved by relative path first, then by lowercase
  basename, then by deterministic fallback.
- Missing textures produce checker/average-color fallbacks and a report entry.
- Level `.dat` files are decoded in a dedicated Phase 0 task and validated
  against level bounds and walkable surfaces.
- `map2b.b3d` is the hub level.
- `Level1.b3d` and `level1.dat` are the Level 1 sources.
- `Level2ba.b3d` and `level2.dat` are the Level 2 sources.
- `Level5a_gls.b3d` is the Level 5 source; entity placement is authored manually.
- Levels 3, 4, and 16 are tracked as missing assets.

## Level JSON

Levels are the source of truth for entity placement, lighting, triggers, and
geometry instances. The format is versioned and validated strictly.

Core rules:

- Stable string IDs for levels, geometry instances, entities, lights, and triggers.
- Positions and rotations are fully 3D.
- Rotations are Euler degrees in source JSON.
- Geometry references mesh assets; polygon data is not embedded in level JSON.
- No derived runtime data is persisted.
- Optional `editor` metadata supports future layers, groups, locks, and notes.
- Preserving unknown extension fields on round-trip is a planned editor feature.

Entity definitions are registered with a typed schema so the runtime, validator,
and future editor agree on property fields.

## Rendering

- Vulkan forward/forward+ renderer.
- Per-pixel Blinn-Phong shading.
- Ambient, diffuse, specular, emissive, and lightmap contributions.
- Directional, point, and spot lights.
- sRGB texture sampling and linear-space lighting.
- HDR offscreen target, exposure, tone mapping, gamma conversion.
- FXAA baseline; optional MSAA.
- Alpha-test, alpha-blend, and additive pipelines.
- Skeletal skinning with bone palettes.
- Sprite and billboard rendering for lasers, impacts, and shadows.
- Skybox and fog.
- Frustum culling and spatial mesh chunks.
- Blob shadows initially; directional shadow maps in polish.

## Physics and Gameplay

- Triangle BVH generated offline.
- Swept capsule character controller with slide, ground snap, step-up, and slopes.
- Third-person spring-arm camera with collision.
- Fixed 120 Hz simulation.
- Keen: run, jump, pogo bounce, laser, health, lives, respawn.
- Pogo: equipped item, Ctrl deploy toggle, higher chained bounces, skinned
  `KeenPogo.3ds` attachment on the labelled Keen skeleton.
- Laser: ammo, raycast/projectile, impacts, Yorp stun, repeated-hit death.
- Enemies: Yorp first, then Garg and PatPat.
- Items: pogo, sign, teddy, lollipop, pizza, soda, gun, key, book, bear.
- Exits and map level entrances.
- HUD, title, options, controls, pause, game over.

## Milestones

### M0 - Legacy archaeology and conversion specification

- Decode `.dat` semantics and validate placements.
- Inventory assets and missing references.
- Define glTF mapping, coordinate conversion, and material/animation conversion.
- Seed the backport manifest.
- Define verification criteria.

### M1 - Platform and renderer bring-up

- SDL2 cgo bridge: window, events, input, audio device.
- Vulkan cgo bridge: instance, device, swapchain, clear screen.
- Validation layers and resize handling.
- Runnable game binary.

### M2 - Import pipeline and static level viewer

- B3D, 3DS, texture, and `.dat` importers.
- glTF writer and verifier.
- Pack writer/reader and typed asset store.
- Level JSON loader and validator.
- Asset viewer tool.
- Level 1 static geometry renders with textures and lightmaps.

### M3 - Modern lighting and materials

- Blinn-Phong shaders.
- Dynamic lights from level JSON.
- Lightmap blending.
- HDR, tone mapping, gamma, FXAA.
- Alpha and additive passes.

### M4 - Player, physics, camera

- BVH and capsule collision.
- Fixed timestep.
- Third-person camera.
- Keen movement and skeletal animation.
- Slopes, step-up, jumping, respawn.

### M5 - Level 1 vertical slice

- Pogo.
- Laser and impacts.
- Yorp AI, stun, death.
- Pickups, score, health, ammo, key.
- Exit and level transition.
- HUD and sound effects.
- Level 1 completable.

### M6 - Full backport pass

- Level 2, Level 5, and map hub.
- Garg/PatPat.
- Title, options, controls, pause, game over.
- Fullscreen/widescreen.
- Backport manifest updated to validated/playable.

### M7 - Polish and editor readiness

- Performance profiling and culling.
- Directional shadows, optional SSAO/bloom.
- Normal mapping where metadata exists.
- Save/settings persistence.
- JSON round-trip and editor-schema tests.
- Reproducible verification reports.

## Verification Strategy

- Pure Go unit tests for math, ECS, levels, assets, physics, animation, and
  legacy parsers.
- Round-trip tests for asset packs and level JSON.
- Structural verification of imported glTF against legacy import reports:
  mesh counts, triangle counts, vertex counts, bounds, UVs, materials,
  animation tracks, and texture dimensions.
- Deterministic gameplay replay tests for movement, pogo, and raycasts.
- Renderer smoke tests with Vulkan validation layers where possible.
- `gofmt`, `go vet`, and `go test ./...` before each milestone is considered
  verified.

## Backport Tracking

`source/levels/backport.json` is the machine-readable level backlog. Statuses:

- `missing-source`
- `imported`
- `validated`
- `playable`
- `polished`

Current backlog:

| Level | Source | Entity data | Current status |
|---|---|---|---|
| map | `Map/map2b.b3d` | manual | imported |
| level1 | `Levels/Level1/Level1.b3d` | `level1.dat` | imported |
| level2 | `Levels/Level2/Level2ba.b3d` | `level2.dat` | imported |
| level5 | `Levels/Level5/Level5a_gls.b3d` | manual | imported |
| level3 | missing | missing | missing-source |
| level4 | missing | missing | missing-source |
| level16 | missing | missing | missing-source |


## Current Implementation Status

The current snapshot is maintained in `current-state.md`. In short:

Implemented:

- Core math, ECS, fixed-step clock, BVH/capsule physics, animation sampling.
- Typed asset IDs, deterministic `.gkp` packs, embedded pack loading.
- Strict level JSON loading/validation and backport manifest.
- Legacy B3D/3DS/.dat parsing, texture resolution, BMP/PNG conversion.
- Static conversion for `map`, `level1`, `level2`, and `level5`.
- Editable glTF exports, source manifest, conversion reports, and verification.
- SDL2 window/input/surface bridge.
- Vulkan static mesh pipeline with depth, textures, lightmaps, and Blinn-Phong
  shading.
- Third-person Keen controller with movement, jump, pogo, laser, and pickups.
- Skinned Keen walk/jump/shoot animation and head pitch.
- Hand-held gun and moving projectile laser.
- Yorp actor with stun state.
- Exit trigger and Level 1 -> Level 2 transition.
- Cursor release on exit and SIGINT/SIGTERM.
- Debug window-title HUD.
- Explicit per-level rules (`rules.pogo_allowed` required on every level).
- First-party symmetric Practice Arena with high grounds, cover maze, central
  tunnel, and side tunnels.
- Headless session simulation with N human slots, teams, hit-scan combat, Yorp
  and Garg bots, respawning, team score, and actor-vs-actor collision.
- First-person arena runtime with mouse look, gun viewmodel, tracers, and
  skinned Garg rendering.
- 2D UI pipeline with procedural bitmap font, main menu, host setup, join
  screen with LAN discovery, lobby, HUD, hit markers, pause overlay, and
  match-winner banner.
- LAN listen-server networking: UDP beacons, TCP lobby/control, UDP input and
  compact 60 Hz snapshots, host-authoritative multi-human Keen team with
  skinned remote players.
- Two local instances verified end-to-end: host lobby -> join via discovery or
  direct address -> host starts game -> both render arena and HUD.
- LAN client prediction using the shared 120 Hz movement kernel, ack-based
  reconciliation with unacknowledged input replay, decaying visual correction,
  50 ms remote-actor snapshot interpolation, and snapshot-carried gameplay
  events for tracers, hit markers, reload/charge messages, and respawn resets.
- Procedural audio pack (35 clips) with SDL queued audio, spatial Go mixer,
  buses, coalescing, and solo/host/LAN-client event wiring.
- CPU particle/decal/beam FX system with procedural atlas, additive/alpha FX
  pipelines, tracer/muzzle/impact effects, blood splatter, scorch/ichor decals,
  gore setting, and per-instance hit flash.
- Multi-light forward shader (32 lights), 25 static arena lights, emissive
  lamp fixtures/materials, zone textures, fog, procedural sky, skyline towers,
  and persisted options screen (volumes/gore/sensitivity).
- Skinned Yorp animation and legacy clips wired into arena runtime.
- HDR RGBA16F scene target, ACES tone mapping, exposure, FXAA-style composite,
  half-resolution bloom, and live exposure/bloom/FXAA options.
- Three-cascade directional sun shadow maps (2048²/1024²/512², static +
  skinned casters, 3×3 PCF, split blending) with actor blob-shadow fallback,
  and half-resolution depth-based SSAO with a 3×3 Gaussian blur pass; all
  toggleable in Options.
- Mouse capture no longer uses global cursor hiding; SIGINT/SIGTERM/SIGHUP/
  SIGQUIT release the cursor cleanly.
- Filesystem level library (`source/levels/data/*.json` with embedded fallback)
  and menu Level Selection/Editor dialog with create/duplicate/rename/delete.
- Extended v3 gameplay entities (co-op slot spawns, checkpoints, exits,
  sublevel doors, linked transport doors) with shared registry validation and
  session runtime triggers/transitions.
- First-person noclip grid editor: mouse-wheel placement distance, 3D grid
  snapping, projected entity markers/trigger volumes, property modal, clone,
  delete, undo/redo, canonical save, and `P` playtest.
- LAN game start transfers the host's level JSON document to clients.

Pending:

- Per-cascade shadow caster culling and GPU profiling; optional PCSS/contact
  hardening.
- Real two-machine LAN verification, join-in-progress/reconnect, and optional
  host lag compensation for hitscan.
- PatPat support (assets remain unused).
- Real-hardware audio listening/tuning pass and final HUD art.
- Animation blending and exact hand-bone gun attachment.
- Alpha-test and cubemap skybox pipelines; overlay/UI/fog/post already exist.
- Level 2/5/map entity placement, exits, and full gameplay loop.
- In-editor geometry/brush authoring, LAN transition replication, manual editor
  UI QA pass, and automated renderer screenshot tests.
