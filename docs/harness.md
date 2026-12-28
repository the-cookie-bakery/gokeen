# World Harness

The world harness is a transactional tool boundary for changing extra level
content while play continues. It is model-neutral: an LLM, a scripted NPC, or
the test driver submits the same calls. The authored level is never modified by
a live harness transaction.

## Packages

- `source/harness` contains the policy, revision, idempotency, audit, read and
  write dispatch, and atomic transaction coordinator. It does not import the
  game, content, ECS, or renderer packages.
- `source/game/harness` contains the game overlay, effective-world composition,
  stable handles, ownership, safety checks, discovery, and tile-grid path
  planning.
- `source/game/harness/sessionadapter` installs committed effective levels into
  a live `session.Session`. It also implements `session.ElderConjurer` so the
  Elder's autonomous conjuring uses the same harness writes.
- `source/game/harness/editoradapter` commits validated effective levels through
  an editor document and its undo stack, with `Refresh` for adopting external
  human undo/redo.
- `source/game/harness/elderagent` binds one live Elder actor to a model-neutral
  decision source. Solo and playtest arena scenes attach this runtime for
  authored Elders and install the session adapter as their conjurer. The
  `vorticon_elder_test` scene additionally installs the deterministic test
  brain, so its bridge tiles, pickup, and showcase entity appear during play.
  The host calls the agent after each fixed simulation step; it performs reads
  and submits atomic writes only through the public harness service and policy.
  In the arena runtime, writes and autonomous conjures stage for three seconds
  behind a portal-shader shimmer-box and lightning preview of the future object bounds before the harness commit runs.
  Its permitted region follows the Elder and future writes stop when the Elder
  dies. A scripted test brain plans a bridge, commits its tiles, conjures an
  item on an added tile, and creates a showcase entity. An expansion brain then
  keeps building mixed floor/platform bridges, decorative tile variants, and
  isolated jump islands around the Elder; successful writes may request an
  Elder waypoint, which the session reaches by walking or jumping. Island
  targets are measured from the Elder's continuous position so a centred 1x1
  platform remains a valid stepping-off point instead of rounding to an
  unsupported grid corner.
- `source/game/harness/testdriver` is a seeded caller with no privileged world
  access. It is used by tests and the Elder test level to exercise normal and
  stress operations.

## Effective world

`place_tile` accepts an optional `variant` alongside `kind`, `position` and
`rotation`. Variant writes require the asset resolver supplied by the editor
or session adapter. Discovery includes authored and overlay variant names.
The same allowed-kind and occupancy checks still apply; automatic joins are
derived from the effective level rather than written into the overlay.

A live session is an authored base level plus an owned overlay. Overlay objects
have stable `hx_...` handles and record the principal and transaction that
created them. `base/...` handles identify immutable authored content.

Every write batch is checked against one `expected_revision`. All operations
succeed together or nothing changes. Rejections have stable codes such as
`stale_revision`, `forbidden_operation`, `cell_occupied`, `protected_area`,
`actor_occupied`, `connectivity_broken`, `outside_region`, and
`budget_exhausted`.

Reads have no side effects:

- `find_entities`: query, kind/category filters, proximity, limit.
- `inspect_entity`: one stable handle.
- `find_path`: modes `existing` and `build`. Build mode returns proposed floor
  placements and a route without applying them.

Writes use one atomic envelope containing `expected_revision` and an
`operations` list. Operation kinds are `place_tile`, `create_entity`,
`spawn_item`, `set_style`, and `remove_owned`. `remove_owned` accepts only
overlay handles owned by the calling principal. Entity creation is limited to
decorative, non-simulating showcase entities.

## Policies and safety

The active principal receives an explicit policy allowlist for read tools and
write kinds. The game world additionally enforces:

- a permitted region and per-principal object budgets;
- grid alignment and allowed tile/item/entity types;
- no overlap with authored cells, authored-object clearance, actors, or other
  additions;
- support for pickups and props;
- preservation of connectivity between previously connected authored landmarks
  and live actors;
- rejection of removals that overlap or support an actor.

## Path planning

The planner models axis-aligned tile cells for a capsule centred on grid
corners. A foot node exists only when all four cells under the 2x2 capsule
footprint are supported and all four cells at foot and head height are clear.
Walking edges are cardinal; jump edges are atomic approximations and carry a
higher cost. Build mode proposes complete missing floor footprints across an
empty gap, usually two adjacent rows for a one-cell-wide bridge. Proposed
placements are rechecked for protected areas, actors, and existing tiles. A
committed bridge is followed by live Keen in an adapter test. `find_path`
rejects levels containing geometry instances instead of returning an unreliable
route, and continuous jump trajectories remain future work.

## Current limitations

- Session commits currently use the existing validated `Session.PatchLevel`
  path, which rebuilds the effective static world. It preserves actors and
  state and does not touch the authored base, but it is not yet an incremental
  collision/render chunk update.
- Pickup and showcase additions are applied incrementally in the arena scene:
  one pickup mesh or showcase visual is added without `UploadLevelScene`, a
  device wait, or recreation of actors' visuals, gun, or authored GPU
  resources. Tile additions and removals still take the full presentation
  rebuild path until chunked overlay rendering lands.
- Style overrides are stored, discovered, and reversible, but do not yet change
  rendered materials.
- The editor adapter and `editorState.NewHarnessAdapter` exist and commit with
  undo support, but no editor UI yet invokes the tools or automatically pauses
  them during active playtest.
- The planner is tile-grid based. Geometry-instance levels return a clear
  rejection.
- Elder debts, waves, conjures, and overlays are not replicated over LAN.
  Networked host sessions currently reject levels containing
  `vorticon_elder_spawn`.

## Test level

`source/levels/data/vorticon_elder_test.json` contains protected authored floor,
cover, a key door, pickups, a showcase prop, jump ledges, a pogo-only ledge, a
four-cell bridge gap, and an authored Elder spawn. The randomized test driver
exercises accepted and rejected operations and reset through the public tool
API in the session-adapter tests.
