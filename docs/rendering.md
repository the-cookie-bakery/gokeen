# GoKeen Rendering

## Renderer Overview

`engine/renderers/vulkan` is a direct cgo Vulkan renderer. The runtime owns
the camera, scene, instances, FX buffers, UI batch, and portal frame data; the
renderer records GPU passes each frame.

Coordinate convention: right-handed, Y up, `-Z` forward, metres, column-major
matrices, Vulkan NDC depth `[0,1]`, Y flip handled in projection matrices.

### Frame Passes

1. **Shadow cascades** (main view): three directional-sun cascades with
   static/skinned shadow pipelines.
2. **Portal destination views**: recursive offscreen HDR scene pass
   (sky/static/instances/skinned/portal surfaces/blood/FX) per view target.
3. **Main scene pass**: scene HDR target (`RGBA16F`) + depth; sky, static
   meshes, dynamic mesh instances, skinned meshes, portal surfaces, blood.
4. **Main FX pass**: alpha and additive FX into the scene target with depth
   testing/soft-depth behavior.
5. **Post pass**: SSAO (half-res 12-tap + blur), half-res bloom (bright,
   downsample blur chain, upsample), composite with exposure/ACES/FXAA/vignette
   to sRGB swapchain.
6. **UI pass**: alpha-blended 2D quads/text to the final swapchain image.

Additional render resources include cascaded shadow maps, scene/bloom/SSAO
targets, a sky pipeline, static/skinned mesh pipelines, overlay pipeline,
blood pipeline, portal surface/shimmer pipelines, FX pipelines, and portal view
targets.

### Materials and Lighting

`levels.BuildTileMeshes` batches authored variants by packed material. It
resolves opt-in neighbor joins before placement and skips internal visual
faces between complete rock/ice cubes only. Collision remains independent.
Editor silhouettes project the packed triangles into the UI batch; they do
not reproduce material lighting. Use the Vulkan showcase for finish checks.

- Blinn-Phong-style forward shading with directional sun + ambient + up to 32
  point/spot lights, fog, procedural sky, emissive materials, and lightmaps.
- Per-instance hit flash via mesh/skinned draw parameters.
- Static scene geometry is grouped by materials; runtime solid box instances
  are available for procedural doors/elevators (`AddSolidBoxInstance`).

### Shadows and AO

- Main view: three sun cascades (2048²/1024²/512²) with PCF and split blending,
  texel-snapped bounds, plus actor blob shadows in FX.
- Main view SSAO: half-resolution depth-reconstructed hemisphere SSAO + 3×3
  blur multiplied in composite.
- Portal views currently evaluate lighting/fog/sky/lights/FX/blood but **do not
  render sun shadow cascades** (cascades are main-camera fitted).

### UI

`engine/ui` builds pixel-space geometry with a combined bitmap atlas containing
the procedural default font and generated Standard Galactic Alphabet glyphs
(selectable via `Batch.Font` / `SetFont` / `TextFace`). The renderer uploads a
dynamic vertex buffer once per frame after the previous frame fence and draws
with the final sRGB UI pipeline.

The menu draws on a logical canvas of at least 1000 × 750. The input driver
maps mouse positions and clicks to that canvas. `Batch.TypeScale` snaps
glyphs to whole framebuffer pixels, and `Batch.FitLine` bounds dynamic text.
The UI shader fetches individual atlas texels to avoid filtering across cells.
`game/presentation/ui` owns the shared purple, gold and ink palette, stepped
headings, inset panels and beveled buttons used by the menu submenus, pause
screens and editor dialogs.

The menu owns a 3D title scene with a daylight sky, Mars terrain, Keen's
`watch` animation and a `wrecked` ship. To inspect all seven screens at
five resolutions, run this from the repository root with an existing
output directory:

```sh
GOKEEN_MENU_CAPTURE=/absolute/output/path go test -C source ./game/scenes/menu -run TestTitleCapture -count=1
```

## Recursive Portal Rendering

Portal rendering lives in `portal.go` with shaders `shaders/portal.*` and
`shaders/shimmer.*`; door view graph construction lives in
`source/game/shell/arena_mechanics.go`.

### Definitions

Runtime builds a portal link for every transport door with a destination:

- source aperture center = door position, yaw, width, height.
- exit gateway center = destination exit feet position + half door height,
  exit facing yaw.
- destination tint.

For any view camera, a portal destination view camera is obtained by mapping
the camera through the source aperture into the exit gateway frame:

- axes invert right/forward, up stays up;
- virtual eye = exit gateway center + transformed(eye − aperture center);
- exit view direction = transformed camera forward;
- exit image fits the source aperture with correct perspective/parallax.

The same `session.TransformPortalDirection` math is used for player direction
and portal-aware hitscan/bullets.

### View Graph and Budget

- `portalMaxDepth = 12`, `portalMaxViews = 12` (shared view budget per frame).
- Expansion is **breadth-first**:
  - all visible portal surfaces at depth 1 receive real views first,
  - then depth 2, etc., until the 12-target budget is used.
  - This prevents a cyclic portal chain from starving shallower/sibling
    portals and incorrectly turning them into shimmer planes.
- Candidate links are frustum-tested against the current view camera and sorted
  nearest-first.
- A portal surface gets a real destination view only when the view camera is on
  the portal's front side. Back-facing surfaces and surfaces with no child view
  (depth/budget exhausted) use the shimmer fallback. Backside portals still emit
  their surface quad, so the shimmer covers the opening.
- Children are flattened in postorder; each view target index is referenced by
  its parent's portal surface.

### View Submission and Synchronization

- Each recursive view is recorded and submitted to the graphics queue
  children-first; the CPU waits for completion before submitting the next view
  and finally the main frame.
- This guarantees every portal target is complete and visible when a parent
  portal surface or the main scene samples it in the same frame (the current
  renderer cannot safely sample a just-rendered target across render passes in
  one command buffer without this synchronization).
- Portal targets are allocated on demand up to the active view count; descriptor
  variants are rebuilt when the target set grows.

### Clipping

- Portal view cameras keep the normal near plane (`0.05`).
- Each view carries a world-space clip plane at its destination gateway:
  `dot(exitForward, worldPos) + plane.w >= 0` keeps geometry in front of the
  gateway and discards geometry behind it.
- Clip planes are applied consistently in:
  - static mesh and skinned shaders (`scene.clipPlane`),
  - blood decal shader (`scene.clipPlane`),
  - FX vertex/fragment push constants,
  - portal surface and shimmer push constants.
- The main view uses `(0,0,0,1)` (keep everything).
- This replaced an earlier near-plane-offset hack that sliced nearby walls and
  door frames at oblique/nested angles.

### Portal Surfaces and Shimmer Fallback

- Normal portal surfaces sample their child view target in screen space using
  the current render target dimensions (not the main window dimensions) with a
  subtle edge rim.
- Portal surfaces are drawn inside portal views, enabling recursive images.
- Fallback portals draw a bright animated white/cyan shimmer quad using
  `shaders/shimmer.*`; HDR brightness feeds bloom in main post-processing.
- Up to 4 door frames/portal surfaces per test level are visible; target count
  is budgeted dynamically.

### Per-View FX and Blood

Portal views build and upload their own view-dependent FX streams from the same
FX simulation state:

- A clone of `fx.System` is built with each virtual camera's position/right/up
  axes for `Build` and `BuildBlood`.
- Alpha decals are sorted back-to-front for that view's camera.
- Particle/billboard quads use that view's camera basis.
- World-space beams and surface-aligned scorch decals remain in world space.
- Separate per-view additive/alpha vertex buffers and blood buffers live in
  `portalState.viewBuffers`.
- FX descriptors for portal slots bind the target depth view and FX atlas;
  blood descriptors bind the target UBO and blood atlas/shadows.
- This keeps gunfire scorch decals, muzzle particles, blood, and laser beams
  oriented and depth-tested correctly through portals and nested views.

### Local Portal-Only Visuals

- The local first-person Keen body and held gun are created as normal skinned/
  mesh instances with `SetPortalOnly(true)`.
- They are skipped in the main scene/shadow passes but included in portal view
  passes, allowing the player to see themselves in a doorway reflection.
- Blob shadows for portal-only visuals are skipped.

## FX Architecture

`arena.HazardEffects` attaches burn particles to animated skeleton joints
and sizes frozen enclosures from the actor capsule and the locked pose.
Ice uses the alpha-blended shimmer box pipeline with a frost and fracture
shader in both main and portal views. `SkinnedInstance.SetTemperature`
selects frost or ember shading. Hazard block meshes reserve their unused
UV1 for animation tags and local coordinates (`levels.addHazardMesh`,
`mesh.vert`). The scene uniform's camera W supplies animation time, and
eight bite slots drive simultaneous shell closures.

`engine/fx` simulates particles, beams, decals, lights, and blood decals in
CPU memory. The atlas is procedurally generated (glow, spark, ring, smoke,
droplet, splat masks, scorch, muzzle, beam, flash, mist, gib, etc.). Blood has
a separate lit atlas/pipeline with wetness/drying and shadow/lighting support.

Main-view FX are uploaded into the primary FX buffer; portal-view FX use
per-view buffers. The FX vertex format is 44 bytes; blood vertices are 64
bytes.

## Sky and Fog

A fullscreen procedural sky pass draws gradient, sun glow, stars, and nebula
before scene geometry using inverse view-projection; fog blends geometry toward
the horizon color.

## Audio and Presentation Integration

Rendering is paired with:

- `engine/audio` spatial mixing driven by session events and local listener
  pose.
- skinned Keen/Yorp/Garg instances with animation clips and procedural
  locomotion rigs.
- local viewmodel gun, tracers, FX lights, HUD/crosshair/hit markers,
  damage/low-health/respawn/post screen effects.
- procedural solid boxes for elevator platforms and transport door frames.
- modeled keycard doors split into fixed frame/reader/slot geometry and a
  separate hinged leaf that swings open, plus floating bright-palette keycard
  pickup models, driven by session `KeyDoors()` / `Pickups()` views and
  animated on open/collect.

## Manual and Automated Verification

- Automated: package tests cover math, physics, FX build, session/portal
  mechanics, protocol round-trip, animation, UI batch, and level validation.
- Renderer: verify via smoke runs (`-frames N`) and manual visual inspection;
  there is no automated framebuffer comparison test.
- When changing portal camera/clip math, use `portal_test` and inspect:
  - initial doorway view,
  - right-side spawn-room portal (self + gunfire beams/decals),
  - nested views at diagonal angles,
  - depth/budget exhaustion shimmer planes.

## Render backend boundary

`engine/render` defines backend-neutral resource and scene contracts
(`Mesh`, `Material`, `Texture`, `Scene`, `Resources`). `game/presentation`
adapts asset-pack content and level geometry/tiles/lights into those contracts,
while `engine/renderers/vulkan` depends only on `engine/render`, mathematics,
animations, and shaders.
