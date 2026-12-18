# GoKeen Task Tracker

This file tracks only outstanding or incomplete work. Completed work is
summarized in `current-state.md` and is intentionally not kept as finished task
rows here.

Status values in the `Verified` column:

- `partial` - implemented, tests pass for the covered part, but acceptance
  criteria are incomplete.
- `no` - not implemented, not tested, or known incomplete.

## Practice Arena, UI, and LAN

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| A0-01 | Explicit per-level rules (`rules.pogo_allowed`) for all levels | Loader + arena rule tests | yes | Format v3; missing rules or missing key rejected; arena disables pogo. |
| A0-02 | First-party arena compiler and embedded level | Arena build/spawn/ramp tests, levelcheck | yes | Symmetric box/ramp arena with spawn markers and zone materials. |
| A0-03 | Headless session with N human slots, teams, hit-scan, Yorp/Garg bots | `go test ./gameplay/session` | partial | Solo human runtime wired; multi-human/network clients pending. |
| A0-04 | First-person arena runtime rendering | Manual smoke + session tests | partial | Gun viewmodel, crosshair dot, tracers, Yorp/Garg visuals, title HUD; full HUD/UI polish pending. |
| A1-01 | 2D UI pipeline (quads, alpha, bitmap font) | UI batch tests + renderer visual | yes | `engine/ui` + Vulkan UI pipeline; no general textured widget atlas yet. |
| A1-02 | Scene/menu shell and text input | Manual flow + build | partial | Main, solo, host setup, join, lobby, pause, errors, SDL text input; no options screen yet. |
| A1-03 | LAN discovery, lobby/control channel, UDP gameplay | Protocol tests + two-process loopback smoke | partial | Host/client/multi-client works on loopback; real two-machine LAN test and in-game event feed pending. |
| A1-04 | Client prediction, reconciliation, snapshot interpolation | Predictor parity + interpolation tests + two-process smoke | partial | Local Keen predicts with 120 Hz shared movement kernel and replays unacked inputs; remote actors interpolate 50 ms behind. No lag compensation for hitscan yet. |
| A1-07 | LAN in-game event replication (shots, hits, charge warnings) | Protocol round-trip + snapshot test + manual firing | yes | Events packed into snapshot datagrams (capped at 12); clients drive tracers, hit markers, reload/charge messages. |
| A1-08 | Dedicated server / join-in-progress / reconnect | Integration tests | no | Current sessions are lobby-join only and end when the host leaves. |
| P1-01 | SDL audio bridge + Go spatial mixer | Mixer unit tests + dummy-device smoke | partial | Real hardware listening/tuning pass pending. |
| P1-02 | Procedural sound pack (35 clips) and pack validation | sfx synth/source tests + assetcheck | yes | Weapons, Yorp/Garg voices, Keen, UI/lobby, ambience loop. |
| P1-03 | Event-driven arena audio (solo/host/client) | Event mapping + dummy smoke | partial | Same listening/tuning caveat; replicated LAN events included. |
| P2-01 | FX atlas + additive/alpha renderer pipelines | FX unit tests + visual smoke | yes | World-space billboards, beams, decals; depth-tested, depth-write off. |
| P2-02 | Combat effects and blood splatter | FX lifecycle/cap tests + visual | yes | Tracers, muzzle/world impacts, blood hit/death, scorch/ichor decals, charge/respawn FX. |
| P2-03 | Per-instance hit flash and emissive material shading | Shader compile + visual | yes | Push constants extended to 112 bytes. |
| P3-01 | Multi-light forward shader + arena lights | Shader compile + visual | yes | 32-light UBO, point/spot, 25 static arena lights, FX pulse lights. |
| P3-02 | Sky pass, distance fog, fog/environment config | Shader compile + visual | yes | Procedural twilight sky, fog colors/range for arena. |
| P3-03 | Arena zone textures, emissive fixtures, skyline towers | Visual smoke + arena tests | yes | Five procedural textures; visual-only lamps and towers excluded from collision. |
| P3-04 | Options screen (volume, gore, sensitivity) + persistence | Manual + settings helpers | yes | Saved to user config dir. |
| P4-01 | HDR target + tone mapping/exposure + FXAA | Renderer smoke + visual | yes | RGBA16F scene pass, ACES composite, 5-tap FXAA-style smoothing; exposure/FXAA options live. |
| P4-02 | Bloom (bright extract/blur/combine) | Visual + smoke | yes | Half-res bright pass + 9-tap H/V Gaussian blur + composite add; option toggle live. |
| P4-03 | Directional shadow map | Visual + smoke | yes | Three cascades (2048²/1024²/512²) with static+skinned shadow pipelines, PCF 3×3 + blend, options toggle, blob fallback. |
| P4-04 | SSAO | Visual + smoke | yes | Half-res depth-only 12-tap hemisphere SSAO + 3×3 Gaussian blur + composite multiply, options toggle; no G-buffer normals. |
| P4-05 | Mouse capture/cursor lifecycle hardening | Signal smoke + manual | partial | Removed redundant SDL_ShowCursor(DISABLE); SIGINT/SIGTERM/SIGHUP/SIGQUIT cleanup; SIGKILL cannot be intercepted. |
| A1-05 | Yorp skinned animation | Asset check + visual smoke | yes | `yorp_skinned` + `skel_yorp` clips walk/think/think2/conk/die; arena uses walk/think/conk/die. |
| A1-06 | Bot movement tuning: ramp speed, local avoidance, tactical roles | Sim tests + playtest | partial | Paths and charges work; ramps slow horizontal motion. |

## Legacy Data and Backport

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M0-02 | Decode `.dat` record layout, axis order, and entity semantics | Unit tests against real `level1.dat`/`level2.dat` plus bounds validation | partial | Header/record size known; exact axis/semantics still not proven. |
| M0-03 | Recover item, exit, and map-entrance placement data | Level JSON validation + manual in-game check | partial | Level 1 exit is B3D-derived; pickups are authored placeholders. |
| M2-07 | Export skinned B3D meshes/clips to glTF | Verification report | partial | Static glTF export works; skins/animations are pack-only. |
| M2-09 | Import `.dat` data into level JSON | Golden tests against known records | partial | Parser exists; no production entity conversion yet. |
| M2-15 | Asset/model/animation viewer | Manual visual verification | partial | `gokeen -level <id> -fly` exists; no dedicated model viewer. |

## Platform and Input

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M1-05 | Gamepad input support | Build + controller smoke test | partial | Keyboard/mouse work; gamepad events/actions pending. |
| M1-06 | SDL2 audio device and queued PCM | Build + audible smoke test | no | Audio is initialised but no device/mixer exists. |
| M1-08 | Swapchain resize hardening | Automated resize test | partial | Resize path exists; no automated recreation test. |

## Entity and Level Structure

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M2-11 | Registry-driven runtime spawning | `go test ./entities/... ./levels` | partial | Registry exists; runtime uses an ad-hoc switch for Yorp/pickup/exit. |
| M6-01 | Level 2 entity placement and exit | Level validation + playthrough | partial | Geometry imported; no entities/exit yet. |
| M6-02 | Level 5 entity/pogo placement | Level validation + playthrough | partial | Geometry imported; no entities/exit yet. |
| M6-03 | Map hub entities and level entrances | Level validation + playthrough | partial | Geometry imported; hub gameplay pending. |
| M6-09 | Advance backport manifest statuses | `gokeen-levelcheck` | partial | Levels remain `imported`; `validated`/`playable` needs acceptance. |

## Rendering and Lighting

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M3-02 | Full lightmap/material-layer validation | Visual comparison on Level 1/5 | partial | Base + lightmap path works; broader layer combinations unverified. |
| M3-03 | Point/spot lights from JSON | Unit test light parsing + visual test | partial | Directional sun + ambient active; point/spot pending. |
| M3-04 | HDR offscreen target | Renderer smoke test | yes | RGBA16F scene target feeding bloom/SSAO/composite. |
| M3-05 | Tone mapping/gamma composite | Shader compile + visual test | yes | ACES composite with exposure, bloom, FXAA, SSAO multiply, vignette. |
| M3-06 | Alpha-test/alpha-blend/additive pipelines | Visual test | no | Signs, glass, effects need these. |
| M3-07 | FXAA or MSAA | Visual test | yes | 5-tap FXAA-style composite smoothing; option toggle. |
| M3-08 | Skybox and fog | Visual test | yes | Procedural sky pass and distance fog. |
| M3-09 | Blob shadows | Visual + FX unit test | yes | Surface-aligned actor contact shadows; stronger fallback outside sun cascades or when shadows disabled. |
| M3-10 | Directional shadow maps | Visual + smoke | yes | Three cascades (2048²/1024²/512²) with 3×3 PCF and split blending; no per-cascade culling. |
| M3-11 | Optional SSAO/bloom | Visual + smoke | yes | Half-res 12-tap depth SSAO + 3×3 blur, half-res bright/blur bloom; options toggles. |
| M3-12 | Normal mapping support | Visual test | no | Tangents/normal maps not wired. |

## Player, Physics, Camera, Animation

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M4-02 | Step-up/slope/ledge tuning | Physics/gameplay tests | partial | Basic capsule movement/landing works; tuning pending. |
| M4-04 | Run simulation on fixed 120 Hz tick | Determinism/replay test | partial | Clock exists; runtime still uses variable frame delta. |
| M4-06 | Third-person spring-arm collision | Camera collision tests + visual | partial | Camera orbit works; no obstruction handling. |
| M4-10 | Death animation and game-over flow | Gameplay test | partial | Retargeted `KeenDie` squash/twitch plays for 1.2s, then respawns; no game-over/life-exhaustion state. |
| M4-13 | Animation blending/transitions | Animation tests + visual | partial | Death/pogo clips are wired; state changes still snap with no cross-fade. |
| M4-14 | Refine gun grip on hand bone | Visual check | partial | Gun follows `HandR`; exact grip offset/rotation still tuned manually. |
| M4-15 | Pogo attachment/animation | Importer test + visual check | partial | `KeenPogo.3ds` skinned to labelled skeleton with a `Pogo` bone; bind-pose clip keeps the feet planted; no hand IK yet. |
| M4-16 | Retarget legacy `KeenDie` rig | Importer test + visual check | partial | `joint1..5` mapped to `PelvisC`/ankle/foot bones; body squash + inverse `Head` scale keep the helmet full-size; no authored full-body death clip. |

## Level 1 Vertical Slice

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M5-04 | Impact effects (Zap/Zot) | Visual test | no | Projectiles hit, but no impact sprite/flash. |
| M5-05 | Richer Yorp AI | AI simulation tests | partial | Movement/landing/stun exist; patrol/chase/ledge logic incomplete. |
| M5-06 | Yorp `YorpConk` animation | Visual/animation test | partial | Stun state works; Yorp still uses a static mesh. |
| M5-07 | Yorp death (`YorpDie`) | Gameplay test | no | No death rule/animation yet. |
| M5-08 | Remaining item models/pickups | Visual test | partial | Pogo/gun/key/pizza/soda work; lollipop/book/bear/signs pending. |
| M5-09 | HUD state presentation | Visual test | partial | State exists; only window-title debug HUD is rendered. |
| M5-10 | Real exit placement in all levels | Playthrough test | partial | Level 1 -> Level 2 works; other levels have no exits. |
| M5-11 | HUD/stats art | Visual test | no | Use old GUI assets or new UI. |
| M5-12 | Procedural SFX and mixer | Audible smoke test | no | Laser, pogo, pickup, hit, hurt sounds pending. |
| M5-13 | Level 1 fully completable/tuned | Replay test + playthrough | partial | Loop exists; placement and tuning incomplete. |

## Enemies, UI, and Game Flow

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M6-04 | Garg model/AI/animations | Gameplay test | no | Assets exist; not imported/used. |
| M6-05 | PatPat support | Gameplay test | no | Assets exist; not imported/used. |
| M6-06 | Title and controls screens | Visual test | no | GUI art exists. |
| M6-07 | Options: fullscreen/resolution/audio | Settings tests | no | No settings UI/persistence. |
| M6-08 | Pause and game-over screens | State tests | no | No scene/state manager. |
| M6-10 | Verify fully self-contained runtime build | Build without `old_game` | no | Embedded assets are used, but this is not yet asserted in CI. |

## Polish and Editor Readiness

| ID | Task | Tests | Verified | Notes |
|---|---|---|---|---|
| M7-01 | Performance profiling and culling | Frame timing report | no | No frustum culling/spatial batching yet. |
| M7-02 | Spatial chunking and batching | Renderer stats test | no | Large map still relies on a few large meshes. |
| M7-03 | Save/settings persistence | Unit tests | no | No config/save files. |
| M7-04 | Level JSON round-trip preservation | `go test ./levels` | no | Unknown editor fields are not preserved. |
| M7-05 | Editor schema exposure | `go test ./entities/...` | partial | Registry metadata exists; runtime/editor schema incomplete. |
| M7-06 | Editor viewport foundation | Manual check | no | Only a fly-camera level viewer exists. |
| M7-07 | Reproducible conversion report checks | Hash comparison test | partial | Pack output is deterministic; report verification is not automated. |
| M7-08 | Windows/macOS build support | Cross-platform build check | no | Linux-first cgo/SDL/Vulkan implementation only. |

## Latest Verification Snapshot

```text
go test -count=1 ./...   PASS
go vet ./...             PASS
make assetcheck          PASS
make levelcheck          PASS

gokeen -frames 3                 PASS
gokeen -spawn-at-exit            Level 1 -> Level 2 PASS
gokeen -autofire                 projectile/gun visual check PASS
gokeen + hold W                  skinned walk animation visual check PASS
gokeen -pogo                     pogo attachment/toggle visual check PASS
gokeen -die                      retargeted death/squash visual check PASS
gokeen + press K                 death pose + 1.2s respawn check PASS
ESC / SIGTERM exit               cursor-release smoke check PASS
```

Automated renderer screenshot tests are still missing; visual checks are manual.
