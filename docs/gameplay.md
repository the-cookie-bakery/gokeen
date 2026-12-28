# GoKeen Gameplay and Level Mechanics

## Level Format (v3)

Levels are strict JSON documents. Unknown fields are rejected.

Top-level fields:

- `format_version`: must be `3`.
- `id`, `name`, `style`: identity and asset style.
- `metadata`: optional author/notes/tags.
- `environment`: ambient color, optional sun, optional fog.
- `rules`: required; `pogo_allowed` and `runtime` (currently `session`) are
  both mandatory. Optional `friendly_fire`, `spawn_protection`, and
  `shared_checkpoints` rules tune mode behavior.
- `geometry`: mesh instances with transforms and optional visibility/collision.
- `tiles`: optional 1 m grid building/gameplay tiles.
- `spawn`: fallback/player spawn position and rotation.
- `mode`: optional level mode (`arena`, `coop`, `campaign`; defaults to arena).
- `view`: optional default/allowed camera perspectives (`first_person`, `third_person`).
- `entities`: typed gameplay objects.
- `scripts`: optional embedded script modules referenced by entities.
- `lights`, `triggers`: static light/trigger definitions.

All spatial data use the global 1 m grid (`levels.GridSize = 1.0`). Positions,
trigger sizes/offsets/radii, tile positions, entity transforms, portal exits,
elevator waypoints, and imported collision mesh vertices must conform.
Explicitly visual-only geometry (`visible: true`, no collision mesh) may
retain fractional model detail, such as the exit sign, at a grid-aligned pose.
Rotations are Euler degrees `[pitch, yaw, roll]`; yaw follows
`forward = (sin(yaw), 0, -cos(yaw))`.

## Tiles

| Kind | Behaviour |
|---|---|
| `floor`, `wall`, `high`, `cover`, `tunnel` | Solid 1×1×1 block/visual collision cells |
| `ramp` | Solid ramp with 90° yaw steps |
| `hazard` | Lethal volume; kills actors outside spawn protection and schedules respawn |
| `fire` | Keen 1 flame block; lethal contact, burning corpse |
| `water` | Keen 1 freezing pool; immobilizes the actor in an ice block |
| `pat_pat` | Keen 1 purple shell; snaps shut and consumes the actor |
| `platform` | Thin solid slab in the top quarter of the cell |
| `pole` | Narrow visual-only shaft; climbable with vertical climb command |
| `light` | Transparent point light or visible emissive 1×1×1 lamp; may share a solid cell |

Tiles are compiled at runtime by `levels.BuildTileMeshes` into separate visual
and collision meshes. Light tiles feed `TileLightSources` into the renderer.

Keen 1 tiles may supply an optional `variant`, e.g.
`{"id":"span","kind":"platform","variant":"bridge_red","position":[4,8,-2]}`.
`levels.TileVariantMesh` validates the style, kind and yaw. Solid variants use
cell collision; platforms keep their top-quarter slab; narrow `cover` details
use a box around the rotated model. Without a variant the normal style
materials and procedural shapes apply. See [the kit ledger](../keen1-plan.md).

The `keen1_tileset_test` material hall contains every authored variant. Take
keycard A at spawn to enter. The `spikes`, `ice_spikes` and `icicle_hazard`
samples are live generic lethal volumes. `ice_icicle` is static trim. The
`hazard_grate` is a safe slab and `energy_strip` is a luminous fitting.

`level01` starts a ten-course campaign. From the cyan portico, climb the
purple steps to the red bridges or take the lower route past two checkpoints,
freezing water and fire. The violet summit gate leads to `level02`. From there,
take the side portals to find cards, then return through the same openings.
Some cards open other vaults. Look for the red-on-black exit sign over the
final locks. `level08` is an unarmed infiltration; use the machine housings to
stay out of sight. `level09` combines eight cards with timed jumps and a tower
climb. Defeat all four waves in `level10` to open the command gate.

Launch without arguments for **Campaign Mode → Keen 1: Marooned on Mars**.
The catalog lives in `source/game/campaign/catalog.json`. Continue restores
level-entry health, reserve ammo and score plus remaining lives. Checkpoints,
cards and pickups are local to the running course. Losing the last life ends
the run. Level Select, direct `-level` runs and editor playtests are separate
from the campaign save (`GOKEEN_CAMPAIGN_PATH` overrides its location).

Optional level rules:

- `ammo_mode: "disabled"` suppresses magazine, reserve, firing, reloading
  and ammo pickups. Campaign reserve survives the unarmed course.
- `patrol_distance`: positive integer metres along each robot spawn yaw;
  zero uses the normal free patrol.
- `encounter`: `start` and `size` define a trigger, `gate` identifies a
  `key_door`, and `waves` lists groups of Vorticon spawn IDs. Markers may
  recur across waves. Finishing the last wave opens the gate and enables
  the level exit. See `level10.json` for the four-wave example.

Start any course with `go run -C source ./cmds/gokeen -level level03` (substitute
the desired ID). `make generate-keen1-levels` replaces all ten editable JSON
files in `source/levels/data/`. See the [route and card guide](../keen1-plan.md#campaign-routes).

The three Keen 1 hazard blocks use their packed meshes for display and the
entire 1 m cell as a non-solid trigger. Spawn protection applies. Lethal
contact takes priority when an actor touches both water and a lethal tile.
Water locks the pose for two seconds. Then tap movement, jump or fire five
times before the five-second timeout. Holding a button does not count as
repeated presses. Breaking out grants 1.25 seconds of water immunity to
leave the pool. Enemies struggle automatically. Timeout kills the actor
and keeps the ice visible until respawn. LAN protocol 15 replicates the
effect, its age, crack count and the biting tile index.

## Built-in Entities

All entities are decoded through `levels.BuiltinRegistry()`.

### Landing craft

`spaceship` is a decorative entity. Its origin is at ground level, with
the nose facing engine +Z. In the editor, toggle **Wrecked** in its
properties (`"wrecked": true`) to select the damaged pose. Play and the
title scene attach fire, smoke and light to the animated engine. The
default `idle` state has no fire.

### Spawns and goals

- `keen_spawn`: player/co-op spawn. Optional `slot` 1–4 selects an explicit
  player slot; zero falls back to list order.
- `yorp_spawn`, `garg_spawn`, `robot_spawn`, `vorticon_guard_spawn`, `vorticon_grunt_spawn`,
  `vorticon_ninja_spawn`, `vorticon_woman_spawn`: bot spawn markers.
  Legacy `vorticon_spawn` markers select the guard. In authored session levels,
  each marker adds one alien in solo/playtest. `vorticon_elder_spawn` adds one
  neutral Vorticon Elder instead and is excluded from random hostile spawns.
- `checkpoint`: optional `size`/`radius`/`offset` and `save_state` (default
  true). Per-player respawn position/yaw and optionally health/magazine.
- `exit` / `level_exit`: trigger volume with `target_level`. Empty target ends
  the campaign.
- `sublevel_door`: trigger volume with `target_level`, optional `target_spawn`
  and `return_spawn`.
- `key_door`: trigger volume (default `[2, 4, 2]`, matching the 4m portal
  doorways) and `key` keycard (`a`–`h`, or color aliases `yellow`=A, `red`=B,
  `green`=C, `blue`=D, `magenta`=E, `orange`=F, `brown`=G, `cyan`=H). Blocks
  Keen capsules; carrying the matching keycard consumes it and opens that door
  permanently. Renders as a modeled keycard door with a fixed frame/reader/slot
  and a separate 2m x 4m leaf that swings open around its hinge.
- `pickup`: `item`, optional `amount`/`score`. Supported effects include
  keycards (`keycard_a`…`keycard_h` and legacy `blue_key`/`yellow_key`/etc.),
  `pogostick` (alias `pogo`, when level rules allow), `gun`, `pizza` (+25 health),
  `soda` (+10 ammo), `battery` (+10 reserve rounds), and score items
  (`lollipop`, `book`, `teddy`/`bear`, `burger`, `cake`, `chocolate`, `key`).
  A pickup's position is the bottom center of its 1×1×1 m trigger and
  rotating model. Levels containing batteries start with a full magazine and
  zero reserve instead of unlimited practice ammo, subject to campaign loadout.

### Keen's special: pogo stick

Collect the stick, then tap either Ctrl key to equip or stow it. Ownership
survives respawns within the level. With the pogo equipped, Keen automatically
bounces and cannot fire. Tap Space up to 90 ms before touchdown or during
the 75 ms contact window to reach three times ordinary jump height. Each
boost requires a fresh press. Switching equipment in mid-air preserves velocity.

To shoot during a jump, stow the pogo, fire, then re-equip before landing.
An equipped pogo absorbs the impact. Otherwise, landings above 14 m/s
relative to the supporting surface damage Keen outside spawn protection.
Hazards and falls out of the world retain their usual effects.

### Directional dodge

With Keen grounded and the pogo stowed, press either Alt key plus `W`, `A`,
`S` or `D` to roll forward, left, backward or right. Diagonals travel the
same distance. The direction locks at takeoff, so turning the camera during
a roll does not steer it. Release Alt before starting another roll.

On level ground a roll covers 4 m in 400 ms. The first 300 ms evade combat
hits: hitscan shots and plasma continue through Keen and can hit actors
behind him. The last 100 ms are vulnerable. There is an 800 ms cooldown
after recovery. Reloads can start or continue mid-roll; firing, jumping and
equipping the pogo are locked until recovery ends. Walls, closed doors,
hazards and fall damage still apply. The camera dips in first person and
keeps the horizon level in both views.

### Switches

`switch` has a trigger volume, `link`, optional `cooldown`, and `once`.
Edge-triggered when an actor enters:
- linked `key_door` opens,
- linked `elevator` starts a trip if idle.

### Elevators

`elevator` is a solid kinematic platform:

```json
{
  "type": "elevator",
  "properties": {
    "size": [2, 1, 2],
    "activation": "rider",
    "mode": "ping_pong",
    "speed": 3,
    "wait": 0.5,
    "path": [
      { "position": [8, 1, 0], "wait": 0.3 },
      { "position": [8, 4, 0], "wait": 0.8 }
    ]
  }
}
```

- The entity position plus optional offset is the resting start/center.
- `path` is an absolute grid-aligned list of platform-center waypoints with
  optional per-waypoint waits. If omitted, legacy `target_position` forms a
  single-waypoint route.
- `activation`: `rider` (default), `switch`, or `auto`.
- `mode`: `ping_pong` (default) returns to start and waits idle;
  `loop` continuously cycles once started.
- `speed` defaults to 3 when unset; waits are non-negative.
- Riders are actors supported on the top surface. The platform carries them by
  its full horizontal/vertical displacement, checks static collision, and holds
  position rather than clipping/crushing blocked riders.
- Platform side/underside collision is resolved for actors; top support is
  resolved separately.
- Support velocity is tracked while standing. Jumping transfers it into
  inherited momentum plus jump impulse; walking off transfers horizontal
  support into momentum. Air drag slowly decays momentum; ground friction
  throttles it on landing while normal movement control remains active.
- The platform keeps moving/completing its route if a rider jumps off.

### Transport / portal doors

`transport_door` is a paired or one-way portal with a visual frame and rendered
portal surface. Default trigger volume is `[2, 3, 2]`; test levels use
`[2, 4, 2]` (4 m tall) grounded at floor level.

```json
{
  "type": "transport_door",
  "transform": {
    "position": [-1, 2, 0],
    "rotation": [0, -90, 0]
  },
  "properties": {
    "size": [2, 4, 2],
    "link": "door_b",
    "exit_position": [-3, 0, 0],
    "exit_rotation": [0, -90, 0],
    "cooldown": 0.5
  }
}
```

Properties:

- `link`: other transport door ID. Entering this source portal sends the actor
  to the **linked door's** `exit_position`/`exit_rotation`.
- `target_position` (+ optional `target_rotation`): one-way direct destination.
  Mutually exclusive with `link`. Linked door targets must define
  `exit_position`.
- `exit_position`/`exit_rotation`: this door's own arrival gateway—where actors
  emerge when arriving through it. Exit is at feet position; the gateway center
  used for rendering is `exit_position.y + door height / 2`.
- A transport door with only `exit_position`/`exit_rotation` (no `link` or
  `target_position`) is an exit-only gateway. It draws its frame and shimmer
  surface but never triggers or accepts travel; this is how a one-way source →
  destination pair is authored without a reverse route.
- `cooldown`: optional source-door safety timer in seconds.

Behaviour:

- Portal doors trigger only from their front face, while the actor faces into
  the opening, and within a narrow band on the front side of the aperture
  plane. Approaching from the backside or backing through the opening does not
  teleport. Level exits/sublevel doors remain volume triggers.
- Portal surfaces are one-sided views: the front face shows the destination
  view, while the backside renders the same bright shimmer fallback used when
  the recursive view budget is exhausted. Hitscan shots likewise only cross
  portals from the front side.
- Teleport clears velocity/momentum/support state, places the actor at the
  destination exit feet position, and rotates facing through the portal pair.
  Walking straight in emerges facing away from the destination door; diagonal
  angles are preserved relative to the doorway.
- Arrival is outside destination triggers. The camera view receives the
  transformed direction through the teleport event.
- Portal view perspective uses the same source-aperture→exit-gateway transform.
  Source aperture center is the door position; destination gateway center is the
  exit feet position plus half the door height, keeping the exit camera at Keen
  eye height when the viewer's eye is at Keen eye height.

### Vorticon Elder

The Elder is a neutral character sharing Keen's non-pogo movement capsule and
traversal constants, with dodge and pogo disabled. Ten literal Keen weapon hits
kill him regardless of damage value; environmental damage does not consume
hits. Each attacker gets a separate debt equal to the hits that landed. The
latest attacker becomes his focus. He fires a telegraphed, dodgeable
shimmering-wave projectile at that focus and settles exactly one debt per wave
that damages the debtor. When the debt reaches zero he returns to friendly
patrol behavior. Patrol probes ground support and body-height clearance ahead,
turns by 45-degree steps when an edge or wall is found, and does not walk off
tiles. While neutral he periodically conjures pizza, battery, soda, chocolate,
or teddy pickups through the world harness when a host conjurer is installed.
Conjured pickups persist for the level lifetime and are removed only by
administrative reset; they do not expire. Solo/playtest scenes install the
harness conjurer for authored Elders. In `vorticon_elder_test`, an Elder test
brain first builds a bridge, conjures a pickup, and places a showcase, then
continuously expands the level with mixed floor/platform bridge segments,
decorative wall/cover/high variants, isolated landing platforms in 2x2, 3x3, and
4x4 ground footprints across jump gaps, and three-tread staircases rising one
metre per cell using floor, platform, and high tiles. Decorative expansion is
weighted toward ground tiles; wall-like variants (`high`, `cover`, `wall`,
`tunnel`) are less frequent, with `wall` and `tunnel` the rarest. The Elder is
deliberately slow: patrol uses 20% movement input, expansion walking is slower,
autonomous conjuring starts after roughly 7 seconds plus stagger and repeats
every 14 seconds, scripted initial actions are spaced 1.5 seconds apart, and
expansion actions default to 5-second intervals. Short retries after rejected
placement use a 2-second backoff. The Elder walks to bridge ends and climbs isolated
platforms and stair treads as a series of short upward jumps with closed-loop
mid-air steering to the exact landing target; it does not walk through an
expansion target. Before a tile, pickup, or showcase is committed in the arena
runtime, its future dimensions are previewed for three seconds as animated
portal-style shimmer boxes drawn with the same shader as portal shimmer
surfaces, surrounded by branching lightning arcs and a cold light pulse like
the enemy zap effect. Preview faces use alpha blending and no depth write: they
begin fully transparent at time zero and smoothly fade to fully opaque at the
end of the three-second window. Tile and pickup previews are 1x1x1 metres;
showcase previews are 1x2x1 metres. The harness commit and physical appearance
happen only when the fade completes, so no invisible collision or pickup
exists ahead of the preview. During the preview the Elder stands still, faces
the target, and plays the dedicated `aim` clip: both arms reach forward with
flat open palms facing the target, while luminous cyan-white palm glows,
short lightning arcs, and a cold point light make his hands visibly shimmer
with kinetic power.
Completed edits and still-live conjured pickups survive his death; pending
conjure requests are cancelled. Shimmering waves use a pale additive FX glow
and beam-ring impact. Networked Elder replication is not implemented; host
sessions currently reject Elder levels.

### Other entities

- `yorp`: Yorp placement with optional patrol points.
- Trigger metadata, light definitions, etc. are validated by the loader.

## Projectile/Shooting Mechanics

The session pulse rifle is hitscan with magazine/reload/cooldown:

- Each shot ray checks world geometry, enemy body/head hit zones, and portal
  apertures. In third-person view, commands include the camera crosshair ray;
  the shot converges from the actor's eye toward the point under the crosshair.
- A shot crosses a portal only when the doorway opening is the nearest hit along
  the current segment.
- Up to 4 consecutive portal crossings are resolved per shot.
- The beam exits from the destination gateway with direction and entry offset
  rotated through the portal pair; diagonal angles are preserved.
- The first segment is emitted as `EventShot` (muzzle flash/fire audio/recoil);
  every continuation segment is `EventShotBeam`. The final segment carries
  world-normal/target/headshot info so impacts and damage occur at the true
  destination.
- Both event types are LAN-replicated.


## Session Rules and Events

Core mechanics in `gameplay/session`:

- Fixed 120 Hz ticks driven by the runtime clock accumulator.
- Human/bot commands: forward, strafe, yaw, pitch, jump, special, dodge, fire, reload, climb.
- Actor capsule collision, actor-actor separation, respawn/spawn protection.
- Keen tucks his legs at the apex and extends them on descent. Ground contact
  plants both feet and starts an eight-frame landing recovery. The first two
  frames absorb the impact before the walking or running stride resumes.
- Grounded Yorps leap toward visible targets 2.4–4.2 m away at similar
  elevation, with a 1.6 s cooldown. They tuck in flight, recover on contact,
  and deal damage only within melee range. Gargs brace in `aim` during charge
  windup. They never initiate jumps, but use `jump` and `land` on ledge drops.
  Garg's stalks sway sideways and in depth even while tracking. Each eye turns
  toward the same enemy from its own moving position.
- After 10 seconds idle on the ground, Keen holsters his pistol, sits
  with both feet in front of him and opens a book. He reads and turns pages until interrupted.
  WASD or mouse look closes the book and brings him back to a ready stance.
  Shooting and jumping interrupt immediately. This is a visual idle sequence;
  movement, hit detection and weapon timing still use normal simulation rules.
- Laser beams, muzzle flashes and robot plasma bolts spawn from the rendered
  world pistol or cannon muzzle, including the local player's shots seen
  through portals. The first-person pistol overlay uses Keen's actual
  world-space gun transform, so its position and angle match the character and
  portal reflection. Keen and armed Vorticon hitscan aim/damage still use the
  authoritative simulation ray.
- Keen uses authored poses under procedural foot placement, aiming and
  recoil. A hit interrupts reading and raises his pistol arm to guard his face
  at roughly 80 degrees from the aim pose, then eases back to aim. His death
  animation settles into `dead` until respawn. Yorp, Garg and
  Vorticon falls blend into impact-oriented resting poses before dissolving.
- New detection triggers a 0.6 s `alert` reaction with a jagged white bubble and
  red exclamation mark. Keen reacts to hostile detection without losing input.
  Yorp and Garg detect in all directions within 18 m with clear sight, and
  continue navigating around cover. Vorticons use the robot's 45° cone and
  18 m range. Noticing Keen does not make the Elder hostile or interrupt a spell.
- The arena always spawns exactly two randomized Vorticons per session.
  Stationary Vorticons scan in `think` without a target and switch to `aim`
  when focused: claws raised, pistol leveled, or head drawn back to spit.
  Guards jump high to intercept targets and slash at close range. Ninjas run
  faster and leap into claw strikes. Hostile Vorticons project a red search
  cone. Aiming Grunts replace it with a red laser from the zap pistol muzzle
  to the target, clipped to nearby geometry. They have a 0.4 s aiming delay
  after alert or pursuit and a 16 m weapon range.
  The robot has a 45 degree horizontal field of view (±22.5 degrees from its
  head axis) and 18 m sight range, both clipped by world geometry. Sight and
  plasma aim use the robot's eye and the target's focus point (Keen's eye), so
  low cover can block the torso while leaving an exposed head visible. While
  patrolling it projects a red searchlight wedge onto the floor and walls in
  front of it. A visible enemy inside the cone locks its focus: the searchlight
  morphs into a red laser pointer during a 1 s aim delay, then the robot fires
  three-round green plasma bursts (8 damage, 17 m/s). While the focused target
  stays in view the robot follows it; when the target leaves the cone or line
  of sight the robot stops following and firing, keeps the laser on the target's
  last-seen position, and resumes if the target reappears within 5 s. After 5 s
  without visibility it clears its focus, morphs the laser back into the
  searchlight, and returns to patrol. Taking damage snaps the robot to face the
  direction the shot came from; if that attacker is visible in the cone it
  acquires them through the normal aim delay, while a hit from its already
  focused target preserves current aim progress. Mothers spit fire within 8 m; a hit ignites the target for four
  damage ticks over 1.8 s. Burns refresh rather than stack. All four have
  jump and landing animations, but only guards and ninjas initiate jumps.
  LAN protocol 14 carries alert timing, special and dodge input, equipment and bounce
  timing, jump button state, reserve ammunition, dodge direction, button
  latch and timers for movement prediction.
- Pickups/keys/key doors, switches, elevators, hazards, poles, checkpoints.
- Level/sublevel exits produce `Transition` values; solo/playtest follow them.
- LAN hosts currently ignore live level transitions (clients receive only the
  start level).

Snapshots include actors (including momentum/support-related fields as encoded),
scores/winner, elevator state, and recent events. Events drive audio, FX, HUD,
and LAN replication.

## Player State Conventions

- `Position` is the actor's feet position.
- `Velocity` is normal/controlled vertical/horizontal velocity.
- `Momentum` is inherited world velocity from platforms/launches.
- `SupportVelocity` is the supporting platform's velocity for the current tick.
- Actor yaw/pitch come from the player command; local first-person camera yaw
  is authoritative for the local command and updated by teleport events.
- Falling below the world triggers a silent respawn.

## Test Levels

- `hazard_test`: enclosed third-person room with fire on the left, freezing
  water straight ahead, and two differently oriented Pat Pats on the right.
  Press `V` to compare first-person effects.

- **`arena_duel_test`** — two-team arena duel scenario with PvP rules and bot spawner.
- **`portal_test`** — two sealed rooms separated by a dividing wall, 4 m tall
  portal doors, 5 m walls. Front portal: `door_a` sends room 1 to the exit-only
  gateway `door_b` in room 2, so the doorway cannot be used backwards.
  Spawn-room pair: `door_c` behind spawn ↔ `door_d` on the right wall at 90°,
  so entering/firing through the back door emerges from the right-side
  doorway. This demonstrates seeing the portal-only local Keen model and laser
  beams in portal views.
- **`elevator_test`** — a rider-activated platform that travels horizontally
  then lifts to an upper ledge, for testing support velocity, jumping off, and
  inherited momentum.
- **`keycard_test`** — a large central hub surrounded by eight staged locked
  rooms (A–H). Keycard A sits in the hub, and each unlocked room holds the next
  card; all doors are 2m wide x 4m tall and swing open on hinges.
- **`dodge_test`** — third-person practice area with floor markers 4 m apart.
  Go left around the divider for Vorticon gunfire or right for robot plasma.
  Fire a few rounds, then reload while rolling between cover. The pogo pickup
  is behind the right-hand cover near spawn.
- **`pogostick_test`** — third-person playground. Walk forward for the stick,
  turn around for the pickup lineup, or head left for keycards and 1 m and
  3 m jumps. The central 5 m and 9 m ledges test boost timing and mid-air
  shooting. The right side has a moving lift and a respawn hazard.
- **`arena`** — symmetric first-party arena with generated geometry, spawn
  markers, lights, and cover/tunnels for solo/LAN combat.
- **`coop_test`** — two-player co-op smoke level with shared objectives,
  checkpoint, and embedded script.
- **`campaign_test`** — single-player campaign smoke level with objective,
  third-person default view, and scripted camera flow.
- **`showcase_test`** — compact passive asset gallery with no scripts, triggers,
  or objectives. Rows run from the spawn side outward in this order: Keen,
  Yorp, Garg, Vorticon Guard, Vorticon Grunt, Vorticon Woman, Vorticon Ninja,
  Vorticon Elder, Robot. Rows are 6 m apart and columns 4 m apart inside an
  89x60 m floor with perimeter walls. A labelled sign prop stands at z=55 in
  front of each column between the spawn and Keen row. Columns run left to right through
  `idle, walk, run, jump, land, think, alert, aim, attack, hurt, die,
  dead, special, special_jump, special_land, dodge_forward, dodge_backward,
  dodge_left, dodge_right`. Cells without a matching state for a row
  are intentionally left empty. Robot `walk` and `run` show the same authored
  wheel cycle.

## Editor

For `keen1`, Shift+wheel cycles into grouped model variants after the usual
tools. The sidebar displays silhouettes and the cursor projects the snapped
mesh. Use `R` to edit the variant name and yaw. Clear the name for the style
default. `auto_mars` and `auto_ice` choose exposed terrain faces; `auto_column`
joins vertically; `auto_bridge` follows the snapped horizontal axis. Manual
variants keep their chosen geometry. Saving preserves automatic selections.

- First-person noclip grid placement at camera + wheel-distance cursor.
- Palette covers entities, solid tiles, and light variants; preview/ghost
  boxes use entity metadata.
- Properties are edited in a modal; validation occurs on the whole level copy
  before committing.
- Portal doors expose link, exit gateway position/rotation, optional one-way
  target, cooldown, and trigger volume.
- Elevators expose waypoint 1, extra waypoints (`X,Y,Z;X,Y,Z`), activation,
  mode, speed, wait, and size. Per-waypoint waits in raw JSON are preserved on
  edit through the first waypoint's wait for newly entered extra waypoints;
  editor writes absolute grid positions.
- World-projected overlays draw trigger volumes, entity markers, elevator route
  segments and waypoint labels, and portal exit/target guide lines.
- Playtest uses the in-memory level with the session runtime.

## LAN Gameplay Notes

- Host authoritative simulation; clients predict local movement with
  `session.Predictor` and reconcile snapshots.
- Client prediction advances replicated elevator views and uses platform
  support velocity for jump momentum.
- Teleport events carry arrival point/direction; clients reorient the camera
  and reconcile position.
- Remote actors interpolate from snapshot history; local actors use prediction
  plus authoritative combat/HUD fields.
- Input/event replication includes pickup/door/switch/hazard events and pole
  climb flags.
- No join-in-progress, reconnect, host migration, or dedicated-server mode.

## Level Modes, Views, and Scripting

- `mode`: `arena` (multiplayer battles/spawning aliens), `coop` (multiplayer
  cooperative puzzle levels), or `campaign` (single-player platformer).
- `view`: `default`, `allowed`, optional `toggle`. All modes support both
  first-person and third-person perspectives; `V` toggles at runtime and
  scripts can request cuts, blends, and projection changes.
- `scripts`: embedded modules with `id` and `module` JSON (`rules` with events,
  conditions, actions). Entities reference modules through `script`.
