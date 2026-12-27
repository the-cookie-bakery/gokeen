# GoKeen Engineering Notes and Pitfalls

Current implementation conventions and traps. These are practical notes for
changing the engine without reintroducing known failures.

## Coordinates, Grid, and Transforms

- Right-handed, Y up, `-Z` forward, metres; matrices column-major for Vulkan.
- Actor yaw: forward = `(sin(yaw), 0, -cos(yaw))`.
- Level grid is fixed at 1 m (`levels.GridSize`). Spawns, entities, triggers,
  tile positions, portal exits/targets, elevator waypoints, and imported mesh
  vertices must be grid-conforming.
- `TransformSpec` Euler rotation is `[pitch, yaw, roll]` degrees; most entities
  use yaw only.
- Door/portal geometry uses door position as source aperture center, source yaw
  as portal normal, and `exit_position.y + doorHeight/2` as exit gateway center.
  Grounded test doors are `[2,4,2]` at `y=2`.

## Session Movement and Elevators

- Actor `Position` is feet position; `Eye()` adds profile eye height.
- Session movement shares `stepActorMovementMode` with client prediction.
- Momentum is separate from controlled `Velocity`:
  - platform support velocity is stored in `SupportVelocity`,
  - jumping/walking off converts support velocity into `Momentum`,
  - air drag decays momentum; ground friction throttles it,
  - ground contact zeroes downward momentum,
  - normal movement control remains active while momentum decays.
- Elevator state machine:
  - idle at waypoint 0, trip starts toward waypoint 1,
  - waits occur per waypoint; ping-pong returns to 0 and idles,
  - loop wraps from last to 0 and continues,
  - activation modes: rider landing, linked switch pulse, or auto at load.
- Carrier order matters: advance platform, carry existing riders with collision
  validation, move actors normally, resolve dynamic box collision, then update
  support/rider sets and activation.
- When an actor lands on a platform, cancel vertical momentum/velocity into the
  platform but retain horizontal momentum; platform support is reapplied each
  tick while standing.
- If a carrier move would push a rider into static geometry, keep the platform
  at its old position for that tick instead of clipping/crushing.

## Portal Doors and Shooting

- Portal triggers use the aperture plane, not the outer trigger volume: an
  actor triggers when crossing within a ±0.4 m band around the door plane and
  inside the opening width/height. Level exits/sublevel doors still use volume
  triggers.
- Linked door destination is the linked door's `exit_position`/`exit_rotation`.
  `link` and one-way `target_position` are mutually exclusive; a linked target
  must define `exit_position`.
- Teleport facing uses `session.TransformPortalDirection` (right/forward axes
  invert, up stays up):
  - straight entry along `-sourceNormal` exits along `+exitForward`,
  - diagonal angles are preserved relative to the portal frame.
- The same transform maps portal-view cameras and hitscan/bullet segments.
- Portal shots cross only when the opening is nearer than world/target hits;
  up to 4 portal jumps per shot. Entry offset is mapped onto the destination
  gateway so beams are not collapsed to the exit center.
- Hitscan emits `EventShot` for the first segment and `EventShotBeam` for
  continuation segments. Only `EventShot` triggers muzzle flash/fire audio;
  continuation events are still LAN-replicated and drive beams/impacts.
- Portal exit gateways must sit outside door triggers to avoid immediate
  teleport loops; source cooldown is only a safety net.

## Portal Rendering

- Portal camera transform must match movement/bullet transform exactly. For a
  view camera, map camera position/forward/up from source aperture into exit
  gateway frame.
- Do not use a moving near plane to hide geometry behind the exit. Keep near at
  `0.05` and use a world-space destination-gateway clip plane:
  keep `dot(exitForward, worldPos) + plane.w >= 0`.
  Apply the clip plane to mesh, skinned, blood, FX, portal, and shimmer shaders.
- Current renderer cannot reliably sample a freshly rendered target in another
  render pass in the same command buffer. Portal views are therefore submitted
  and waited on children-first, then main renders and samples depth-1 views.
  Trying to render views and main in one command buffer produced black portal
  targets despite memory/image barriers.
- Each recursive view uses its own target index and UBO/material descriptors.
  When target count grows, portal descriptor variants are rebuilt.
- Portal view graph is expanded breadth-first with `portalMaxDepth=12` and
  `portalMaxViews=12`. Depth-first expansion at depth 12 let one cyclic chain
  consume the whole budget and turned siblings into shimmer planes; avoid that.
- A portal surface with no child view due depth/budget is drawn with the
  shimmer pipeline. Shimmer does not require portal materials/targets; even with
  zero recursive views it must render (do not gate surface drawing solely on
  `materialsOK`).
- Portal-surface sampling uses the current render target's width/height for
  screen UV and rim, not main window extents. Nested views render at half
  resolution, so using main dimensions samples the wrong region.
- Portal surfaces are drawn in portal views too. Skipping them makes nested
  doorways show raw geometry behind the frame instead of their destination.
- View-dependent FX must be rebuilt per camera:
  - decals are sorted back-to-front using camera position,
  - particle/billboard quads use camera right/up,
  - beams/scorch decals stay world-space,
  - blood decals need the view's depth descriptor,
  - FX push constants include the view clip plane.
- Local first-person Keen/gun are `portalOnly` instances: skipped in main and
  shadow passes, drawn in portal views; no blob shadow for them.
- Portal views still disable main sun shadow cascades; lighting, fog, sky,
  lights, blood, and FX are evaluated per view.
- Portal surface transparency/alpha sorting is not used; portal quads are
  opaque depth-tested surfaces at apertures.

## Levels, Entities, and Editor

- Strict JSON decoding rejects unknown fields. Entity schemas live in
  `levels/entities.go`; validation, editor, loader, session, and levelcheck all
  go through the same registry.
- `rules.pogo_allowed` and `rules.runtime` are required; no implicit defaults.
- Editor placement is camera + wheel-distance + grid snapping; keep ghost,
  hover, and actual placement on the same snapped helper.
- Editor validation runs on a copy of the whole level before commit; preserve
  this to avoid partially applied invalid edits.
- Elevator editor fields: waypoint 1 uses target X/Y/Z, further waypoints use
  `X,Y,Z;X,Y,Z`; JSON supports per-waypoint waits.
- Portal editor fields: link overrides/ignores stale one-way target fields;
  default door placement starts as a one-way target at its own position and can
  be linked/edited afterward.
- Level library resolves `levels/data` (or `GOKEEN_LEVELS_DIR`) first, embedded
  copies second; filenames and level IDs must match and use lowercase names.
- Test levels cover arena/arena_duel_test, co-op, campaign, portal doors, and
  elevator momentum; `gokeen-levelcheck` scans every JSON in the level
  directory.

## Aiming and Third-Person Crosshair

- Third-person human commands carry the camera crosshair ray (`HasAimRay`,
  `AimOrigin`, `AimDirection`). `fireHitscan` resolves the world/actor point
  under the crosshair and converges the actor-eye shot toward it, while
  first-person rays remain the actor eye/forward ray.
- `EncodeInput`/`DecodeInput` use a 56-byte packet carrying the aim origin and
  direction; protocol version 11 adds Vorticon variants, robot plasma, and combat events.

## LAN and Snapshots

- Protocol changes affect `game/netplay/protocol.go` encode + decode +
  event type code + vector count symmetrically. Snapshot layout:
  header/scores → actors → elevators → events.
- Snapshot actors carry momentum/shared fields needed for prediction; elevator
  views carry point/velocity/size/state (IDs are index-stable from level).
- Event teleport carries `Point` and `Direction` (6 vectors) so clients
  reorient the camera; `EventShotBeam` carries all 12 vectors like `EventShot`.
- Remote actor interpolation must not interpolate across respawns/teleports;
  local prediction reconciles snapshots and replays unacknowledged inputs.
- LAN host/client/discovery tests require host firewall to allow loopback/LAN
  traffic in some environments; use the test suite once firewall is disabled.
- Hosts currently ignore live level/sublevel transitions and only transfer the
  start level document.

## Assets and Audio

- All authored geometry is sourced from raw `.blend` files under repository
  `assets/`; `source/assets/` contains style JSON, generated audio WAV sources,
  and the embedded pack only. Never add loose glTF/bin/PNG/texture mirrors.
- `toolchain/assetconv` builds the pack from an empty `assets.Pack`; `assetconv`,
  `assetimport`, and `blenderasset` enforce asset-class lint profiles
  (enemy/character/item/prop/block) and manifest IDs/metadata.
- `source/assets/pack/gokeen.sha256` is the golden pack hash checked by tests
  and `assetcheck`; `make packcheck` rebuilds and byte-compares the pack.
- `make lint` runs gorify directly and fails on any diagnostic; there is no
  baseline bypass.
- `source/assets/<style>/assets.json` is generated for audio sources only; raw
  `.blend` source manifests are generated under `assets/manifests/`.
- Skinned clips/rigs are applied through `engine/animations`; locomotion rigs
  derive foot planting/body motion from speed and phase.
- Headless asset inspection uses `source/build/gokeen-showcase` /
  `tools/capture_showcase.py` with `vulkan.NewHeadless` offscreen targets and
  PNG readback. Never add windowed SDL/mouse capture to the showcase helper.
- Keen is one canonical generated asset
  (`assets/characters/keen/keen_skinned.blend`, `shared/mesh/character/keen_skinned`)
  with layered body/outfit meshes and a single material set. Team/armor variants
  belong in separate assets rather than duplicated base models. The character
  profile uses `tools/blender/generate_keen.py`; do not reintroduce legacy
  `keen_pogo`, `keen_dead`, or static duplicate blends.
- Material runtime IDs referenced by style files (for example
  `arena/material/tile/floor` and keen1 style materials) are preserved via
  explicit manifest `id` fields.
- Runtime-generated solid boxes for portals/elevators and compiled tile meshes
  are separate from pack assets; keycard doors/items are real raw `.blend`
  assets (`shared/mesh/door/keycard_<a-h>`,
  `shared/mesh/item/keycard_<a-h>`) with packed textures.
- The raw SGA OTF under `assets/fonts/standard_galactic_alphabet/` is the only
  approved non-Blender raw asset; keep `license.txt` and `readme.txt` beside it.
  Regenerate `source/engine/ui/galacticGlyphRows.go` with
  `make generate-font`; door/card symbol art must come from the OTF through the
  generator, not hand-drawn substitutes.
- Keycards A-H map to legacy key bits/colors: A=yellow, B=red, C=green,
  D=blue, E=magenta, F=orange, G=brown, H=cyan. Keys are still consumed on
  opening one matching door. Snapshot key-door/pickup state uses authored IDs
  (protocol version 9).
- FX atlas/blood atlas are generated in `engine/fx`, not pack textures.

## Platform, Input, and Lifecycle

- Mouse capture uses relative mode; release on ESC/quit/window close/signals
  with cursor re-centering inside the safe monitor intersection. Avoid
  `SDL_ShowCursor(DISABLE)`-style global hiding.
- Fullscreen/resize recreates swapchain/post/FX/blood/portal targets and portal
  command buffer; portal view buffers persist until shutdown.
- Vulkan resource destruction order matters: destroy scene, UI, FX, blood, sky,
  portal, post, shadow, pipelines/layouts/pools/buffers before device.
- Fixed-step simulation runs at 120 Hz; presentation may interpolate/animate at
  frame rate. Always advance simulation/FX state before building camera/portal
  frame data.
