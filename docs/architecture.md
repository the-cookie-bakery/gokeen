# GoKeen Architecture

## Overview

GoKeen is organized as a reusable engine layer, a headless authoritative
session simulation, typed level/content data, Vulkan/SDL2 presentation in
`cmd/gokeen`, and offline conversion/validation tools.

```text
cmd/gokeen
  ├─ menu/settings/editor/legacy runtime
  ├─ first-person arena host runtime       (gameplay/session)
  ├─ first-person arena LAN client runtime (gameplay/netplay + Predictor)
  ├─ Vulkan renderer + recursive portals   (engine/renderers/vulkan)
  ├─ SDL2 window/input/audio               (engine/platforms/sdl2)
  ├─ procedural/session FX + audio         (engine/fx, engine/audio)
  └─ embedded/source assets + levels       (assets, levels)

gameplay/session
  ├─ actors, movement, weapons, bots, navigation
  ├─ levels/entities/checkpoints/doors
  ├─ elevators, switches, key doors, pickups, hazards, poles
  ├─ portal-aware hitscan and teleport direction transforms
  └─ snapshots used by LAN replication and client prediction

engine/
  mathematics, core, physics, animations, audio, fx, ui,
  platforms/sdl2, renderers/vulkan

assets/ + levels/ + tools/
  asset store/pack/styles, level format/registry/library/validation,
  legacy B3D/3DS/level.dat conversion and generators
```

Windows/macOS builds, GPU/device portability, and renderer backend abstraction
are not implemented; the executable targets Linux with cgo, SDL2, and Vulkan.

## Engine Packages

### `engine/mathematics`

- Right-handed, Y-up, `-Z` forward, metres.
- `Vec2`, `Vec3`, `Vec4`, `Quat`, `Mat4`, `AABB`, `Ray`, `Transform`.
- Column-major Vulkan matrices, `LookAtRH`, `PerspectiveRH`, `OrthographicRH`.
- Yaw convention: forward = `(sin(yaw), 0, -cos(yaw))`; right = forward × up.

### `engine/core`

- Wall clock and fixed-step clock. The first-person loops accumulate frame time
  and step the session at 120 Hz.

### `engine/physics`

- Triangle soup + BVH.
- `Raycast`, `OverlapSphere`, capsule/triangle contacts, conservative substepped
  `MoveCapsule`, iterative `ResolveCapsule`.
- The static world is built from level geometry/visible tiles by
  `session.WorldFromLevel`; moving elevators and actors use dynamic separation
  and session-level resolution.

### `engine/platforms/sdl2`

- Window/surface creation and Vulkan extensions.
- Keyboard/mouse/wheel/resize events, relative mouse mode, text input events.
- Queued 48 kHz signed 16-bit stereo PCM audio device; failure disables sound
  gracefully.
- Window title and cursor release/re-center handling.

### `engine/renderers/vulkan`

See `rendering.md`. The renderer is a direct cgo Vulkan implementation with
static/skinned pipelines, HDR scene/post passes, bloom, FXAA, cascaded shadows,
SSAO, sky, FX/blood/UI pipelines, and recursive portal-view targets. It exposes
imperative methods used by `cmd/gokeen` rather than a backend-neutral renderer
interface.

### `engine/animations`

- Skeleton/clip types and sampling.
- Pose blending/cross-fades.
- `LocomotionRig`: distance-driven procedural feet/knees/ankles IK, body bob,
  lean, arm balance, jump phases, and secondary eye/head motion for Keen, Yorp,
  and Garg.

### `engine/fx`

- CPU particle/decal/beam/light/decal system with a generated sprite atlas.
- Separate blood/stain system with its own lit decal atlas/pipeline.
- FX are built into view-specific vertex streams for the main camera and each
  portal destination view.

### `engine/audio`

- Software spatial mixer over SDL queued PCM.
- Master/SFX/UI/ambience buses, voice limits and coalescing, attenuation,
  stereo panning, pitch variation, soft clipping.
- Clip playback is primarily driven by session events.

### `engine/ui`

- Immediate-mode 2D batch: filled rectangles, outlines, lines, quads, text.
- Procedural 5×7 bitmap font atlas.
- Pixel-space top-left coordinates converted to Vulkan NDC by the renderer.

### `entities`

- Typed generational ECS scaffolding with stores and queries.
- The active gameplay runtime uses `gameplay/session` and plain controller
  structs, not the ECS, for simulation state.

## Assets

`assets` owns typed IDs, pack reading/writing, manifests, style fallback
chains, store lookups, and validation. Source assets live under
`source/assets/{common,arena,keen1}`; the embedded runtime pack is
`source/assets/pack/gokeen.gkp`. See `assets.md` for conventions.

## Levels

A level is a strict JSON document (`format_version: 3`) containing:

- style, metadata, environment, explicit `rules` (`pogo_allowed`, `runtime`).
- geometry instances referencing meshes.
- grid `tiles` (solid, hazard, platform, pole, light variants).
- spawn, entities, lights, and triggers.

`levels.BuiltinRegistry()` defines entity types and typed properties shared by
the loader, levelcheck, editor, and session. `levels.Library` resolves disk
files in `levels/data` with embedded fallback and supports create/duplicate/
rename/delete/save for the menu and editor. Validation enforces the 1 m global
grid, known fields, finite transforms, asset references, entity links, and
portal exit requirements.

`gokeen-levelcheck` validates both backport-manifest levels and every JSON file
in the level directory.

## Session Simulation

`gameplay/session` is the authoritative fixed-step simulation used by solo
mode, editor playtest, LAN hosts, and (for prediction) LAN clients.

- `Session` owns actors, commands, teams, score, events, doors, checkpoints,
  switches, key doors, elevators, pickups, hazards, and poles.
- Actors use profiles for collision dimensions, speed, acceleration, air
  control, jump speed, gravity, drag/friction, health, and model hints.
- Commands carry movement axes, yaw/pitch, jump, fire, reload, and pole climb.
- Movement uses the shared capsule kernel plus dynamic elevator support,
  carrying, inherited momentum, and elevator box collision.
- Hitscan shots trace world geometry, enemy capsules/heads, and portal
  apertures; portal shots continue with transformed direction and offset.
- Elevators are route state machines with support velocity and rider transfer.
- Portals use aperture-plane entry, per-door exit gateways, and directional
  portal transforms shared with rendering.
- Bots use collision-derived navigation grids and A* for Yorp/Garg movement,
  with Garg charge states and melee/ranged rules.
- Events carry simulation results for FX, audio, UI, and LAN replication.
- `Snapshot()` returns actors, scores, events, and elevator presentation state.
- `Predictor` runs the same movement kernel for a client's local actor,
  including replicated elevator positions/velocities and inherited momentum.

## Application Runtime (`cmd/gokeen`)

`cmd/gokeen` starts either the menu or a direct level/editor/debug mode.

### Menu and application shell

- Main menu: Solo, Levels/Editor, Host LAN, Join LAN, Options, Quit.
- Level dialog: list/play/edit/new style template/duplicate/rename/delete.
- Host setup, LAN discovery/join, lobby, start game.
- Options: audio buses, gore, mouse sensitivity, exposure, bloom, FXAA, sun
  shadows, SSAO; persisted under the user config directory.
- Mouse capture/cursor release lifecycle and signal handling.

### First-person runtime

- Builds static collision from geometry/tiles via `session.WorldFromLevel`.
- Renders level geometry, skinned actors, local portal-only Keen body/gun,
  elevators, portal frames/surfaces, FX, blood, UI/HUD, and viewmodel.
- Uses fixed 120 Hz session ticks.
- Registers door portal links with the renderer each frame; the renderer builds
  the recursive portal view graph and per-view FX streams.
- Processes session events for hits, teleports, elevation/portal visuals, FX,
  audio, HUD feedback, and level transitions.

### LAN client runtime

- Loads the host-provided level JSON document, builds the same collision world
  and static mechanics definitions.
- Predicts local movement with `session.Predictor`, reconciles with snapshots,
  replays unacknowledged inputs, and smooths small corrections.
- Interpolates remote actors with a short snapshot history and renders portal
  views/mechanics from replicated state.
- Handles replicated events for tracers, beams, hit markers, audio/FX, teleport
  facing/camera reset, respawn, and match state.

### Editor

- First-person noclip grid editor with entity/tile palette and ghost preview.
- Entity property modal covers all built-in entity types, including portal
  links/exit gateways and elevator waypoint lists/activation/mode.
- World-projected trigger volumes, entity markers, elevator path lines, and
  portal exit/target guides.
- Undo/redo, save to `levels/data`, live scene updates, in-memory playtest.
- Grid size is fixed at 1 m.

### Legacy third-person path

`level1` and related imported levels can still run through the legacy
controllers in `gameplay/players`, `gameplay/enemies`, `gameplay/pickups`,
`gameplay/weapons`, `gameplay/triggers`, and `gameplay/cameras`:

- third-person skinned Keen, pogo, moving projectile laser, Yorp stun,
  pickups, death/respawn, exit transitions, and persistent state across levels.
- This path does not use the session entity mechanics or portal/elevator
  rendering.

## LAN Multiplayer

`gameplay/netplay` provides a listen-server LAN implementation:

- UDP discovery beacons + deduplication and TCP lobby/control channel.
- Host-authoritative fixed-step session.
- UDP input packets (token, sequence, axes, action flags including climb).
- Compact snapshots with actors, momentum/shared state, scores, winner,
  elevator views, acknowledged input sequence, and recent events.
- Events include shots, shot-beam continuation segments, teleports (with
  arrival point/direction), hits, kills, pickups, doors, switches, hazards,
  charge, voice, respawn, and match results.
- Client prediction/reconciliation, remote-actor interpolation, event-driven
  FX/audio.
- Host sends the level JSON document at game start. No join-in-progress,
  reconnect, host migration, or dedicated-server mode.

## Offline Tools

- `cmd/gokeen-assetconv`: rebuilds procedural sources/arena/audio, exports glTF
  sources, writes manifests/levels, and generates the deterministic pack.
- `cmd/gokeen-assetcheck`: validates pack round-trip, manifests, paths, glTF
  buffers/geometry/textures, audio, and level references.
- `cmd/gokeen-levelcheck`: validates manifest levels and all level JSONs in the
  selected level directory.
- `tools/legacy`: B3D/3DS/level.dat/texture importers, glTF export, coordinate
  conversion, and verification.
- `tools/content/arena`: first-party arena brush compiler.
- `tools/content/sfx`: deterministic procedural sound synthesis.

## Testing and Constraints

- Unit/integration tests live beside packages and cover math, physics,
  assets, level validation, session mechanics, portal movement/shooting,
  prediction, netplay protocol/round-trip, UI batches, FX, animations, audio,
  and generators.
- Renderer behavior and visual portal/editor flows are verified by smoke runs
  and manual inspection; there is no automated pixel-comparison test.
- The legacy runtime is Linux/cgo/SDL2/Vulkan only.
- Portal views omit main-view sun shadow cascades; portal rendering is bounded
  by 12 view targets and submitted children-first with explicit synchronization.
- The legacy `.dat` format and legacy asset path remain partially decoded; the
  session runtime is the primary gameplay path for new content.
