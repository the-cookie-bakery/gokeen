# GoKeen Architecture

## Overview

GoKeen is split into a reusable engine framework, a game layer, thin
application entry points, and an offline toolchain module.

```text
source/cmds/gokeen          thin game launcher
source/cmds/gokeen-editor   reusable level editor launcher

source/engine/              framework/library layer
  ecs/                      generational ECS world, typed stores, queries, commands
  scene/                    world definitions, prefab registry, stable source IDs
  physics/                  static BVH + bodies/triggers/queries/character mover
  script/                   deterministic script modules, actions, conditions, commands
  camera/                   camera state, projections, timed transitions
  runtime/                  fixed-step update loop, render loop, scene lifecycle
  render/                   backend-neutral resources/scene contracts
  renderers/vulkan/         Vulkan implementation of engine/render
  platforms/sdl2/ audio/ animations/ fx/ ui/ mathematics/ core/

source/game/                game layer
  components/               reusable gameplay ECS components
  world/                    level prefabs + ECS/physics world builder
  modes/                    arena/coop/campaign descriptors and rules
  scripting/                game script actions/conditions (entity/camera/events)
  camera/                   first-person/third-person rigs and camera controller
  presentation/             asset/level adapters, HUD, and viewmodel state
  settings/                 persisted user preferences
  session/                  authoritative fixed-step simulation facade over ECS
  netplay/                  LAN host/client protocol and snapshots
  editor/                   level editing model/palette/overlays + runtime scene
  shell/                    game shell: menu, arena host/client, settings, audio/FX/UI
  harness/                  owned world overlay, safety validation, queries, path planning, adapters and test driver

source/harness/             model-neutral tool policy, revisions, transactions, audit

source/content packages     assets/ (pack/store/styles), levels/ (JSON schema/library)
source/levels/data/         editable level JSON
assets/                     raw editable Blender sources (currently enemies; migration ongoing)
toolchain/                  separate Go module: assetconv/assetimport/assetcheck/levelcheck + internal

```

Dependency rules:

- `source/engine/**` imports only `source/engine/**` and the standard library.
- `source/game/**` imports engine and content packages, never `cmds/**`.
- Reusable `game/presentation/**`, `game/scenes/**`, and `game/editor` packages do not import `game/shell` or app globals; they depend on their small Host interfaces instead.
- `source/cmds/**` only parse flags and assemble game/shell entry points.
- Runtime code never imports `toolchain/**`.

## Engine packages

### `engine/ecs`

- Generational `EntityID` handles with deterministic allocation/reuse.
- Typed component stores (`Store[T]`), `Each1`/`Each2`/`Each3` queries.
- Deferred `CommandQueue` for safe mutation during iteration and scripting.
- `System`/`Scheduler` interfaces for deterministic fixed-step ordering.

### `engine/scene`

- `Placement`/`Definition` describe authored entity instances.
- `Prefab` spawns ECS entities; optional `Linker` resolves cross-entity IDs.
- `Builder` binds stable source IDs to entity handles and applies deferred commands.

### `engine/physics`

- Static triangle mesh + BVH with ray/overlap/capsule queries.
- `World` adds static/kinematic/dynamic/trigger bodies, layer masks, raycasts,
  body/trigger overlap, point trigger queries, dynamic-body separation, and
  capsule move/depenetration. ECS worlds can also hold typed singleton
  resources (`SetResource` / `Resource[T]`).
- `Space` is the common collision query interface.

### `engine/script`

- JSON script modules with events, conditions, and named actions.
- Actions receive a sandboxed `Context` (world queries, deferred queue, resolve,
  emit event, camera request, time) and never mutate raw state directly.
- `Component` attaches a module to an entity; `System` runs tick handlers.
- Script state is serializable; initial implementation is declarative rules with
  an extension point for a future embedded VM.

### `engine/camera`

- Perspective/orthographic projections, pose interpolation, and timed
  cut/blend transitions with easing.
- `Rig` interface implemented by game camera rigs.

### `engine/runtime`

- `Runtime` owns the fixed-step update loop and variable-rate render loop.
- `Scene` exposes separate `Step(dt)` and `Render(alpha, frameTime)` phases.
- `Driver` abstracts platform polling/presentation/pacing; scene switches happen
  at safe frame boundaries; `Stop()` enables clean shutdown.
- The editor, main menu scene, arena host/solo scene, arena LAN client, and live playtest all run on this loop through `game/scenes/*` and small Host interfaces.

### `engine/render` and `engine/renderers/vulkan`

- `render.Mesh/Material/Texture/Scene/Resources` are backend-neutral contracts.
- Vulkan imports `engine/render` only; it no longer imports asset-pack or level
  packages. `game/presentation` adapts content assets and level data.

### Other engine packages

- `mathematics`: right-handed Y-up `-Z` forward maths.
- `animations`: skeletons, clips, blending, locomotion rig.
- `audio`: engine-neutral PCM clip IDs and software spatial mixer.
- `fx`, `ui`: CPU FX/blood systems and immediate-mode 2D batch.
- `platforms/sdl2`: window/input/audio platform.

## Game layer

### World, prefabs, and ECS session

`game/world` builds static collision and an ECS world from a level:

- geometry instances and tiles become world entities,
- built-in level entity types spawn components (`SpawnPoint`, `TriggerVolume`,
  `GeometryRef`, `TileRef`, `EntityKind`, etc.),
- embedded level scripts are loaded into the script runtime and attached via
  `script.Component`,
- session actors are registered as ECS entities with `Transform`,
  `CharacterBody`, `Health`, a physics capsule body/collider, and their
  `*session.Actor` component,
- trigger volumes create physics trigger bodies, and elevators bind kinematic
  box bodies in the same `physics.World`.

`game/session` remains the authoritative fixed-step simulation facade over the
ECS world. Its tick is an `ecs.Scheduler` pipeline of explicit system types
(`TimersSystem`, `AmbientSystem`, `CommandSystem`, `ElevatorSystem`,
`MovementSystem`, `CombatSystem`, `TriggerSystem`, `ScriptSystem`,
`FinalizeSystem`); extra systems can be registered with `Session.AddSystem`.
Actors are owned by ECS `*Actor` components (no parallel actor slice), spawn
markers are ECS entities with `SpawnPoint` components, and derived navigation
grids plus bot spawn cursors are stored as ECS world resources. Doors, checkpoints,
pickups, key doors, switches, elevators, hazards, and poles are
component-backed entities (`components.*`) rather than parallel session slices;
portal, bot, weapon, prediction, and netplay APIs continue to use snapshot
views over those components. Movement, ground checks, navigation
line checks, hitscan, and elevator carry validation use a filtered
`physics.World` space containing static geometry and kinematic world bodies
while excluding actor bodies and triggers. Entity trigger volumes (checkpoints,
doors, switches, pickups, key doors, hazards, poles) are queried through
physics trigger bodies (`OverlapTriggersPoint` / `OverlapTriggers`) with portal
aperture crossing kept as gameplay geometry. Actor-vs-actor separation runs
through `physics.World.SeparateDynamicBodies` using actor capsule bodies and
then re-projects against static/kinematic geometry.

### Level modes

The editable test levels now include `arena_duel_test` (two-team arena duel
with bot spawn), `coop_test` (two-player shared objectives/checkpoint and
script), and `campaign_test` (single-player third-person default with a
scripted camera cutscene) in addition to `arena`, `portal_test`, and
`elevator_test`.

Mode-specific runtime behavior:
- Arena LAN lobbies support `coop` vs `pvp` team mode and auto-balancing (`T`
  and `B` in the lobby). Manual assignment is available through
  `Host.SetPlayerTeam`; PvP player teams replicate through lobby rosters and
  become Keen/Alien session teams.
- Arena levels can be driven by host/level spawn configuration or authored
  spawn markers according to the mode descriptor (`SpawnerFromMarkers`).
- `rules.friendly_fire` and `rules.spawn_protection` are optional level rules
  (with mode defaults) applied to hitscan/team damage and respawn protection.
- Co-op mode enables shared checkpoints (`SharedCheckpoints`) and shared
  objective components (`components.Objective`) with HUD objective tracking.
- Campaign mode enforces a single `keen_spawn`, tracks objectives/cutscenes,
  and persists carry-over health/ammo/score/lives/keys/objectives and
  level-local pogo ownership through
  `game/campaign.State` (`GOKEEN_CAMPAIGN_PATH` overrides the save path). The
  legacy third-person controller and `RuntimeLegacy` path have been retired.
- `levels.Level` supports optional `objectives` definitions (id, description,
  shared); script `objective_complete` marks components/events and completion
  state replicates to LAN clients.


`levels.Mode` supports:

- `arena`: multiplayer battles (TeamKeen vs TeamAlien human slots supported)
  and/or spawning alien entities; non-arena modes reject human TeamAlien slots.
- `coop`: multiplayer cooperative puzzle platforming.
- `campaign`: single-player platforming.

Mode descriptors in `game/modes` define player limits, hostile spawn support,
spawner/checkpoint behavior, and default view behavior. Levels without `mode`
infer arena. Mode validation is shared by session and editor. All levels run on
the `rules.runtime: "session"` runtime.

### Camera views

- Every mode supports first-person and third-person perspectives.
- Levels may declare `view.default`, `view.allowed`, and toggle metadata.
- `game/camera` implements `FirstPersonRig`, `ThirdPersonRig`, and a
  `Controller` supporting toggling, cuts, timed blends, scripted projection
  changes (perspective/orthographic/FOV), decaying camera shake, and
  third-person occlusion pull-in through a physics raycast space.
- Prediction mirrors the host's filtered physics layer mask and creates
  kinematic elevator bodies from replicated `ElevatorView` state.
- The `V` key toggles first/third person in arena host/solo and LAN client
  sessions. Scripts can request camera changes via `camera_set_mode` and
  `camera_project` actions; requests are routed through session to the camera
  controller.

### Scripting

- Level JSON supports `scripts` modules and per-entity `script` references.
- Built-in actions: `emit_event`, `objective_complete`, `entity_spawn`,
  `entity_destroy`, `entity_set_position`, `entity_set_rotation`,
  `entity_set_scale`, `entity_set_velocity`, `entity_set_health`,
  `entity_apply_damage`, `entity_add_tag`, `entity_remove_tag`,
  `variable_set`, `variable_add`, `schedule_event`, `cancel_timer`,
  `entity_set_parent`, `entity_set_owner`, `checkpoint_save`,
  `level_transition`, `camera_set_mode`, `camera_project`, `camera_cut`,
  `camera_blend`, `camera_follow`, `camera_shake`.
- Built-in conditions: `entity_alive`, `time_after`, `entity_has_tag`,
  `health_below`, `distance_below`, `variable_at_least`, `variable_equals`,
  `arg_at_least`, `arg_equals`.
- Actions and condition arguments support event-argument references (`$key`
  typed references and `$key`/`${key}` inline string interpolation) plus
  typed vector/list helpers and dotted path lookup.
- Scheduled events (`schedule_event`/`cancel_timer`) run through the ECS
  `script.Timers` component with one-shot or repeating delays.
- `Engine.Validate` reports diagnostics with module/rule/event/action/condition
  source locations; editor validation uses the built-in action registry.
- Multiplayer scripts are host-authoritative for gameplay simulation; clients
  apply replicated objectives/variables/tags/timers/spawned entities and
  replicate script events (`EventScript`) for presentation. Client-local
  presentation logic subscribes to replicated events rather than mutating
  authoritative gameplay state.
- Script `objective_complete` emissions are recorded as session objectives and
  surfaced as `session.EventObjectiveComplete` events; `CompletedObjectives()`
  and `ObjectiveCompleted(id)` expose objective state.
- Script-emitted events are collected by `Session.TakeScriptEvents()`.
- Scripts receive `level_start`, `tick`, and dispatched gameplay events
  (`pickup`, `switch`, `door_open`, `hit`, `kill`, `teleport`, etc.).
- `entity_spawn` instantiates a registered world prefab through
  `scene.Builder.Spawn`, resolving its authored ID for later script actions.
- Script arguments support `$key` typed references and `$key`/`${key}` inline
  interpolation from event arguments.
- `objective_complete` emissions mark session objectives and append
  `session.EventObjectiveComplete`; objectives are queryable through
  `CompletedObjectives()` / `ObjectiveCompleted(id)`.
- Session snapshots include completed objectives, entity variables/tags,
  scheduled timers, and runtime script-spawned prefab entities keyed by
  authored source IDs. The LAN snapshot protocol carries this script state
  (protocol version 6); objective and generic script events (`EventScript`)
  are replicated, and clients apply state idempotently through
  `Session.ApplyScriptState` (updating/removing replicated spawns and timers).
- First-person viewmodel state lives in `game/presentation/viewmodel`.
- Scripts execute in the fixed update phase; entity mutations flow through the
  ECS command queue.
- Editor keys `M` and `V` cycle the level mode and default camera view;
  `P` starts/toggles the live playtest view and `Shift+P` stops it;
  entity properties expose an optional script module binding, and `J` opens a
  script browser/editor modal for selecting slots (`[`/`]`), creating,
  renaming (updates entity references), formatting JSON, deleting, and
  validating embedded modules with module/rule/action diagnostics. The modal
  shows registered action/condition reference lists and commits atomically
  with undo/redo support.

### Editor and shell

- `source/cmds/gokeen-editor` is a separate program using the same engine
  runtime, renderer, asset store, level library, and world prefabs.
- `game/editor` separates editor state, palette, properties, overlays, and
  modal handling from the shell. It runs on `engine/runtime` with separate
  `Step`/`Render` phases and reuses `game/scenes/arena` + presentation through
  the editor Host contract rather than importing shell code.
- Live playtest starts in-process through `editor.Host.StartPlaytest` and a
  `PlaytestSession` interface, removing the blocking playtest callback. `P`
  toggles between playtest view and editor view while the session stays live;
  `Shift+P` stops it. Edits apply live via `PlaytestSession.ApplyLevel`: entity
  and script-only changes patch the running session in place, while static
  geometry/tile/light edits validate first, rebuild the render scene, and
  transfer actor and script state.
- `game/world.PlanPatch`/`ApplyPatch` provides transactional authored-ID diffing
  and patching (added/moved/updated/removed, script engine validation, static
  mesh rebuild, physics body cleanup, preserved state on unchanged entities).
  `Session.PatchLevel` wires validated patches into active simulation systems
  while preserving actor/mechanic state where compatible.
- `source/cmds/gokeen` only parses flags and calls `game/shell.Run`.
- All gameplay uses the ECS session runtime; the former `game/legacy/*`
  third-person controllers, `RuntimeLegacy`, and `toolchain/internal/legacy`
  importers have been removed.

## Asset pipeline and migration state

- Raw authored assets live under repository `assets/` as editable `.blend`
  files: enemies, Keen character parts/clips, items, props, arena blocks/props,
  keen1 blocks/specials, and debug/effect meshes.
- `toolchain/assetconv` starts from an empty pack, loads styles from
  `source/assets/<style>/style.json`, compiles every raw `.blend` asset through
  `toolchain/internal/blenderasset`, adds the procedural arena collision/layout
  and deterministic synthesized audio, writes raw source manifests under
  `assets/<pack>/manifest.json` (one per common, arena or keen1 pack), writes the generated audio manifest under
  `source/assets/common/assets.json`, and atomically writes the pack, golden
  SHA-256 hash, and asset report.
- `source/assets/<style>/` contains only `style.json`; generated audio WAVs live
  under `source/assets/common/`; no `.gltf`, `.bin`, loose PNG, or `textures/`
  mirrors remain.
- `assetcheck` validates the golden pack hash, raw manifests/`.blend` coverage,
  audio manifests, absence of generated mirrors, and all levels. `packcheck`
  rebuilds into a temporary directory and byte-compares the pack and report.
- `engine/runtime` scenes all use separate `Step`/`Render` phases. Arena
  visuals, rigs, camera setup, mechanics/portal presentation, FX/audio event
  mapping, and HUD state handling live in `game/presentation/arena`; host/solo,
  LAN client, and live playtest scenes live in `game/scenes/arena`; the menu
  lives in `game/scenes/menu`. `game/shell` contains only application bootstrap
  and shared service wiring implementing the scene Host interfaces.
- `game/editor` reuses the arena scene/presentation through its `editor.Host`
  and `PlaytestSession` contracts without importing `game/shell` or app globals.
  Dependency boundary tests enforce engine/content/game layering: engine imports
  no game/content/toolchain packages, content imports no game/cmds/toolchain
  packages, and reusable `game/**` packages never import `game/shell` or
  `cmds/**`.
- Gorify quality gate: `make lint` runs `gorify` directly against `source` and
  `toolchain` and fails on any diagnostic. `make check` includes the lint
  target.
