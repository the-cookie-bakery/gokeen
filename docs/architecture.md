# GoKeen Architecture

## Overview

GoKeen is split into a reusable engine, a typed gameplay/entity layer, editable
content data, and offline conversion tools. The current executable uses the SDL2
and Vulkan packages directly; extracting backend-neutral interfaces is planned.

```text
cmd/gokeen
    |
    +-- engine/platforms/sdl2       window, events, surface
    +-- engine/renderers/vulkan     rendering backend
    +-- gameplay                    player/enemy/pickup/trigger rules
    +-- entities                    typed ECS (scaffolding, not runtime yet)
    +-- levels                      JSON levels
    +-- assets                      embedded runtime pack
```

## Implementation Status

The architecture below describes both the current implementation and intended
structure. This table is the quick reference for what actually exists.

| Subsystem | Current state |
|---|---|
| Mathematics | Implemented |
| Fixed-step clock | Implemented, not yet driving the runtime loop |
| Typed ECS | Implemented and tested; not yet used by the main gameplay loop |
| Asset pack/store/embed | Implemented |
| B3D/3DS/`.dat` parsing | Implemented; `.dat` semantics partial |
| Static glTF export | Implemented |
| Skinned glTF export | Not implemented |
| Level JSON/validation | Implemented (v3 extended in place; rules.runtime required) |
| Level library/filesystem save-load | Implemented: `levels/data/*.json`, atomic save, embedded fallback |
| Asset styles/groups | Implemented: `common` shared asset set, `arena` style set, and `keen1` backported style set, manifest v2 with style/category/group, namespaced asset IDs, pack style registry and fallback chain; see `assets.md` |
| Entity registry | Implemented for built-in gameplay entities; shared by loader/session/levelcheck/editor |
| Level selection and editor | Implemented: menu level dialog, first-person grid entity editor, playtest toggle |
| SDL2 window/events | Implemented |
| SDL2 gamepad/audio | Not implemented |
| Vulkan static mesh rendering | Implemented |
| Vulkan skinned rendering | Implemented |
| Vulkan UI/2D rendering | Implemented (alpha-blended quads, bitmap font atlas) |
| Vulkan sprite/skybox rendering | Not implemented |
| Blinn-Phong + lightmap | Implemented |
| HDR/post/shadows | Implemented: RGBA16F HDR, ACES/FXAA/bloom, 3-cascade sun shadows, half-res SSAO + blur, actor blob fallback |
| BVH/raycast/capsule | Implemented; capsule-vs-capsule separation and grid navigation added for sessions; step-up tuning partial |
| Session simulation | Implemented: N human slots, teams, Yorp/Garg bots, hit-scan, respawn, score |
| Practice arena | Implemented: first-party brush compiler, embedded level, first-person solo runtime |
| LAN multiplayer | Implemented listen-server host + clients: discovery, TCP lobby, UDP input/snapshots; no prediction/interpolation yet |
| UI pipeline and menus | Implemented: 2D alpha UI, bitmap font, main/host/join/lobby/options/pause/HUD |
| Audio | Implemented: SDL queued device, procedural 35-clip pack, spatial software mixer |
| Combat FX | Implemented: additive/alpha FX pipelines, particles, beams, blood, decals, per-instance flash |
| Lighting/environment | Implemented: 32-light forward pass, emissive materials, point/spot lights, fog, procedural sky, zone textures |
| HDR/bloom/post | Implemented: RGBA16F scene target, ACES composite, exposure, FXAA-style edge smoothing, half-res bloom |
| Shadows/SSAO | Implemented: 2048²/1024²/512² 3-cascade sun shadows with PCF + blend, actor blob fallback, half-res depth SSAO + 3×3 blur |
| Mouse/cursor lifecycle | Relative mode only (no SDL_ShowCursor(DISABLE)); release on ESC/quit/window close/SIGINT/SIGTERM/SIGHUP/SIGQUIT |
| Text input bridge | Implemented (SDL_TEXTINPUT via `EventText`) |
| Player controller (legacy) | Implemented |
| Pogo | Implemented; governed by explicit per-level rule |
| Laser + ammo (legacy) | Implemented (moving projectiles); arena uses session hit-scan rifle |
| Yorp actor/stun (legacy) | Legacy path uses static model; arena/session uses skinned `yorp_skinned` with legacy clips |
| Keen skinned animation | Implemented: walk/jump/shoot/pogo/die clips |
| Cursor lifecycle | Implemented: release on exit/signals |
| Pickups/score/key/health | Implemented for a subset of items |
| Exit/level transition | Implemented for Level 1 -> Level 2 |
| HUD | Window-title debug HUD only |
| Audio | Not implemented |
| Asset viewer/editor | Level fly viewer only; no dedicated editor |

## Directory Layout

```text
source/
  cmd/
    gokeen/                  runnable game
    gokeen-assetconv/        legacy -> glTF/JSON/pack
    gokeen-assetcheck/       pack/glTF/level verification
    gokeen-levelcheck/       level JSON verification
  engine/
    animations/              skeleton/clip sampling
    core/                    wall clock + fixed-step clock
    mathematics/             vectors, matrices, quaternions, rays, AABB
    physics/                 BVH, raycasts, capsule contact/movement
    platforms/sdl2/          cgo window/event/surface/title bridge
    renderers/vulkan/        cgo Vulkan renderer
  entities/
    components/              typed component structs
    ids.go, store.go, world.go
  gameplay/
    cameras/                 third-person camera
    enemies/                 Yorp actor and stun state
    pickups/                 item effects and player inventory updates
    players/                 player controller and state
    triggers/                trigger volume helper
  levels/
    data/                    embedded level JSON
    format/loader/registry/validation/backport manifest
  assets/
    common/                  shared asset set (style id `shared`)
    arena/                   first style asset set (style id `arena`)
    keen1/                   backported Keen 1 style asset set (style id `keen1`)
    pack/                    generated embedded `.gkp`
  shaders/                   GLSL + embedded SPIR-V
  tools/legacy/
    b3d/ threeds/ leveldat/ textures/ gltf/ verify/ importer/
```

Planned packages that do not exist yet are intentionally omitted here.

## Runtime Types

### Mathematics

All engine code uses a single coordinate convention:

- Right-handed.
- Y up.
- `-Z` forward.
- Meters as world units.
- Matrices are column-major for Vulkan.

The legacy importer converts Blitz3D/Direct3D-style coordinates and triangle
winding before writing glTF. The conversion is centralised in
`tools/legacy` and covered by bounds/winding tests.

Core types:

- `Vec2`, `Vec3`, `Vec4`.
- `Quat`.
- `Mat4`.
- `AABB`.
- `Ray`.
- `Transform`.

### Entity Component System

`source/entities` is a small generational ECS:

- `EntityID` is a generational handle, not a raw index.
- Components are plain Go structs.
- Each component type has a typed store.
- Queries iterate the smallest alive store and check the others.
- Entity destruction removes components without reusing stale IDs.

The ECS is implemented and tested. It is not yet the runtime gameplay store;
current systems use plain controller structs in `gameplay/`. Migrating the
runtime to ECS-backed entities is planned.

Gameplay-specific component definitions live under `source/entities/components`.

### Assets

See `docs/assets.md` for the full asset structure and conventions. In brief:

- `source/assets/common/` is the shared asset set backing style id `shared`;
  assets there are available to all level styles through style fallback.
- `source/assets/arena/` is the first complete style asset set, with style id
  `arena` and `fallback_style: "shared"`.
- `source/assets/keen1/` is the backported Keen 1 style asset set, with style
  id `keen1`, label `"Keen 1: Marooned on Mars"`, and fallback `shared`.
- Each asset set has `style.json` and manifest v2 `assets.json` at its root and
  uses `<asset-set>/<category>/<asset-name>/<asset-name>.{gltf,bin}` plus
  `textures/<asset-name><N>.png` (numbered from `1`).
- Categories include `blocks`, `items`, `props`, `enemies`, `characters`,
  `specials`, and `audio`; the arena style currently has split block assets
  (`floor`, `high`, `ramp`, `wall`, `cover`, `tunnel`, `overlook`, `spawn`,
  `border`) and prop assets (`light-alien`, `light-cool`, `skyline`). Keen1
  contains the backported Level 1 block models, material-split level geometry,
  and `specials/exit`.
- Canonical asset IDs are `<style>/<kind>/<category>/<name>`; source manifests
  list relative paths and never reference files outside `source/`.
- `TileMaterial` and `LightMaterial` resolve through the style fallback chain,
  and level JSON requires a `style` field.

Asset IDs are typed strings:

```go
type MeshID string
type TextureID string
type MaterialID string
type SkeletonID string
type ClipID string
type AudioClipID string
```

The runtime asset store exposes typed lookups. Missing IDs are errors, not
zero-value fallbacks.

The embedded pack is generated offline. Its header contains:

- Magic.
- Format version.
- Content hash.
- Section table.

Sections contain meshes, materials, textures, skeletons, clips, and audio clips.
Strings are stored inline in their sections. The reader validates offsets,
limits, hashes, and cross-references before exposing typed lookups.

### Levels

A level is a typed JSON document:

- Environment and lighting.
- Explicit gameplay rules: `rules.pogo_allowed` and `rules.runtime`
  (`session` or `legacy`), both required in every level; no implicit default.
- Geometry instances referencing mesh assets (editor v1 reuses existing
  geometry meshes as the base for new levels).
- `tiles`: grid building blocks (`floor`/`wall`/`ramp`/`cover`/`tunnel`/`high`)
  plus `light` tiles with min-corner grid positions and 90° ramp rotations.
  Light tiles carry a warm/cool/alien config and a `visible` flag: transparent
  lights emit point light only with no geometry/collision, visible lights also
  add an emissive visual-only 1x1x1 cube. Solid and light tiles may share a
  cell. `levels.BuildTileMeshes` compiles visual/collision meshes separately;
  `TileLightSources` feeds point lights into `UploadScene`.
- One global grid dimension `levels.GridSize = 1.0 m`. Validation rejects
  off-grid spawn/geometry/entity/tile/light/trigger positions, trigger volumes,
  and transport destinations; `gokeen-levelcheck` also verifies every vertex of
  referenced level geometry meshes. The arena generator and the legacy B3D
  importer (`SnapMeshToGrid`) both conform to the same grid.
- Spawn point.
- Entities with typed properties decoded through `levels.BuiltinRegistry()`:
  `keen_spawn` (slot 1–4), `yorp_spawn`, `garg_spawn`, `checkpoint`,
  `exit`/`level_exit`, `sublevel_door`, `transport_door`, plus legacy
  `pickup`/`yorp`. Door/checkpoint properties include a trigger volume
  (`size`/`radius`/`offset`); transport doors carry a `link` or explicit target
  position/rotation and cooldown.
- Triggers.
- Lights.
- Optional editor metadata.

`levels.Library` resolves editable files from `levels/data` (or
`-levels-dir`/`GOKEEN_LEVELS_DIR`) with embedded fallback, validates with the
shared registry, and writes canonical pretty JSON atomically. The menu level
dialog lists/creates/duplicates/renames/deletes levels and launches play or the
editor. New levels choose a style from the pack (Keen episodes sorted first) and
start as a blank grid template with a Keen spawn; duplicate copies the level
into the selected style. The editor palette is filtered through the level
style's fallback chain (`Pack.TileMaterial`/`HasLightType`). The first-person
editor uses a noclip fly camera, mouse-wheel placement distance, fixed 1 m cell
snapping, a highlighted hovered grid cell with colored/sized tile/entity ghost
preview, a sorted palette/selection sidebar
(entities plus building tiles; `Shift+wheel` cycles palette entries),
projected entity/trigger markers, tile/entity property editing, undo/redo,
saving, live scene re-upload when tiles change, and in-memory playtest through
the session runtime. The UI batch exposes projected triangle/quad primitives for
translucent tile and preview cube faces; `UploadScene` uploads generated tile
meshes alongside referenced geometry meshes.

The loader:

1. Strictly decodes known fields.
2. Rejects unknown runtime fields.
3. Resolves asset references.
4. Validates IDs, transforms, bounds, entity properties, and cross-entity door
   links (using the built-in registry).
5. Produces a runtime `Level` value.

The legacy third-person runtime still spawns `yorp`, `pickup`, and `exit`
through its existing switch in `cmd/gokeen`, while session levels and the
editor decode the same entities through `levels.BuiltinRegistry()`.

## Platform Layer

`engine/platforms/sdl2` currently contains a minimal cgo bridge:

- `SDL_Init` / `SDL_Quit`.
- Window creation with `SDL_WINDOW_VULKAN`.
- Vulkan instance extension enumeration.
- Vulkan surface creation.
- Event polling (quit, key, mouse move/button/wheel, resize).
- Relative mouse mode.
- Window title updates.

Planned but not implemented:

- Game controller discovery/events.
- Audio device creation and queued PCM output.

No Vulkan rendering is performed by SDL. SDL only supplies the platform surface.

The platform package exposes engine-owned structs and enums. SDL handles do not
leak into the rest of the engine.

## Renderer

There is currently no backend-neutral renderer interface package. `cmd/gokeen`
uses `engine/renderers/vulkan` directly. Introducing a renderer interface is
planned before adding another backend.

`engine/renderers/vulkan` currently implements:

- Instance and physical/logical device selection.
- Swapchain and depth target.
- Frame synchronization (one frame in flight).
- Buffers and textures (host-visible uploads).
- Per-material descriptor sets and per-instance bone buffers.
- Static and skinned mesh pipelines.
- Command buffers and resize/recreation.
- Basic resource destruction.

Planned but not implemented:

- Validation layers/debug messenger.
- Staging-buffer uploads and device-local vertex/index buffers.
- Alpha-test and cubemap skybox pipelines (an alpha-blended UI pipeline and
  procedural sky pass exist).
- Multi-frame-in-flight synchronization.
- Frustum culling, spatial batching, and per-cascade shadow caster culling.

### Pipelines

Current:

- Opaque static mesh with depth testing.
- Skinned opaque mesh with a 64-bone palette.

Planned:

- Alpha-test mesh.
- Alpha-blend mesh.
- Additive sprite/effect.
- Skybox.
- UI.

### Shading

The current shader is per-pixel Blinn-Phong:

```text
ambient * lightmap
+ diffuse(N,L) * lightColor * lightmap
+ BlinnPhong(N,H,shininess) * lightColor * lightmap
```

The renderer draws directly into the sRGB swapchain. There is no HDR target,
tone mapping, or gamma composite pass yet. Textures are sampled as sRGB.

### Material Layers

The importer converts legacy brush layers into a runtime material:

- Base colour and alpha.
- Layer 0..N textures.
- Per-layer UV set.
- Per-layer blend mode.
- Alpha mode.
- Double-sided flag.
- Emissive.
- Lightmap reference.

The runtime currently supports a base texture plus a lightmap/multiply layer.
Additional layers are preserved in the asset data but are not yet rendered.
Missing textures use a generated checker fallback.

## Animation

The animation package provides:

- `Skeleton`: ordered bones with parent indices and inverse bind matrices.
- `Clip`: per-bone position, scale, and rotation tracks.
- `Sampler`: linear position/scale and slerp rotation.
- `Pose`: current local and world bone transforms.

Sampling is implemented and tested. The importer emits the Keen skeleton and
walk/jump/shoot clips into the pack, and the Vulkan renderer has a skinned
pipeline with a per-instance bone palette. Clip switching in the runtime is a
small state selection with no blending or cross-fade yet.

`KeenPogo.3ds` is imported as a second skinned mesh on the same labelled Keen
skeleton. Its vertices are weighted rigidly by material: helmet/face/skin to
`Head`, hands to `HandL`/`HandR`, the watch to `WristR`, shoes to the foot
bones, jeans/shirt/white to the body chain, and the pogo stick itself to a
root-child `Pogo` bone. The pogo mesh keeps the authored pogo pose at bind; an
empty bind-pose clip keeps the feet planted while the hands remain on the
handle.
Yorp uses the same generic skinned B3D importer: `YorpWalk.b3d` is the base
with `skel_yorp` (13 nodes), and `YorpWalk`/`YorpThink`/`YorpThink2`/
`YorpConk`/`YorpDie` become clips `walk`/`think`/`think2`/`conk`/`die`. The
arena runtime selects `walk` while moving, `think` when idle, `conk` on hit
flash, and `die` while dead. The static `yorp` mesh remains for the legacy
level path.

`KeenDie.b3d` is a squashed head+feet death shell with a `ROOT`+`joint1..5`
rig. Its joint rotation deltas are retargeted onto the labelled skeleton:
`joint1` to `PelvisC`, `joint2` to `AnkleR`, `joint3` to `FootR`, `joint4` to
`AnkleL`, and `joint5` to `FootL`. The death clip adds a Y scale of about 0.30
on `ShoulderC` and an inverse Y scale on `Head`, so the body squeezes together
while the helmet/head keeps its original size. The runtime lowers the model by
the resulting foot lift to keep the feet grounded, plays the retargeted `die`
clip once, and holds the final pose for the death timer. The legacy
`player_keen_dead` mesh and skeleton remain in the pack for reference/verification.

## Physics

Collision geometry is converted to a triangle soup and a BVH at runtime from
the imported collision mesh. Physics currently provides:

- `Raycast`.
- `OverlapSphere`.
- Capsule contact generation.
- Conservative substepped capsule movement with depenetration.
- Downward ground query in the player/enemy controllers.

Current player controller:

- Gravity.
- Ground detection.
- Air control.
- Jump and pogo bounce.
- Fall respawn.

Not yet tuned/implemented:

- Step-up.
- Slope limit.
- Ground snap/interpolation.
- Moving platforms.
- Camera spring-arm collision.

The fixed-step clock exists and is tested, but the main loop currently uses a
variable per-frame delta. Migrating gameplay to the fixed tick is pending.

## Gameplay

The current runtime lives in `cmd/gokeen`. Each level is loaded and played in a
session loop:

1. Load embedded level JSON and validate assets.
2. Upload static geometry and materials to Vulkan.
3. Build a runtime collision BVH from the collision mesh.
4. Spawn the player, Yorps, pickups, exits, and laser effect instance.
5. Poll input and update the player/enemies/pickups.
6. Resolve exit triggers and transition to the next level.

The typed ECS and fixed-step clock exist as tested scaffolding but are not yet
wired into this loop. There is no scene manager yet.

The Practice Arena uses a separate headless module, `gameplay/session`:

- `Session` owns a fixed-step list of actors, stable actor IDs, N human player
  slots, bot actors, team scores, events, and explicit level rules.
- Humans and bots submit the same `Command` shape (`Forward`, `Strafe`, `Yaw`,
  `Pitch`, `Jump`, `Fire`, `Reload`). This is the intended boundary for future
  LAN input and server snapshots.
- `WorldFromLevel` combines all geometry collision meshes with transforms.
- Actor movement uses the existing capsule solver; dynamic separation resolves
  horizontal actor capsules with mass weighting, then `ResolveCapsule`
  re-projects moved actors out of static geometry.
- Hit-scan rays test the static world first, then per-actor body capsules and
  head spheres. Damage, kill events, team score, and respawn timers are
  server-owned state.
- Level triggers in the session handle per-player checkpoints (saving respawn
  position/yaw/health/magazine), transport-door teleports with edge detection
  and cooldown, level/sublevel exit transitions with optional entry spawn IDs,
  and per-slot co-op spawn markers.
- Yorp and Garg bots use collision-derived navigation grids built per profile.
  Grid nodes are sampled every metre, filtered by capsule clearance, linked by
  ramp-sized height steps, and searched with A*.
- Garg charges are a state machine (`windup -> dashing -> recover`) with a
  locked direction, one impact per dash, and line-of-sight gating.
- `cmd/gokeen/arena.go` is the first-person presentation/client of this
  session. It does not mutate simulation state.

The first-party arena is generated by `tools/content/arena` from sorted convex
box/ramp brushes and emitted into the runtime pack and `levels/data/arena.json`.
The layout is symmetric about both X and Z and includes zone material
submeshes, spawn markers, and side/central tunnels.

### UI and menus

`engine/ui` is an immediate-mode 2D batch with filled rectangles, outlines,
lines, text, and a procedural 5x7 bitmap font atlas. `engine/renderers/vulkan`
exposes it through a depth-disabled, alpha-blended pipeline (`shaders/ui.*`),
a dedicated descriptor set, and a host-mapped vertex buffer updated once per
frame after the previous frame fence. UI vertices are supplied in pixel
coordinates with a top-left origin and converted to NDC using the renderer
extent.

`cmd/gokeen/menu.go` runs a screen state machine (main, host setup, join,
lobby, options, levels, level form) and launches solo, host, client, or editor
loops. The levels screen manages filesystem level JSON; the host setup includes
a validated level ID field. `cmd/gokeen/arena.go`
and `arena_client.go` draw the HUD and pause overlay through the same batch.
SDL text input is bridged through `EventText`, and menu fields edit the active
value with Tab/click/typing/Backspace.

### LAN networking

`gameplay/netplay` is built on the session command/event/snapshot boundary:

- Discovery is UDP broadcast plus loopback on port 27114, one JSON beacon per
  second. `Discover` listens briefly, collapses duplicate broadcast/loopback
  entries, and returns joinable `ip:port` addresses. Direct address entry is
  always available.
- The TCP control channel is newline-delimited JSON. Clients send `hello`;
  hosts reply `welcome` with a network slot and secret UDP token, then push
  `lobby` updates. The server rejects a mismatched protocol version, a full
  lobby, or a lobby that has already started.
- Gameplay uses same-port UDP. Client inputs are fixed 32-byte datagrams with
  a token, sequence number, four float axes, and action flags. The host maps
  token to network slot and session index, records the source UDP endpoint,
  and applies the latest command per tick through `ApplyRemoteInputs`.
- Snapshots are compact binary datagrams containing tick/time, team scores,
  winner, per-actor presentation state, the newest acknowledged input
  sequence, and recent gameplay events. The host sends one roughly every two
  120 Hz ticks (60 Hz) to learned endpoints; client tokens prevent stale or
  misdirected packets from being accepted.
- On game start the host sends a `start_level` TCP control message carrying the
  complete level JSON document; clients validate/load it so custom local level
  files stay identical across peers.
- Hosts run the authoritative session and render their own local Keen in
  first person; remote/host Keens are skinned world actors on the other peers.
- Client input is sent once per 120 Hz prediction tick with a monotonically
  increasing sequence number. The local Keen uses `session.Predictor`, which
  calls the same movement kernel as the authoritative session, then keeps a
  pending input list. On each new snapshot it resets to the authoritative
  actor state, drops inputs `<= ackSeq`, replays the rest, and smooths small
  corrections with a decaying visual offset. Hitscan firing and damage remain
  host-authoritative.
- Clients keep an eight-snapshot history and render remote actors about 50 ms
  behind the newest snapshot, interpolating position, velocity, and yaw
  between the bracketing snapshots while avoiding teleport interpolation
  across respawns. The local player's actor copy always comes from prediction
  plus the newest authoritative HUD/combat fields.
- Gameplay events are appended to snapshot datagrams (capped at the most
  recent 12) and consumed once by the client runtime to drive tracers, hit
  markers, reload/charge messages, and respawn resets.
- `Host.ApplyRemoteInputs` zeroes commands for disconnected clients so a lost
  connection cannot leave a held movement/fire input active forever.

Implemented game flow:

- Level 1 spawn, pogo/gun pickups, hand-held gun, moving projectile laser,
  Yorp stun, exit trigger.
- Skinned Keen walk/jump/shoot animation.
- Level 1 -> Level 2 transition.
- Persistent health, ammo, score, lives, key, and pogo state across levels.
- Debug window-title HUD.

Pending game flow:

- Title/options/controls/pause/game-over states.
- HUD/stats art.
- Yorp animation, death, and impact effects.
- Animation blending and death clip wiring.
- Level 2/5/map entity placement and exits.
- Garg/PatPat.
- Audio events.
## Audio

Not implemented yet. SDL audio is initialised, but no audio device, mixer, or
PCM queue exists. The intended design remains: Go-generated procedural SFX and
pack-loaded WAV clips mixed by Go and queued through SDL.

## Offline Tools

### gokeen-assetconv

Regenerates editable glTF/PNG/WAV/JSON sources and the deterministic runtime
pack from the existing source pack plus procedural arena/audio content. It
writes per-asset-set manifests and source files under `source/assets/common/`
and `source/assets/arena/`. It never edits existing level JSON without
`--force`.

### gokeen-assetcheck

Verifies structural integrity:

- Pack validation and round-trip.
- Source manifest paths and asset ID references.
- Per-asset glTF texture naming (`textures/<asset-name><N>.png`) and
  unexpected texture files.
- glTF index bounds, buffers, vertex/triangle counts, bounds, UV sets, and
  material/texture references.
- Level JSON validation against the pack and built-in entity registry.

### gokeen-levelcheck

Validates level JSON against the asset manifest. Entity-type validation is
currently limited because the runtime does not yet use the registry for all
spawns.

### gokeen-assetview

Not implemented as a separate tool. `gokeen -level <id> -fly` currently serves as
a basic fly-camera level viewer. A dedicated model/animation viewer and future
editor viewport remain planned.

## Testing

- Unit tests live next to packages.
- Testdata is small and checked in.
- Legacy parser tests use both synthetic chunks and selected real assets.
- Import verification uses structural invariants rather than pixel-perfect
  comparisons.
- Renderer verification is currently manual (SDL window + screenshot); there
  is no automated Vulkan pixel/smoke test yet.
- Every implementation pass ends with `gofmt`, `go vet`, and `go test ./...`.

## Error Handling

- Parsers validate chunk lengths and offsets before reading.
- Asset loaders return contextual errors with the asset ID and section.
- Level validation reports all errors, not just the first one.
- Runtime asset lookup failures are fatal during level load.
- Unsupported legacy features are reported during conversion rather than ignored.
