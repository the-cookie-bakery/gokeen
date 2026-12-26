# GoKeen Current State

This document is the short, factual snapshot of the repository. The detailed
backlog remains in `tasks.md`, the roadmap in `implementation-plan.md`, and the
design in `architecture.md`. Format and implementation gotchas are collected in
`lessons-learned.md`.

## Summary

GoKeen is now a runnable Linux prototype with:

- Embedded legacy-derived assets.
- Vulkan-rendered static levels.
- Legacy third-person Keen levels with collision, jumping, and pogo bounce.
- A first-party symmetric practice arena built from authored box/ramp brushes.
- A headless fixed-step session simulation with N human slots, teams,
  capsule-vs-capsule actor collision, hit-scan combat, respawning Yorps and
  Gargs, and collision-derived navigation.
- A first-person arena mode with mouse look, a gun viewmodel, tracer feedback,
  and a 2D HUD/crosshair/hit markers.
- A 2D UI pipeline (alpha-blended quads, procedural bitmap font) with a main
  menu, Solo Practice, Host LAN Game setup, Join LAN Game with LAN discovery,
  lobby, options, pause overlay, and HUD.
- A LAN listen-server implementation: TCP lobby/control channel, UDP input and
  snapshot transport, host discovery beacons, and multi-human Keen clients
  rendered on every peer.
- A procedural audio pack and spatial software mixer covering weapons, alien
  voices/attacks/deaths, player feedback, UI/lobby cues, and arena ambience.
- Event-driven combat FX: additive beams/muzzle flashes/sparks/rings, blood
  splatter, surface scorch/ichor decals, and gore intensity settings.
- A lighting and environment pass: 32-light forward shading, 25 arena lights,
  emissive lamps/strips, procedural sky, distance fog, textured arena zones,
  and skyline towers.
- Skinned Yorp and Garg idle/walk/hit/death animation, plus Keen's
  walk/jump/shoot/death clips.
- Pickups, player state, exit triggers, and legacy level transitions.
- A filesystem level library over `source/levels/data/*.json` with embedded
  fallback, a menu Level Selection/Editor dialog, and an in-game first-person
  grid editor with playtest, undo/redo, and canonical JSON saving.
- Extended v3 gameplay entity schema: Keen/co-op spawn slots, alien spawns,
  checkpoints, level exits, sublevel and transport doors, keycard doors,
  switches linked to doors/elevators, moving elevators, and pickups, with
  session runtime support and LAN host-to-client level JSON transfer.
- A single global level grid (`levels.GridSize = 1.0 m`) enforced everywhere:
  all level JSON spatial data/tiles, arena generation, imported B3D meshes
  (grid-snapped and compacted at import), and editor tile placement/preview.
- Grid building tiles authored in editor palette and stored in level JSON
  (`tiles`), compiled at runtime into visual/collision meshes. Supported kinds
  are floor, wall, ramp, cover, tunnel, high, hazard (visual lethal trigger),
  platform (thin top-quarter slab) and pole (narrow climbable shaft).
- Transparent and visible light tile variants for warm, cool, and alien light:
  transparent lights emit point light only with no geometry/collision; visible
  lights also render an emissive 1x1x1 lamp cube (visual-only). Light tiles can
  share a cell with solid blocks; arena lamp cubes were removed from baked
  geometry (arena lights remain as invisible point lights).

It is not yet a complete game. Full HUD art, final audio listening tuning on
real hardware, and the legacy levels' gameplay loops are still pending.

## Build and Run

From `source/`:

```sh
make generate      # legacy assets -> glTF/JSON/pack, compile shaders
make test          # go test ./...
make vet           # go vet ./...
make build         # binaries in build/
make run           # open the main menu (Solo, Host LAN, Join LAN)
```

From the menu: choose SOLO PRACTICE to fight alien bots, HOST LAN GAME to
configure and start a listen server, or JOIN LAN GAME to pick a discovered
session (or enter `ip:port`). Start a second instance for the joining client.

Direct run examples (any gameplay/debug flag bypasses the menu):

```sh
go run ./cmd/gokeen -level arena -frames 30     # direct arena smoke test
go run ./cmd/gokeen -level arena -yorps 6 -gargs 2
go run ./cmd/gokeen -level level1             # legacy third-person level
go run ./cmd/gokeen -level map -fly           # free-fly level viewer
go run ./cmd/gokeen -level level2 -pogo -autofire
go run ./cmd/gokeen -level level1 -spawn-at-exit -frames 5   # Level 1 -> Level 2
```

## Controls

Practice Arena (first person):

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| Mouse | Look |
| `Space` | Jump |
| `F` or left mouse | Fire the hit-scan pulse rifle |
| `R` | Reload the magazine |
| `Escape` | Pause overlay (Resume / Leave to Menu) |

Menus use the mouse, or Up/Down + Enter for the main menu. Forms use Tab or
click to change fields, typing for text, Backspace, Enter for the primary
action, and Escape to go back.

Legacy third-person levels:

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` | Move |
| Mouse | Look |
| `Space` | Jump / pogo bounce while deployed |
| `Ctrl` | Deploy or retract the pogo stick (once owned) |
| `F` or left mouse | Fire laser |
| `Escape` | Quit |

Debug keys in player mode: `K` kills Keen to verify the death/respawn flow.
Debug/viewer keys in fly mode: `WASD` move, `Q`/`E` down/up, `I`/`J`/`K`/`L`
look around.

Editor mode (first-person fly, entered from LEVELS / EDITOR or `-edit`):

| Input | Action |
|---|---|
| `W`, `A`, `S`, `D` / mouse | Fly / look (noclip) |
| `Q` / `E`, `Shift` | Down / up, boost |
| Mouse wheel | Placement distance |
| `1`–`9` | Choose palette entry (entities, solid tiles, light variants) |
| `Shift` + mouse wheel | Cycle all palette entries (sorted by size, shape, color) |
| `F` / Enter / left click | Place tile/entity at camera + wheel distance, snapped to fixed 1 m grid |
| `G` | Removed; the grid is fixed at 1 m everywhere |
| `Tab` / `[` `]` | Cycle selected entity |
| `R` | Edit selected entity properties |
| `C` / `Backspace` | Clone at placement cursor / delete selected (entity or tile) |
| `Ctrl+S` / `Ctrl+Z` / `Ctrl+Y` | Save / undo / redo |
| `P` | Playtest current level in first-person session mode |
| `Escape` | Editor pause menu (Resume / Save / Back to Levels) |

## Implemented

### Assets and conversion

- Typed asset IDs: mesh, material, texture, skeleton, clip, audio, level.
- Deterministic `.gkp` pack with content hash and section validation.
- Embedded pack loading with `go:embed`.
- B3D and 3DS parsers with real-asset tests.
- Texture path resolver, BMP/PNG conversion, missing-texture fallback.
- Static B3D/3DS conversion to glTF, source manifest, and runtime pack.
- Level `.dat` record parser (semantics still partially unresolved).
- Asset conversion, asset verification, and level validation CLIs.

Asset source organization (see `assets.md` for full conventions):

- `source/assets/common/` is the shared asset set (style id `shared`) used by
  all level styles. It contains `characters/keen/`, `enemies/{garg,yorp}/`,
  `items/{gun,key,pizza,pogo,soda}/`, `props/exit_sign/`, and shared
  `audio/{ambience,effect,ui}/`.
- `source/assets/arena/` is the first complete style asset set (style id
  `arena`, falling back to `shared`). It contains split
  `blocks/{floor,high,ramp,wall,cover,tunnel,overlook,spawn,border}/` and
  `props/{light-alien,light-cool,skyline}/`.
- `source/assets/keen1/` is the backported Keen 1 style asset set (style id
  `keen1`, label `"Keen 1: Marooned on Mars"`, episode 1, falling back to
  `shared`). It contains `blocks/` with the individual Level 1 block models and
  material-split Level 1 geometry assets, plus `specials/exit/`.
- Every asset folder is named after the asset and contains
  `<name>.gltf`, `<name>.bin`, and `textures/<name><N>.png` (for example
  `common/characters/keen/keen.gltf`, `common/characters/keen/textures/keen1.png`,
  `arena/blocks/floor/floor.gltf`, `keen1/blocks/level1-water/level1-water.gltf`).
  Each asset set root holds `style.json` and manifest v2 `assets.json`.
- Asset IDs are namespaced `<style>/<kind>/<category>/<name>` with no legacy
  aliases. Level JSON requires `style`; tile/light materials resolve through
  the style fallback chain and the editor palette filters by that chain.
- Styles present: `shared` (backed by `common/`), `arena`, and `keen1`.

Current pack:

- 58 meshes (split arena blocks/props, shared models, keen1 blocks/specials,
  and skinned characters/enemies)
- 156 materials
- 34 textures
- 4 skeletons (Keen 26 bones, legacy death 6 bones, Garg 18 bones, Yorp 13
  bones)
- 35 synthesized audio clips
- 16 animation clips (Keen `walk`/`jump`/`shoot`/`pogo`/`die`, legacy `death`,
  Garg `think`/`walk`/`run`/`die`/`dead`, Yorp
  `walk`/`think`/`think2`/`conk`/`die`)
- 3 styles (`shared`, `arena`, `keen1`)
- approximately 5.0 MiB

### Rendering

- SDL2 window/surface.
- Vulkan instance, physical/logical device, swapchain.
- Depth buffer and resize/recreation.
- Static mesh pipeline with vertex/index buffers and textures.
- Skinned mesh pipeline with a 64-bone palette.
- Per-material descriptor sets and per-instance bone buffers.
- Blinn-Phong directional/ambient shading.
- Lightmap texture layer using UV1 where available.
- Push-constant material/model data.
- Fly camera and third-person camera with corrected mouse direction.

- UI pipeline for alpha-blended screen-space quads and bitmap-font text (single
  procedural atlas texture, dynamic host-mapped vertex buffer).

Not implemented in the renderer yet:

- Alpha-test and cubemap skybox pipelines (procedural sky and additive/alpha FX exist).
- Validation layers.
- Frustum culling and spatial batching.
- Per-cascade caster culling and shadow-map profiling.

### Physics and player

- Triangle BVH.
- Raycast and overlap queries.
- Capsule contact resolution and conservative swept movement.
- Fixed-step clock implemented and tested; the runtime loop still uses variable
  frame delta.
- Camera-relative movement, gravity, jumping.
- Pogo bounce.
- Fall respawn and lives counter.
- No tuned step-up/slope/ledge handling yet.
- Capsule solver projects horizontal movement up arena ramps; ramp climbing
  works but horizontal speed is reduced because depenetration does not yet
  remove the velocity component into the slope.
- `ResolveCapsule` supports depenetration after dynamic actor separation.
- Third-person camera has no spring-arm collision yet.

### Level rules

- Level format version 3 requires an explicit `rules` block on every level.
- `rules.pogo_allowed` and `rules.runtime` (`session` or `legacy`) are required
  by custom JSON unmarshalling; omitting them or omitting the whole block is a
  validation error. There is no default.
- The arena sets `pogo_allowed: false`, `runtime: session`; legacy levels set
  `pogo_allowed: true`, `runtime: legacy`. New editor levels use `session`.
- Pogo pickups, deployment, bounce logic, and debug flags honour the rule.
- Built-in entity registry validates `keen_spawn` (slot 1–4), `yorp_spawn`,
  `garg_spawn`, `checkpoint`, `exit`/`level_exit`, `sublevel_door`,
  `transport_door`, `pickup`, and `yorp`. Doors carry trigger volumes and link
  or target references; validation rejects dangling/self transport links.
- Grid validation enforces `levels.GridSize` (1.0 m) on spawns, geometry
  positions/scales, entity/tile/light/trigger positions, trigger sizes/offsets,
  transport destinations, tile rotations (90° steps), and every referenced
  geometry mesh vertex (checked by `gokeen-levelcheck`). Legacy level meshes are
  quantized/compacted by `gokeen-assetconv`; arena geometry is authored on the
  same 1 m grid.
- Level JSON has an optional `tiles` array of grid building blocks:
  `floor`, `wall`, `ramp`, `cover`, `tunnel`, `high`, and `light`. Light tiles
  carry `light: {type: warm|cool|alien, visible, color, intensity, range}`;
  validation requires the config on light tiles and rejects it elsewhere.
  Runtime builds tile visual/collision meshes on load, skips transparent
  lights, renders visible lights as visual-only emissive cubes, and uploads all
  light tiles as point lights alongside `lights`. One solid tile and one light
  tile may share a grid cell. Editor palette therefore has 19 entries (7
  entities, 6 solid tiles, 6 light variants) and scrolls as needed.
- Session gameplay supports per-slot co-op spawns, per-player checkpoint state
  and respawn, linked transport teleports with cooldown/edge detection,
  sublevel/exit transitions, entry-spawn overrides, pickup collection (keys,
  pogo, gun, health/ammo/treasure), colored keycard doors, edge-triggered
  switches linked to key doors or elevators, climbable pole tiles with vertical
  climb input, and lethal hazard tile volumes. New pickup/door/switch/hazard
  events and climb input flags are encoded in LAN snapshots/input packets.

### Elevator momentum and portal doors

- Elevators now support multi-waypoint `path` routes, `activation`
  (`rider`/`switch`/`auto`) and `mode` (`ping_pong`/`loop`). Landing on the
  platform top activates rider-triggered lifts. Platforms act as moving solid
  boxes, carry standing riders horizontally and vertically, and stop instead of
  clipping/crushing riders blocked by static geometry.
- Moving platforms contribute a support velocity. Jumping or walking off
  converts that vector into inherited momentum: air drag and ground friction
  gradually return the player to normal movement speed, while input still
  steers normally. This supports elevator-launch jump puzzles.
- Transport doors are real paired portals with per-door `exit_position` and
  `exit_rotation` gateways. Entering a door crosses its aperture plane and
  emerges at the linked door's exit gateway. Facing is rotated through the
  portal frame: walking straight in faces away from the destination door, and
  diagonal entry preserves its angle relative to the doorway. `link` and
  one-way `target_position` are mutually exclusive.
- Pulse-rifle hitscan shots also cross portal apertures: when a doorway
  opening is the nearest hit along the ray, the beam continues from the
  destination gateway with its direction and entry offset rotated through the
  portal pair. Continuation beams use `EventShotBeam` (LAN-replicated) so muzzle
  flash/fire audio still happen once. A shot only crosses when the portal is
  closer than world geometry or an actor.
- The first-person runtime renders portal doors with a generated frame and a
  portal surface. A recursive portal view graph renders destination cameras
  into HDR targets in the same frame (child views first), supports up to 12
  nested door views per frame (the shared view budget), and falls back to an
  animated bright white/cyan shimmer plane when the view budget is exhausted
  (`engine/renderers/vulkan/portal.go`, `shaders/portal.*`,
  `shaders/shimmer.*`). Portal surfaces are also drawn inside portal views, so
  looking through one door shows other doorways recursively. Portal views keep
  a normal near plane and clip geometry with a world-space plane at the
  destination gateway (mesh, skinned, blood, FX, portal and shimmer shaders),
  avoiding oblique/nested near-plane slicing artifacts on nearby walls and
  door frames.
- Portal views build their own view-dependent FX streams: beams, particles,
  muzzle flashes, gunfire scorch decals and blood decals are sorted, oriented
  and depth-tested for that view's camera and target depth buffer. This keeps
  gunfire decals and laser beams correct when viewed through portals or nested
  portal views.
- Elevators and portal doors have procedural solid visuals. LAN snapshots carry
  elevator position/velocity/size/state, and client prediction advances
  replicated elevators and carries/jumps with their support velocity. Teleport
  events carry arrival position and facing so the client view reorients.
- Editor property modals edit portal exit fields and elevator waypoint
  lists/activation/mode, and world-projected guides draw elevator routes and
  door exit/target markers.
- Isolated playtest levels: `portal_test` (two sealed rooms with the main paired
  portal doors plus a second paired doorway in the spawn room whose exit is at
  the right wall, letting the player see their own portal-only Keen model and
  laser beams in the portal view), `elevator_test` (rider-activated
  horizontal+vertical platform with an upper ledge), plus the existing `arena`. `gokeen-levelcheck` now validates
  every JSON level in the level directory.

### Practice Arena and session simulation

- `tools/content/arena` authors the arena as sorted box/ramp brushes, mirrored
  across both X and Z, and compiles them into:
  - separate visual block meshes (`blocks/floor`, `high`, `ramp`, `wall`,
    `cover`, `tunnel`, `overlook`, `spawn`, `border`) and prop meshes
    (`props/light-cool`, `light-alien`, `skyline`), each exported to its own
    source asset folder with `.gltf`, `.bin`, and `textures/`,
  - one `arena_collision` mesh and one visual-only geometry entry per asset,
  - procedural grid texture and tinted materials,
  - `levels/data/arena.json` with explicit rules and spawn markers.
- Layout: Keen high ground at `-X`, alien high ground at `+X`, protected rear
  spawn alcoves, two wide ramps per side, exposed central overlooks, a cover
  maze, a central roofed tunnel with side openings, and two side tunnels along
  the outer walls.
- `gameplay/session` is a headless simulation with:
  - stable actor IDs, N human slots, teams (Keen/Alien), and shared command
    structures for human and bot input,
  - profiles for Keen, Yorp, and Garg (collision, speed, health, hit zones),
  - actor-vs-actor horizontal capsule separation with mass weighting, followed
    by static-geometry re-projection,
  - hit-scan pulse rifle with body/head hit zones, magazine, reload, cooldown,
    and tracers,
  - health, damage, kill events, team score, respawn timers, and match winner,
  - Yorp swarm AI and Garg charge AI (windup, locked dash, impact, recovery),
  - collision-derived per-profile navigation grids with A* pathing and
    clearance for Garg-sized actors,
  - explicit spawn-marker selection that rotates through nest, side-tunnel,
    and central-tunnel points and avoids spawning next to enemies.
- `cmd/gokeen` has a first-person arena runtime using the session for all
  gameplay state. It renders skinned Yorp and Garg clips, skinned remote Keen
  teammates, a gun viewmodel, UI crosshair/HUD, and tracer beams.
- `Garg` (`garg`, `skel_garg`, clips `think`/`walk`/`run`/`die`/`dead`) is
  imported from `NPC/Garg2`; `Yorp` (`yorp_skinned`, `skel_yorp`, clips
  `walk`/`think`/`think2`/`conk`/`die`) is imported from `NPC/Yorp1h`.
  Yorp runtime states use `walk` while moving, `think` when idle, `conk` on hit
  flash, and `die` when dead.

### UI, menus, and LAN multiplayer

- `engine/ui` provides an immediate-mode 2D batch (filled rectangles,
  outlines, lines, text with a procedural 5x7 bitmap font) and a 128x128 font
  atlas (glyph cells in the upper half, solid white in the lower half).
- `engine/renderers/vulkan` has a depth-disabled, alpha-blended UI pipeline
  using `shaders/ui.vert` and `shaders/ui.frag`, a dedicated descriptor set,
  and a dynamic vertex buffer. UI coordinates are pixels with a top-left
  origin.
- SDL text input is bridged as `EventText` and enabled with
  `SDL_StartTextInput` for menu text fields.
- `cmd/gokeen/menu.go` implements:
  - Main menu: Solo Practice, Levels / Editor, Host LAN Game, Join LAN Game,
    Options, Quit.
  - Level dialog over `levels/data/*.json` (or `-levels-dir` / embedded
    fallback): list (with style tag), play, edit, new-from-style, duplicate,
    rename, delete; host setup has a Level ID field. New levels pick a style
    (Episode 1-6 first, then variants/arena/legacy) and start as a blank 1 m
    grid with a Keen spawn instead of copying base geometry.
  - Editor entry: noclip fly camera, world-projected entity markers and trigger
    wireframes, fixed 1 m grid-snapped placement at mouse-wheel distance,
    highlighted hovered grid cell, colored/sized tile/entity ghost preview,
    sorted palette sidebar (7 entities + 6 solid tiles + 6 transparent/visible
    light variants, scrollable) with selected object details (`Shift+wheel`
    cycles palette entries), tile/entity/light property modal, clone/delete,
    undo/redo, save, and playtest (`P`) returning to the editor. Placing
    building/light tiles updates visual/collision/lighting live.
  - Host setup: player/server names, port, max human slots, Yorp/Garg counts,
    score limit.
  - Join: automatic LAN discovery list, manual `ip:port` entry, player name.
  - Lobby: Keen roster, host badge, settings, LAN address, Start Game for the
    host, waiting state for clients, disconnect handling.
- In-game HUD: dynamic crosshair with hit marker feedback, health bar, ammo/
  reload bar, team score strip, combat/charge messages, respawn overlay,
  match-winner banner, and pause overlay.
- `gameplay/netplay` implements the LAN stack:
  - Game start sends the host's complete level JSON document in a
    `start_level` control message; clients validate and load that document so
    local custom levels match on every peer.
  - Host discovery: UDP beacons every second on `255.255.255.255:27114` and
    loopback, with duplicate-beacon collapsing in the client list.
  - TCP newline-delimited JSON control channel: hello/welcome/lobby/error
    messages, roster updates, slot assignment, disconnect detection.
  - UDP input datagrams (32 bytes: magic, token, sequence, four floats,
    action flags) and compact snapshots (magic, token, acknowledged input
    sequence, tick/time, scores, winner, compact per-actor state, recent
    gameplay events) at roughly 60 Hz.
  - Host-authoritative simulation: host owns the session, applies remote
    inputs per session slot, broadcasts snapshots with each client's latest
    acknowledged input sequence and recent events to learned UDP endpoints.
  - Client sends one sequenced input per 120 Hz prediction tick. The local
    Keen is predicted with `session.Predictor` (same movement kernel as the
    host) and reconciled by resetting to the acknowledged snapshot state and
    replaying unacknowledged inputs. Small positional corrections are smoothed
    with a decaying visual offset.
  - Remote/host actors are interpolated from an eight-snapshot history with a
    50 ms render delay; the local Keen always uses predicted current movement
    plus authoritative health/ammo state from the newest snapshot.
  - Replicated shot/hit/kill/reload/charge/respawn events drive client
    tracers, hit markers, HUD messages, and charge warnings.
  - Remote/host Keen actors are drawn as skinned models on every peer.
  - Joining is lobby-only; the host leaving ends the session for clients.
    There is no dedicated-server mode, matchmaking, NAT traversal, or relay.

### Gameplay (legacy third-person path)

- Skinned Keen model with walk/jump/shoot animation and head pitch.
- Character body rotates with camera yaw (correct left/right direction).
- All skinned vertices are weighted; unweighted vertices bind to the root bone.
- Pogo pickup grants the pogo stick; Ctrl deploys or retracts it.
- `KeenPogo.3ds` is skinned to the labelled Keen skeleton. Helmet/face/skin
  map to `Head`, hands/watch to hand/wrist bones, shoes to feet, jeans/shirt to
  the body chain, and the pogo stick to a dedicated root-child `Pogo` bone.
- The `pogo` clip is bind-pose only, so Keen stands still on the stick; the
  bounce comes from the controller/whole-model movement, not foot animation.
- Pogo bounce uses a higher launch speed and chains while Space is held.
- The legacy `KeenDie` joint deltas are retargeted from `joint1..5` to
  `PelvisC`/`AnkleL`/`AnkleR`/`FootL`/`FootR` on the labelled Keen skeleton.
- Death compresses the body with a `ShoulderC` Y scale while inverse-scaling
  `Head`, so the body squeezes together but the helmet/head keeps its original
  size.
- The normal labelled Keen mesh is used for death rather than the legacy
  head+feet shell.
- `K` triggers the death state; after 1.2s Keen respawns and loses a life.
- Gun pickup adds ammo.
- Hand-held gun model follows the right-hand bone and aim direction.
- Moving projectile laser consumes ammo, has a cooldown, and stuns Yorps on hit.
- Cursor is released and shown again on normal exit, Ctrl-C, or SIGTERM.
- Key, pizza, and soda pickups have state effects.
- Score, health, ammo, lives, key, and pogo state persist across level changes.
- Yorp actors move, fall, land, and can be stunned.
- Exit triggers switch levels.
- Window title acts as a temporary HUD.

Not implemented yet:

- Real HUD/stats art.
- Audio playback and SFX mixer.
- Yorp skinned animation, death, and impact sprites.
- Animation blending/transitions between states.
- Garg, PatPat, and richer enemy AI.
- Game-over screen and life-exhaustion handling.
- Save/options UI.
- Complete entity placement for Levels 2, 5, and the map hub.

### Content status

| Level | Geometry | Entity placement | Runtime status |
|---|---|---|---|
| `arena` | generated first-party | spawn markers + rules | First-person solo vs bots; menu/LAN pending |
| `map` | imported | none yet | Loads and renders |
| `level1` | imported | 1 Yorp, pogo, gun, exit | Playable loop with transition |
| `level2` | imported | none yet | Loads and renders |
| `level5` | imported | none yet | Loads and renders |
| `level3` | missing | missing | Not backportable |
| `level4` | missing | missing | Not backportable |
| `level16` | missing | missing | Not backportable |

Level 1 currently has:

- A pogo pickup and gun pickup near the spawn.
- One Yorp actor.
- An exit based on the legacy `Exit_cube` position, transitioning to Level 2.

Level 2, Level 5, and the map still need authored entity placement and exits.

## Verification

Current acceptance commands:

```text
go test -count=1 ./...   PASS
go vet ./...             PASS
make assetcheck          PASS
make levelcheck          PASS
go run ./cmd/gokeen -level arena -frames 30
                         first-person arena + bots + Garg skinned render
go run ./cmd/gokeen -level level1 -spawn-at-exit -frames 5
                         Level 1 -> Level 2 transition verified
go run ./cmd/gokeen -level level1 -autofire
                         moving projectile and gun visual check
go run ./cmd/gokeen -level level1 -pogo
                         pogo attachment, Ctrl toggle, and bounce visual check
go run ./cmd/gokeen -level level1 -die
                         legacy death animation/retarget visual check
gokeen (legacy level) + press K
                         death pose + 1.2s respawn check
```

Renderer smoke checks have been performed manually with screenshots on the
local X11 display. There is no automated pixel test yet.

## Recent Fixes

- Mouse cursor is released and shown on ESC/quit, Ctrl-C, and SIGTERM; mouse grab is removed and an atexit fallback restores the cursor.
- Mouse-right now rotates the camera and character right.
- B3D quaternion convention now matches Blitz3D correctly.
- Unweighted skinned vertices bind to the root bone instead of collapsing.
- Keen now plays walk/jump/shoot clips with front/back leg and arm motion.
- Head pitch follows camera elevation with the correct sign.
- Gun follows the right hand instead of floating beside the character.
- Laser shots are moving projectiles that collide with geometry and enemies.
- `KeenPogo.3ds` is now skinned to the labelled Keen skeleton instead of being
  attached as an unlabelled root mesh.
- Ctrl toggles pogo deployment; Space jumps or pogo-bounces while deployed.
- The pogo mesh follows the player, keeps its bottom on the ground, and keeps
  the authored standing-on-pogo pose.
- The legacy `KeenDie` animation is retargeted onto the labelled skeleton and
  drives a squashed death pose on the normal Keen mesh.
- The body squash keeps the helmet/head at full size via a compensating `Head`
  Y scale.
- `K` triggers death, the death pose holds for 1.2s, then Keen respawns.

## Audio, Effects, and Lighting

### Audio

- `engine/platforms/sdl2` exposes a queued 48 kHz signed 16-bit stereo audio
  device (`SDL_OpenAudioDevice` + `SDL_QueueAudio`). Missing/failed devices
  disable sound cleanly without aborting startup.
- `tools/content/sfx` deterministically synthesizes 35 mono clips: pulse rifle
  fire/world impact/flesh impact/headshot/dry fire/reload, Yorp idle variants/
  alert/attack/hurt/die, Garg idle/alert/windup/charge/bite/hurt/die, Keen
  hurt/die/respawn/spawn, hit marker, UI hover/click/back, lobby join/leave,
  match win/lose, and an 8-second seamless arena ambience loop.
- Generated WAV sources are written under `source/assets/common/` next to
  their matching asset groups (`characters/keen/`, `enemies/yorp/`,
  `enemies/garg/`, `items/gun/`, `audio/<group>/`); pack validation checks
  channels, sample rate, alignment, and length limits.
- `engine/audio` mixes voices in float internally with master/SFX/UI/ambience
  buses, 32-voice cap with priority stealing, tag coalescing/min intervals,
  subtractive spatial attenuation and stereo panning relative to the listener,
  per-sound pitch variation, and soft clipping. A goroutine keeps roughly
  50 ms queued in SDL.
- Arena audio maps authoritative events to sounds (including replicated LAN
  events), uses dry/full-volume sound for the local player, attenuates and pans
  remote/alien sounds, and starts/stops the ambience loop per match.

### Combat FX

- `engine/fx` is a CPU particle/decal/beam/light system with a procedural
  256x256 sprite atlas (glow, spark, ring, smoke, dust, droplet, four splat
  masks, scorch, muzzle star, beam, flash, mist, gib).
- The Vulkan renderer has depth-tested, depth-write-disabled alpha and additive
  FX pipelines with a dynamic vertex buffer, rendered after skinned meshes and
  before UI.
- Events now drive:
  - additive tracer beams, muzzle flashes, and transient muzzle/impact lights;
  - wall impact sparks, flash, smoke, and surface-aligned scorch decals;
  - Yorp acid-yellow and Garg deep-red blood: gravity/drag droplets with
    swept collision against the arena mesh that turn into persistent splatter;
    directional impact splashes, floor pools, wall runs, streaks and satellite
    spatter from a generated coverage/thickness/wetness atlas; dedicated lit
    decal shader using the scene sun, shadows, ambient and local lights, with
    wet highlights that darken and dry; wound spray direction is carried by hit
    and kill events (including replicated LAN events);
  - Garg charge rings/dust and impact flashes, melee bite flashes, and
    respawn/spawn rings.
- Per-instance hit flash is supported through the mesh/skinned draw parameters.
- Gore setting in Options: `Off` replaces blood with non-gory impact flashes,
  `Reduced` halves particle/mist/decal counts, `Full` uses all effects.

### Character animation and weapon presentation

- `engine/animations/locomotion.go` provides a distance-driven procedural gait
  layer: stance feet remain planted in world space, swing feet arc forward, and
  two-bone IK solves knees/ankles from the real skeleton chains. Body bob,
  lateral sway, lean and twist emerge from stride phase and speed.
- Yorp uses `joint1` as its body/hip, the two leg chains for IK, and the
  `joint2..6` stalk as a spring-loaded eye. Garg uses `Center`, the two
  `SFoot`/`LFoot` chains, and independent `LEye1`/`SEye1` springs. Eye wobble
  lags body bob and step impacts, overshoots, and settles when stopping.
- Keen uses the same rig with leg IK, level feet, shoulder-arm balance,
  speed-synced walk cadence, and continuous jump phases (launch, tuck, apex,
  fall, impact crouch and recovery). The same rig drives third-person legacy
  Keen and remote arena Keen.
- The first-person viewmodel sits relative to the camera basis so turning does
  not rotate it; only recoil moves it. The muzzle is also sized/positioned so
  it no longer fills the corner of the screen.
- Every visible non-local Keen (arena remote players and third-person legacy
  Keen) holds a world `item_gun` instance attached at the posed `HandR` bone.
  The right arm uses IK to bring the hand to the chest grip, and the gun points
  along the actor's replicated yaw/pitch. It is hidden on death.
- Mouse capture now centers the pointer inside the window/display intersection
  and confines it to that monitor before engaging relative mode; releasing the
  mouse re-centers on the same safe area before ungrabbing. This prevents
  input-sharing servers (Deskflow/Barrier) from seeing the pointer hit a monitor
  edge and leaving the local desktop stranded on a remote screen.

### HDR, post-processing, and bloom

- Scene rendering uses an offscreen `VK_FORMAT_R16G16B16A16_SFLOAT` color
  target plus a depth attachment; pipeline creation now targets separate
  scene, post-process, and final swapchain render passes.
- Bloom runs at half resolution: bright-pass extraction -> horizontal 9-tap
  Gaussian blur -> vertical 9-tap Gaussian blur, combined during composite.
- Composite shader applies optional 5-tap FXAA-style edge smoothing, bloom
  add, exposure, ACES filmic tone mapping, and vignette before writing to the
  sRGB swapchain. UI is drawn afterward as a crisp final overlay.
- Renderer post settings (`Exposure`, `Bloom`, `FXAA`) are persisted in
  Options and applied live; resize recreates scene/bloom/SSAO targets,
  framebuffers, descriptor sets, and post pipelines as needed.
- Post-process resources are released before render passes/device during
  shutdown.

### Shadows and ambient occlusion

- Directional sunlight renders into three camera-fitted cascades (practical
  split, 140 m maximum distance): 2048² near, 1024² mid, and 512² far depth
  maps. Each cascade uses texel-snapped orthographic bounds and a depth-only
  pass drawing static geometry, mesh instances, and skinned characters with
  dedicated static/skinned shadow pipelines. The main fragment shader selects
  the cascade by view depth, blends adjacent cascades near splits, and applies
  a 3×3 PCF comparison with per-cascade depth bias and normal offset. Sun
  direct/specular terms are shadowed; ambient and local point lights remain
  unshadowed.
- Actors also emit soft surface-aligned blob shadows. They are subtle when the
  actor is inside an active sun cascade and become the stronger grounding
  fallback when shadows are disabled or the actor is beyond cascade coverage.
- SSAO runs at half resolution after the scene pass: it reconstructs world
  positions from the sampled scene depth using the inverse view-projection
  matrix, derives a geometric normal from screen-space derivatives, samples a
  rotated 12-point hemisphere kernel, writes AO to a half-res target, then
  applies a 3×3 Gaussian blur pass to remove sampling noise. Composite
  multiplies the scene by the upsampled blurred AO.
- Options expose `SUN SHADOWS` and `SSAO` toggles, applied live and persisted.
- Scene depth images are created with sampled usage and transition to
  `DEPTH_STENCIL_READ_ONLY_OPTIMAL` after the scene pass for SSAO sampling.
- Mouse capture no longer calls `SDL_ShowCursor(SDL_DISABLE)` in gameplay
  loops; relative mouse mode hides the pointer and ReleaseMouse restores the
  arrow. Signal handling covers SIGINT, SIGTERM, SIGHUP, and SIGQUIT, and
  ESC/quit/window-close paths release the mouse. SIGKILL cannot be caught, but
  the SDL window teardown/X connection close releases the grab; a root-cursor
  restoration helper was used once to recover the local X cursor after a
  forcibly killed test process.

### Lighting and environment

- The scene uniform block carries up to 32 lights (point and spot), fog,
  sky palette, and per-material emissive terms. Mesh/skinned fragment shading
  evaluates the directional sun plus all active lights, applies material
  emissive, per-instance hit flash, and distance fog.
- Level point/spot lights are uploaded from `level.Lights`; the arena has 25
  static lights (high-ground floodlights, cyan Keen-side ramps/overlooks,
  violet alien-side ramps/overlooks, central tunnel, side tunnels, maze cover
  markers). FX pulse lights fill remaining slots each frame.
- Arena materials use five procedural textures (grid, panel seams/rivets,
  hazard stripes, ribbed tunnel metal, plain metal), and emissive warm/cool/
  violet lamp fixtures are visual-only geometry outside the collision mesh.
- The arena environment now has a low warm sun, cooler ambient, violet-blue
  distance fog, and six visual-only skyline towers with emissive bands/spires.
- A procedural fullscreen sky pass draws a twilight gradient, sun glow, stars,
  and a soft nebula band before world geometry.
- Options screen persists volume/gore/sensitivity/exposure/bloom/FXAA
  settings to `$XDG_CONFIG_HOME/gokeen/settings.json`.

## Known Limitations

- World geometry now renders into an RGBA16F HDR offscreen target and composites
  to the sRGB swapchain with ACES tone mapping, exposure, 5-tap FXAA-style edge
  smoothing, vignette, and half-resolution bright-extract/blur bloom.
- Shadow cascades cover 140 m; the far cascade is 512² and all casters are
  submitted to every cascade (no per-cascade culling yet). Cascade bounds are
  texel-snapped, not fully stabilized against rotation.
- SSAO is a half-resolution, depth-only 12-tap effect with a 3×3 Gaussian blur
  (no G-buffer normals) tuned for the arena; it is subtle by design.
- Options covers audio volumes, gore, mouse sensitivity, exposure, bloom,
  FXAA, sun shadows, and SSAO.
- Audio has been verified structurally, with dummy-device smoke runs, and by
  event mapping; it still needs a listening/tuning pass on real speakers and
  stereo hardware.
- LAN clients predict only their own Keen's movement with the shared movement
  kernel and replay unacknowledged inputs on correction. Weapon firing,
  damage, bot simulation, and actor-actor collision remain host-authoritative;
  there is no lag compensation for hitscan yet.
- Remote actors are interpolated about 50 ms behind the newest snapshot using
  a short snapshot history. Local movement corrections use a temporary visual
  offset that decays instead of snapping the camera.
- LAN joining is lobby-only; there is no join-in-progress, reconnect, host
  migration, dedicated-server UI, or internet/NAT support. LAN testing has
  been on loopback in two local processes; a two-machine switch test is still
  recommended.
- Replicated gameplay events are carried in snapshot datagrams and capped at
  12 recent events per snapshot. A very busy two-tick window can therefore
  drop older tracers, though score/health state still converges through the
  snapshot itself.
- PatPat assets remain unused; Yorp and Garg use their skinned legacy clips.
- Bot navigation uses collision-derived grids and straight waypoint steering;
  there is no local avoidance beyond actor collision and no tactical squad AI.
- The `.dat` entity format is only partially decoded; enemy/item/exit placement
  is currently authored JSON rather than fully recovered from legacy data.
- The renderer has alpha UI, additive/alpha FX, HDR/post, shadows, SSAO, and a
  procedural sky pass, but no alpha-test or cubemap skybox pass yet.
- The pogo mesh uses rigid material-to-bone weights. Its hands stay in the
  legacy pogo pose; the pogo clip is bind-pose only, so the feet do not animate
  and there is no hand IK.
- `KeenDie.b3d` is a squashed head+feet shell with a `ROOT`+`joint1..5` rig.
  Its joint deltas are retargeted onto the labelled Keen skeleton. Body squash
  and head-size compensation are generated scale tracks, not an authored
  full-body death clip.
- Death always respawns after the 1.2s death timer; there is no game-over state
  when lives reach zero.
- The gun follows the right-hand bone; the exact grip offset can still be refined.
- Level 2/5/map are renderable but not yet gameplay-complete.
- Editor authors gameplay entities plus grid building tiles on top of an
  existing base level; arbitrary mesh/brush replacement is not implemented.
  Legacy imported meshes were grid-snapped to 1 m at import, which simplifies
  fine detail (tens of thousands of degenerate triangles were dropped).
- Portal views are bounded by the 12 frame targets and a matching maximum
  recursion depth of 12. The view graph is expanded breadth-first so shallower
  visible portals are allocated real views before deeper cyclic branches can
  consume the budget; only portals beyond the remaining budget use the shimmer
  fallback. Portal views currently
  disable sun shadow cascades (lighting, fog, sky, lights, FX and blood decals
  are rendered), and portal views are submitted before the main scene with a
  short CPU wait to guarantee same-frame synchronization.
- LAN client prediction reconciles elevator support from snapshot velocity
  rather than replaying historical platform trajectories; small correction
  smoothing still applies around platform starts and teleports.
- Session level transitions are followed in solo/playtest; LAN hosts ignore
  door transitions during a live match (LAN clients receive the start level
  only). Editor UI interaction has build/smoke verification but still needs a
  full manual click-through pass.
- The exit trigger uses a forgiving vertical range because the exact legacy
  trigger volume has not been recovered.
- The player currently starts with the gun enabled and 50 ammo for testing,
  even though the gun pickup also exists.
