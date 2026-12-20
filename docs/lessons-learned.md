# GoKeen Lessons Learned and Pitfalls

This document records hard-won implementation details, traps, and caveats from
the legacy backport and the Go/SDL2/Vulkan implementation. Read it before
changing asset conversion, skeleton handling, coordinates, or the Vulkan bridge.

---

## 1. Legacy B3D / Blitz3D

### 1.1 Endianness

- B3D is little-endian.
- 3DS is also little-endian. The original planning notes incorrectly called
  3DS big-endian; the working parser and real-file tests use little-endian.
- Do not infer endianness from the chunk-ID byte order alone. The 3DS main
  chunk starts with bytes `4D 4D`; the following length is little-endian.

### 1.2 Materials are per TRIS, not per MESH

A B3D `MESH` chunk has a master brush ID which is often `-1`. The actual
material assignment comes from each `TRIS` chunk's brush ID.

Consequence:

- Parse every `TRIS` group and resolve its brush.
- Do not assume the `MESH` brush applies to all triangles.
- Splitting static geometry into submeshes by brush is required for correct
  materials and lightmaps.

### 1.3 Lightmaps and layered materials

Legacy Level 1 uses:

- multiple UV sets,
- texture flag `0x10000` for the second UV set,
- texture blend `5` (`BLEND_MULTIPLY2`) for baked lightmaps,
- brush texture layers where the lightmap can live at a nonzero layer index.

Consequence:

- Preserve every brush layer, its texture, UV set, blend mode, and flags.
- The runtime currently supports base + lightmap; more layers are preserved but
  not rendered yet.
- Missing lightmaps such as `map2b_lm.bmp` need a deterministic fallback.

### 1.4 Quaternion convention is not Hamilton-standard

Blitz3D's `Quat` multiplication and rotation use a convention opposite to the
engine's standard Hamilton quaternions. Loading B3D quaternion values directly
produces inverted bone rotations.

Correct B3D-to-engine conversion:

1. Convert Blitz3D quaternion `(w,x,y,z)` to engine convention:
   `(w, -x, -y, -z)`.
2. Apply the engine's Z mirror (if used): `(w, -x, -y, z)` again, which becomes
   `(w, x, y, -z)` relative to the B3D source.

Symptom of getting this wrong:

- arms and legs swing sideways instead of front/back,
- poses collapse or look broken,
- head tilt is inverted.

### 1.5 Bone weights and the hidden mesh root bone

Blitz3D appends the mesh itself at index `0` of the animation bone list before
calling `createBones()`. B3D `BONE` chunks index the remaining bones starting
after that mesh root.

Consequences:

- Vertex weights may be absent for some vertices.
- Blitz3D renders unweighted vertices with **bone 0**, the mesh root.
- If unweighted vertices are left with all-zero weights in a GPU skinning
  shader, they collapse to the origin and create holes in the model.

Fix:

- Assign unweighted vertices to skeleton bone 0 with weight 1.
- Normalize the selected top four weights.
- Keep the mesh/root node as bone 0 so the root transform and attachment math
  remain valid.

### 1.6 Skeleton hierarchy and attachment points

- Include the mesh root and intermediate (non-BONE) nodes in the skeleton when
  possible. This preserves hand/head parent transforms and attachment points.
- Map B3D BONE weight indices to skeleton indices explicitly; do not assume the
  BONE order equals the complete node order.
- Use `HandR` for the gun once the skeleton conversion is correct.

### 1.7 Animation data

- Each Keen/Yorp B3D file contains its own animation sequence.
- B3D `ANIM.FPS` is often `0`; fall back to a sane rate (the importer uses 30).
- The base file's node local transforms form the bind pose.
- Clip keys override local transforms; positions, scales, and quaternions all
  need coordinate conversion.
- `KeenDie.b3d` uses a different `ROOT` + `joint1..5` rig. Mapping its nodes by
  name onto the KeenWalk skeleton produces no tracks; retarget the local joint
  deltas manually (see 1.11).
- There is no animation blending/transition controller yet.

### 1.8 Units and scales differ wildly

- B3D Keen/Yorp models are roughly 60-100 units tall.
- The static 3DS Keen model is roughly 3.8 units tall.
- Do not use one model-space scale for all sources.
- The runtime scales the skinned Keen model by about `0.036` and offsets its
  feet to the controller position.

### 1.9 Coordinate conversion and winding

- The engine uses right-handed, Y-up, `-Z` forward.
- B3D content is mirrored during import (Z is negated).
- Mirroring reverses triangle winding; static geometry must reverse its index
  order.
- Skinned geometry also requires the skeleton local transforms to be converted
  consistently. Conjugating each local transform with the mirror is the reliable
  approach.
- 3DS content is first converted with a Y/Z axis swap (Blitz3D's 3DS conversion
  matrix), then mirrored for the engine. The combined transform has positive
  determinant, so its winding handling differs from B3D.

### 1.10 KeenPogo is a static 3DS pose, not a rig

- The legacy executable loads `items\pogo.3ds` for the pogo pickup and
  `Keen3f\keenjump.b3d` for the jump; it does not load `KeenPogo.3ds`.
- `KeenPogo.3ds` is nevertheless a useful authored Keen-on-pogo pose with the
  pogo stick included.
- It has no bones. To backport it correctly, skin it to the labelled `skel_keen`:
  map materials/objects to bones (`Helmet`/`Face`/`Skin` to `Head`, `Hand` by
  side to `HandL`/`HandR`, `Watch` to `WristR`, `Shoe` by side to `FootL`/`FootR`,
  body materials to the pelvis/spine chain, pogo materials to a root-child
  `Pogo` bone).
- 3DS Keen units are about 24.5x smaller than B3D Keen units. Align the pogo mesh
  into B3D space with a uniform scale and translation before skinning.
- The pogo mesh is authored in the pogo pose, so do not play the walk/jump clips
  on it. Use an empty bind-pose clip so the feet stay planted; the hands stay on
  the handle.
- The pogo stick bottom is about 1.0 m below the feet at runtime scale. Place the
  mesh so its bounds' minimum Y is at the player position, and raise the camera
  target while deployed.

### 1.11 KeenDie is a squash shell, not a full-body rig

- `KeenDie.b3d` contains only the head/helmet/face/skin shell and shoes; it has
  no torso, arms, jeans, shirt, or watch groups.
- Its rig is `ROOT` -> `joint1` -> `joint2` -> `joint3` plus
  `joint1` -> `joint4` -> `joint5`. Vertices weighted to `joint2`/`joint4` are
  the shoes/feet; unweighted vertices bind to the mesh root, matching Blitz3D's
  `bones[0]` rule in `loader_b3d.cpp`/`surface.cpp`.
- The legacy animation only keys `joint1`, `joint2`, `joint4`, and the unweighted
  head/body does not move. Treat the mesh as a squashed death pose, not a
  full-body death animation.
- Retarget the rotation deltas rather than copying absolute local quaternions:
  `delta = srcBind^-1 * srcKey`, then `dstKey = dstBind * delta`.
- Geometry mapping used by the importer:

  | Legacy joint | Labelled bone |
  |---|---|
  | `joint1` | `PelvisC` |
  | `joint2` | `AnkleR` |
  | `joint3` | `FootR` |
  | `joint4` | `AnkleL` |
  | `joint5` | `FootL` |

- The legacy head-to-feet span is about 30% of the standing Keen span. Apply the
  Y squash to `ShoulderC`; `Head` is a child, so inverse-scale `Head` Y by
  `1/0.30` to keep the helmet/head at its original size.
- Squashing below `ShoulderC` also lifts the feet. Lower the model by
  `(1-squash) * (ShoulderC world Y - mesh min Y)` so the feet stay grounded.
- Keep the legacy `player_keen_dead` mesh/skeleton in the pack for verification;
  rendering the normal labelled Keen with the retargeted clip and squash avoids
  the missing torso.

### 1.12 Texture paths

Legacy paths include Windows drive paths, relative `../../..` paths, mixed case,
and basenames that exist in multiple folders.

- Resolve exact relative path first.
- Then resolve case-insensitive relative path.
- Then resolve by lowercase basename.
- Report ambiguous matches.
- Provide a fallback checker/average-color texture for missing files.

---

## 2. Asset Pipeline

- All runtime and editable source assets live under `source/`; nothing
  outside that tree is referenced by the game or source manifests.
- Editable source assets are glTF/PNG/WAV/JSON; the runtime uses the generated
  `.gkp` pack embedded with `go:embed`.
- See `assets.md` for the canonical layout. Source assets are grouped under
  `source/assets/common/` (shared asset set, style id `shared`),
  `source/assets/arena/` (first style asset set), and `source/assets/keen1/`
  (backported Keen 1 style set, label `"Keen 1: Marooned on Mars"`).
- Every leaf asset uses
  `<asset-set>/<category>/<asset-name>/<asset-name>.{gltf,bin}` with
  `textures/<asset-name><N>.png` starting at `1`. Only textures are numbered;
  mesh files keep the unnumbered asset basename. Regenerate rather than
  hand-renaming; the exporter clears and rewrites each asset's `textures/`
  directory to avoid stale files.
- Arena visuals are split by asset (`blocks/floor`, `blocks/wall`, ... and
  `props/light-cool`, `props/skyline`, ...), not kept as one combined mesh.
  Visual-only props are marked non-visible/non-collidable via geometry entries
  and must never enter the collision mesh.
- Generated packs are deterministic and content-hashed. Keep the writer sorted
  by asset ID.
- The source manifest does not currently include the runtime-only skinned mesh
  because skinned glTF export is not implemented. Asset checks must not assume
  every pack mesh has a glTF source.
- `make generate` runs both asset conversion and shader compilation. Without
  `glslc`, shader generation fails.
- `go generate ./assets ./shaders` regenerates pack/sources from the existing
  source pack and procedurally authored content without external asset paths.
- The `.dat` header/record layout is only partially decoded. Do not claim full
  legacy entity recovery yet; Level 1 exit and pickups are authored JSON.

---

## 3. Go + cgo + Vulkan

### 3.1 cgo pointer rules

Passing a Go struct pointer to C is only safe when the Go memory does not
contain Go pointers. Vulkan structs commonly contain nested pointers.

Symptom:

```text
panic: runtime error: argument of cgo function has Go pointer to unpinned Go pointer
```

Rule of thumb:

- Keep nested Vulkan struct setup in the C bridge (`bridge.c`).
- Pass primitives, handles, and flat Go arrays to C.
- Do not construct `Vk*CreateInfo` structs in Go when they point to Go slices or
  other Go structs.
- If C needs an array of pointers, allocate it with `C.malloc`.

### 3.2 Vulkan handles are not uniformly integer-like

- Some handles are pointer types in cgo (`VkDevice`, `VkSemaphore`, `VkFence`,
  `VkSurfaceKHR`, `VkSwapchainKHR`, etc.).
- Compare them with `nil`, not `0`.
- SDL surface creation returns an opaque pointer; keep the conversion in the C
  bridge instead of round-tripping through `uintptr`.

### 3.3 Vulkan setup details

- The swapchain needs a depth attachment and a render pass that clears depth.
- Vulkan NDC uses Y-down and depth `[0,1]`; the projection flips Y.
- Resize must destroy and recreate framebuffers, depth resources, swapchain,
  and command buffers.
- Command buffers are reset per frame; do not record one clear-only frame and
  reuse it forever.
- Use separate descriptor pools or enough capacity when adding bone palette
  descriptors; per-instance bone sets consume uniform-buffer descriptors.
- Bone palettes use a second descriptor set and a separate pipeline layout.
- The skinned vertex shader expects 64-byte vertices with JOINTS_0/WEIGHTS_0.
- sRGB swapchain output is used directly; there is no HDR/tone-mapping pass yet.

### 3.4 Shader generation

- SPIR-V is generated by `glslc` and embedded.
- Keep `shaders/*.vert`, `shaders/*.frag`, and `shaders/generated/*.spv` in sync.
- The static and skinned pipelines share the fragment shader but use different
  vertex shaders.

---

## 4. Math and Camera

- Camera yaw convention: forward = `(sin(yaw), 0, -cos(yaw))`.
- A model using `QFromAxisAngle(Y, yaw)` turns opposite to the camera. The
  character model must use `-yaw` for its body rotation.
- Mouse-right must increase camera yaw to turn right.
- Head pitch required an inverted sign relative to camera pitch because of the
  head bone's local axes.
- The skin matrix is `animatedWorld * inverseBind`; the model matrix is applied
  after skinning.
- Do not apply runtime model scale to bone-space attachment offsets twice.

---

## 5. Gameplay and Physics

- The capsule controller is a conservative depenetration implementation, not a
  full continuous collision solver.
- Current gaps: step-up, slope handling, camera spring-arm collision, precise
  ledge behavior.
- Ground detection uses a short downward ray and accepts normals with
  `Y > 0.5`.
- The fixed-step clock exists but the runtime still uses variable frame delta.
  This is a known inconsistency.
- Pogo ownership (`PogoEnabled`) and deployment (`PogoDeployed`) are separate.
  The pickup grants ownership only; Ctrl toggles deployment when owned. Space is
  the sole bounce input; pogo uses `PogoSpeed` when deployed and `JumpSpeed`
  otherwise.
- The runtime swaps to `player_keen_pogo` while deployed. The normal skinned
  Keen and gun are hidden by zero-scale transforms.
- Death keeps the normal labelled Keen mesh and plays the retargeted `die` clip.
  The clip scales `ShoulderC` Y to 0.30 and `Head` Y to 1/0.30, so the body
  squeezes but the helmet/head stays full-size. The model is lowered to keep the
  feet grounded. The pose holds for 1.2s, then `Respawn()` runs and health is
  restored. There is no game-over state when lives reach zero.
- Projectiles are separate moving entities, not hitscan tracers. They consume
  ammo, collide with geometry/enemies, and stun Yorps.
- The gun is attached to `HandR`, but the grip offset is still manually tuned.
- Exit triggers use a forgiving horizontal radius and vertical range because
  the exact legacy trigger volume is not recovered.
- Level 1 has placeholder pickups near spawn and a B3D-derived exit. Levels 2/5
  and the map still need authored entity placement.

---

## 6. SDL / Cursor Lifecycle

- Relative mouse mode hides the cursor; do not additionally call
  `SDL_ShowCursor(SDL_DISABLE)` for capture. That makes restoration harder.
- On release:
  - disable relative mode,
  - clear window/mouse grabs,
  - set the system arrow cursor,
  - show the cursor,
  - pump events.
- ESC, window close, SIGINT, and SIGTERM all need to release the mouse.
- Keep an `atexit` fallback, but guard it with an “SDL still active” flag so it
  does not call SDL after `SDL_Quit`.
- On Wayland compositors, cursor warping/visibility can still be compositor
  dependent; verify on the target desktop.

---

## 7. Verification Practices

- Run `make generate` after touching shaders, importer, or level JSON.
- Run:
  - `go test -count=1 ./...`
  - `go vet ./...`
  - `make assetcheck`
  - `make levelcheck`
- Visual checks matter for:
  - skeleton orientation and limb motion,
  - gun hand attachment,
  - projectile visibility,
  - cursor release,
  - material/lightmap appearance.
- Automated renderer screenshot testing is still pending.
- `gokeen -spawn-at-exit -frames 5` verifies the Level 1 -> Level 2 transition.
- `gokeen -autofire` is the quickest moving-projectile/gun visual check.

---

## 8. Practice Arena, Session, and Navigation

- Level rules are explicit: format version 3 requires a `rules` object and a
  `pogo_allowed` key. Do not reintroduce implicit defaults in loaders or debug
  flags; pickups and controller modifiers must consult the rule.
- Arena geometry is generated from sorted box/ramp brushes in
  `tools/content/arena`; regenerate the pack/level with `go generate ./assets`
  after changing the layout. Do not hand-edit imported arena glTF.
- The session uses one `Command` shape for humans and bots. Avoid adding
  gameplay paths that read SDL input directly or assume a single global player.
- Actor collision is horizontal between vertical capsule spans while the spans
  overlap, weighted by inverse mass, followed by static re-projection with
  `ResolveCapsule`. Do not drop the re-projection step or actors can be pushed
  through thin walls.
- The navigation grid samples stacked surfaces (floor under roof, roof above)
  and rejects nodes with capsule contacts. Ramp nodes need a small clearance
  lift because a large capsule's rounded bottom touches a slope earlier than a
  small one; without it a Garg-sized profile has no ramp nodes at all.
- Spawn markers are rotated through rather than always choosing the farthest
  point, otherwise tunnel entrances are never used and bots spend most of a
  match walking from the nest.
- First-person viewmodel/crosshair objects are kept closer than the player
  capsule radius so the current single-pass depth renderer does not clip them
  into nearby walls. A dedicated overlay/UI depth pass is still planned.
- Temporary automation with `xdotool` must account for the spawn alcove:
  walking straight toward the center hits the spawn-screen wall, and the
  terrace cover crate narrows the route beside it.

## 9. UI, Menus, and LAN

- Vulkan NDC y=-1 is the top of the framebuffer. UI pixel coordinates with a
  top-left origin must convert as `y_ndc = y/height*2 - 1`; the opposite sign
  flips both layout and text upside down.
- The bitmap font atlas uses 8x8 cells for 5x7 glyphs. Inset glyph UVs by half
  a texel (or otherwise avoid sampling cell boundaries); linear filtering will
  bleed the neighbouring glyph into the edge of the last character.
- `ReleaseMouse` warps the cursor to the window centre. Never call it every
  frame in a menu loop: it makes the pointer unclickable except at the centre.
  Call it on entering a menu/overlay or leaving gameplay, not while polling.
- SDL reports the OS-scaled window size (for example 1920x1055) in resize
  events and mouse coordinates in that same pixel space. UI layouts must be
  computed from the renderer extent every frame, not from a fixed 1280x720.
- Menus can receive multiple key events in one poll. `pressed()` currently
  answers whether a key appeared at all in that frame; if rapid repeat input
  needs exact counts, aggregate key counts rather than booleans.
- The host sends its discovery beacon to both the LAN broadcast address and
  loopback so a client on the same machine can find it. Collapse duplicate
  beacons by server identity and prefer the non-loopback address.
- A disconnected LAN client must have its session command explicitly zeroed;
  merely skipping `SetCommand` leaves the last held movement/fire command
  active in the authoritative session.
- LAN snapshots are intentionally below one MTU and use a token carried in the
  TCP welcome. The token is not a security boundary (LAN trust model), but it
  prevents stale datagrams from another session being accepted by mistake.
- Client prediction must call the same movement kernel as the host
  (`session.stepActorMovement` via `session.Predictor`); duplicating movement
  constants in the client silently creates permanent reconciliation error.
  `Predictor` intentionally ignores remote actors and weapons, so collisions
  and shots still correct through snapshots.
- Reconciliation uses the host's acknowledged input sequence carried in every
  snapshot. Drop pending inputs `<= ackSeq`, reset to the authoritative local
  actor, then replay the rest at 120 Hz. A client that replays from the wrong
  base or forgets to drop acked inputs will oscillate backward.
- Interpolate remote actors only when both snapshots are alive, share
  kind/team/owner, and are within a teleport threshold (currently 8 m).
  Respawns otherwise smear actors across the map for 50 ms.
- The local actor must stay on predicted/latest state; interpolating the
  player's own camera 50 ms behind makes movement feel delayed. Remote actors
  can use the delayed interpolation clock without affecting input latency.
- Gameplay events ride inside snapshot datagrams. They are capped (currently
  12 most recent per snapshot) so a burst of shots/hits cannot grow the
  datagram past one MTU; authoritative score/health still converges through
  the snapshot even if an older event is dropped.
- Remote Keen actors are real skinned instances. If two humans share a spawn
  marker (or are aligned along the first-person view), one player's model
  fills the other player's camera; side-by-side spawn markers avoid this.
- Host pause currently stops the authoritative simulation for everyone. Do
  not describe the pause overlay as local-only for a host.

## 10. Audio, FX, and Lighting

- SDL audio is opened with an exact 48 kHz signed-16 stereo format and
  `SDL_QueueAudio`. The mixer goroutine must keep ~50 ms buffered; the audio
  device may be unavailable on headless machines and must never block startup.
- Synthesized clips need short edge fades; otherwise every shot/voice starts
  and ends with an audible click. The generator normalizes each clip and then
  applies fades.
- Spatial panning uses the listener's horizontal forward/right basis, not the
  camera's pitched forward vector, so looking up/down does not move sounds
  between ears.
- Ambient monster vocals are rate-limited authoritative session events, not
  client-local random timers, so solo, host, and LAN clients stay consistent.
- FX pipelines render after skinned meshes with depth test on and depth write
  off: alpha decals/blood and additive beams/flashes both respect geometry.
  The atlas uses 0.5 texel insets to avoid bilinear bleed into neighbouring
  cells.
- Blood decals need a surface normal and a raycast onto the collision mesh.
  `EventShot` now carries the world-hit normal; death splats use downward rays
  near the death position and are capped/faded by the decal ring buffer.
- The 32-light scene UBO adds 2048 bytes; vertex shaders may keep declaring
  only the leading fields because the descriptor range is `VK_WHOLE_SIZE`, but
  fragment shaders using lights must match the Go struct layout exactly.
- Mesh/skinned push constants grew to 112 bytes (added `emissive`). Any new
  pipeline using the mesh layout must update C `push.size` and the GLSL block
  together.
- The arena collision mesh and visual mesh are now built separately so lamp
  fixtures and skyline towers can be visual-only. Never add playable-height
  decorative geometry without collision.
- Emissive materials add color directly in the fragment shader; values above
  1.0 are currently clamped by the sRGB swapchain. True bloom waits on the HDR
  offscreen target.

## 11. High-Risk Areas for Future Work

1. Changing quaternion conversion without re-checking walk animation and
   attachment points.
2. Introducing skinned glTF export or animation blending without preserving the
   Blitz3D bind-pose convention.
3. Changing cgo struct ownership and reintroducing nested Go pointers.
4. Moving to a fixed-step runtime without updating animation, camera, and
   projectile time handling.
5. Adding per-instance effects without expanding descriptor pools or moving to
   dynamic/storage-buffer descriptors.
6. Recovering `.dat` semantics without validating against level bounds and
   walkable surfaces.
7. Adding more Vulkan pipelines without depth, alpha, and pipeline-layout
   consistency checks.

## 12. Level Editing and Gameplay Entities

- `levels.GridSize` is the single fixed world grid dimension (1.0 m). Do not
  reintroduce per-level grid sizes or editor grid cycling: level JSON spatial
  fields, trigger volumes, tile cells, arena primitives, and imported B3D
  geometry meshes must all conform. `gokeen-levelcheck` verifies mesh vertices
  are on-grid.
- Tile positions are the minimum grid corner of a 1x1x1 cell. `snapVec` floors
  to the cell minimum so the hovered cell, placement ghost, and placed tile
  occupy exactly the same block.
- Light tiles are transparent by default (point light only, no mesh/collision);
  the visible variant renders a visual-only emissive 1x1x1 cube using the arena
  lamp material. Never add light tiles to the collision mesh. Solid and light
  tiles share cells, so editor placement must only replace a tile of the same
  category (solid replaces solid, light replaces light).
- Asset sources are grouped under `source/assets/common/` (shared style
  assets), `source/assets/arena/` (first style asset set), and
  `source/assets/keen1/` (Keen 1 style asset set) by
  `<category>/<asset-name>/`; canonical IDs are
  `<style>/<kind>/<category>/<name>`. Do not add flat/legacy IDs, manifest v1
  files, or paths outside `source/`; update generators/tests directly. Every
  level must declare `style`, and tile/light materials are resolved through
  the pack style chain (`TileMaterial`/`LightMaterial`), never hardcoded arena
  material IDs.
- Legacy imported level meshes are grid-snapped and compacted in
  `gokeen-assetconv` (`SnapMeshToGrid`); degenerate triangles are dropped and
  used vertices remapped. Regenerate the pack/sources with `go generate ./assets`
  after changing the grid or importer.
- `rules.runtime` (`session` or `legacy`) is required alongside
  `rules.pogo_allowed`; update every generator/importer and test fixture when
  adding required rule fields.
- `levels.Library` is the single resolution path for runtime levels: disk
  `levels/data/<id>.json` first, embedded fallback second. Keep the file name
  and JSON `id` identical (`ValidLevelName` enforces lowercase/digits/`_`/`-`).
- Editor placement intentionally uses camera + mouse-wheel distance + 3D grid
  snapping instead of cursor raycasting; keep the hovered tile, ghost preview,
  and actual spawn math on the same `snappedPlacement()` helper. Plain wheel is
  place distance; `Shift+wheel` cycles the palette entity type. Palette order
  and preview size/color metadata come from `editorPalette()`/`editorEntityMeta`
  so the sidebar, hotkeys, and ghost preview stay consistent.
- Session doors/checkpoints are trigger volumes centred on the entity position
  plus optional `offset`; transport doors use edge detection plus arrival-door
  cooldown to prevent ping-pong teleports. Checkpoint state is per actor.
- Keen mechanics layering: `hazard` tiles are rendered full-cell but excluded
  from static collision; `platform` is a collision/visual slab in the top
  quarter of its cell; `pole` renders as a narrow visual-only shaft and is
  climbed via `Command.Climb` (encoded as input flag bits 8/16 for up/down).
  Keycard doors block the actor's capsule AABB and consume the matching key bit
  on entry; switches are edge-triggered volumes linked to key doors or
  elevators; elevators carry actors standing on their top surface before
  movement and provide dynamic ground support afterward. Hazard tiles kill
  actors outside spawn protection and schedule a respawn.
- After any playtest or level transition, `UploadScene` resets renderer
  instances; editor overlays are UI-projected so only the camera/input state
  needs restoring.

## Shadow orthographic projection handedness

`OrthographicRH` must map right-handed view-space `-Z` depths to Vulkan NDC
`[0, 1]` by negating both the Z scale and the Y axis (matching
`PerspectiveRH`'s Y flip). A right-handed ortho built like an OpenGL/LH matrix
produced negative NDC depths in the shadow pass, clipping all shadow casters
and silently disabling sun shadows. Keep an explicit unit test for near/far
depth range and Y flip.

## Cascaded shadow map details

Use separate cascade depth images/samplers rather than one shared sampler when
cascades have different resolutions (2048/1024/512). Pass per-cascade texel
sizes and biases in the scene UBO, blend adjacent cascades over a narrow band
around split depths, and snap each cascade's light-space bounds to texel
increments to reduce shimmer. Keep actor blob shadows as a fallback outside
cascade coverage or when shadows are disabled; avoid clearing the per-frame
blob list in paused render paths so paused frames keep their grounding.
