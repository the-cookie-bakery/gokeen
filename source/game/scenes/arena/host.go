package arena

import (
	"fmt"
	"os"
	"time"

	"gokeen/assets"
	"gokeen/engine/audio"
	engcamera "gokeen/engine/camera"
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/runtime"
	"gokeen/game/campaign"
	"gokeen/game/modes"
	"gokeen/game/netplay"
	"gokeen/game/presentation"
	arenaPres "gokeen/game/presentation/arena"
	"gokeen/game/presentation/ui"
	"gokeen/game/presentation/viewmodel"
	"gokeen/game/session"
	"gokeen/game/settings"
	"gokeen/levels"
)

const MenuSentinel = "\x00menu"

// Host supplies application services to the reusable arena scenes without
// tying them to game/shell globals.
type Host interface {
	Store() *assets.Store
	Renderer() *vulkan.Renderer
	Window() *sdl2.Window
	Library() *levels.Library
	Signals() <-chan os.Signal
	Audio() *audio.Mixer
	Settings() settings.Settings
	Campaign() *campaign.State

	BotCounts() (yorps, gargs, vorticons int)
	MenuMode() bool
	InPlaytest() bool
	SetInPlaytest(bool)
	AdvanceFrame() bool

	PollUIInput() (ui.Input, error)
	UIMouse() (float32, float32)
	SetUIMouse(x, y float32)

	SetLastMenuMessage(string)
	TakeLastMenuMessage() string
	SetPendingSpawn(string)
	TakePendingSpawn() string
}

// Play runs a solo arena/campaign level session chain.
func Play(host Host, id levels.LevelID) (next string, quit bool, err error) {
	return PlaySession(host, id, []session.PlayerConfig{{Name: "Player", Team: session.TeamKeen}}, nil)
}

// PlayHost runs a LAN host arena session chain.
func PlayHost(host Host, id levels.LevelID, hostNet *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error) {
	return PlaySession(host, id, players, hostNet)
}

// PlaySession runs a first-person session level and follows door transitions
// to subsequent levels until the player leaves or a campaign ends.
func PlaySession(host Host, id levels.LevelID, players []session.PlayerConfig, hostNet *netplay.Host) (next string, quit bool, err error) {
	current := id
	entrySpawn := ""
	for {
		level, _, lerr := host.Library().Load(current)
		if lerr != nil {
			return "", false, fmt.Errorf("load level %q: %w", current, lerr)
		}
		next, quit, err = playLevel(host, level, players, hostNet, entrySpawn)
		if err != nil || quit {
			return next, quit, err
		}
		if next == "" || next == MenuSentinel {
			return next, false, nil
		}
		entrySpawn = host.TakePendingSpawn()
		current = levels.LevelID(next)
	}
}

func playLevel(host Host, level *levels.Level, players []session.PlayerConfig, hostNet *netplay.Host, entrySpawn string) (next string, quit bool, err error) {
	scene, err := newLevelSession(host, level, players, hostNet, entrySpawn)
	if err != nil {
		return "", false, err
	}
	defer scene.audio.StopArenaAmbience()
	config := runtime.DefaultConfig()
	config.FixedStep = 1.0 / 120.0
	config.MaxFrameTime = 0.1
	config.MaxSteps = 16
	config.FrameLimit = 2 * time.Millisecond
	rt := runtime.NewRuntime(config, &arenaDriver{session: scene})
	scene.loop = rt
	rt.SetScene(scene)
	if err := rt.Run(); err != nil {
		return "", false, err
	}
	if campaignState := host.Campaign(); campaignState != nil && host.InPlaytest() == false && level.EffectiveMode() == levels.ModeCampaign {
		campaignState.CaptureFromSession(scene.sim)
		if scene.levelCompleted == true {
			campaignState.CompleteLevel(string(level.ID), scene.next)
		}
		_ = campaignState.Save()
	}
	return scene.next, scene.quit, nil
}

func newLevelSession(host Host, level *levels.Level, players []session.PlayerConfig, hostNet *netplay.Host, entrySpawn string) (*arenaLevelSession, error) {
	store := host.Store()
	renderer := host.Renderer()
	world, err := session.WorldFromLevel(store, level)
	if err != nil {
		return nil, fmt.Errorf("build arena collision: %w", err)
	}
	yorps, gargs, vorticons := host.BotCounts()
	cfg := session.Config{
		Players:       players,
		YorpCount:     yorps,
		GargCount:     gargs,
		VorticonCount: vorticons,
		EntrySpawn:    entrySpawn,
	}
	if hostNet != nil {
		settings := hostNet.Lobby().Settings
		cfg.YorpCount = settings.YorpCount
		cfg.GargCount = settings.GargCount
		cfg.VorticonCount = 0
		cfg.ScoreLimit = settings.ScoreLimit
	} else if modes.BuiltinRegistry().Resolve(level.EffectiveMode()).SpawnerFromMarkers == true {
		cfg.YorpCount = 0
		cfg.GargCount = 0
		cfg.VorticonCount = 0
		for _, e := range level.Entities {
			switch e.Type {
			case "yorp_spawn":
				cfg.YorpCount++
			case "garg_spawn":
				cfg.GargCount++
			case "vorticon_spawn":
				cfg.VorticonCount++
			}
		}
	}
	sim, err := session.NewFromLevel(level, world, cfg)
	if err != nil {
		return nil, fmt.Errorf("create arena session: %w", err)
	}
	if campaignState := host.Campaign(); campaignState != nil && host.InPlaytest() == false && level.EffectiveMode() == levels.ModeCampaign {
		campaignState.StartLevel(string(level.ID))
		campaignState.ApplyToSession(sim)
	}
	if err := presentation.UploadLevelScene(renderer, store, level); err != nil {
		return nil, fmt.Errorf("upload scene: %w", err)
	}
	mechVisuals, err := arenaPres.SetupMechanics(renderer, sim.Elevators(), sim.Doors())
	if err != nil {
		return nil, err
	}
	scales := arenaPres.NewScales(store)
	initialMode := arenaPres.InitialCameraMode(level)
	visuals := make([]*arenaPres.Visual, 0, len(sim.Actors()))
	var localVisual *arenaPres.Visual
	for _, a := range sim.Actors() {
		localPortal := a.Kind == session.KindKeen && a.Owner == 0 && initialMode == engcamera.ModeFirstPerson
		v, err := arenaPres.NewVisual(store, renderer, a, localPortal, scales)
		if err != nil {
			return nil, err
		}
		if localPortal && a.Kind == session.KindKeen {
			localVisual = v
		}
		visuals = append(visuals, v)
	}
	gunInst, err := arenaPres.NewViewmodelGun(renderer, store)
	if err != nil {
		return nil, fmt.Errorf("add viewmodel: %w", err)
	}
	gunInst.SetOverlay(true)
	tracers, err := arenaPres.NewTracers(renderer, store, 24)
	if err != nil {
		return nil, fmt.Errorf("add tracers: %w", err)
	}
	hudState := arenaPres.NewHUD(level)
	human := sim.ActorByOwner(0)
	var localID session.ActorID
	if human != nil {
		hudState.ViewPitch = 0
		localID = human.ID
	}
	cameraRig := arenaPres.NewCamera(level, sim.World, sim, initialMode)
	kindLookup := func(id session.ActorID) session.ActorKind {
		if a := sim.Actor(id); a != nil {
			return a.Kind
		}
		return 0
	}
	actorLookup := func(id session.ActorID) *session.Actor { return sim.Actor(id) }
	audioDirector := arenaPres.NewAudio(host.Audio())
	audioDirector.StartArenaAmbience()
	angles := arenaPres.SpawnAnglesFor(level)
	audioDirector.UpdateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0)), session.AimDirection(angles.Yaw, 0))
	fxSys := fx.NewSystem(0xC0FFEE)
	vm := viewmodel.NewState()
	scene := &arenaLevelSession{
		host: host, level: level, hostNet: hostNet,
		sim: sim, world: world, mechVisuals: mechVisuals,
		visuals: visuals, localVisual: localVisual, gunInst: gunInst, tracers: tracers,
		hud: hudState, human: human, localID: localID, scales: scales,
		camera: cameraRig, kindLookup: kindLookup, actorLookup: actorLookup,
		fxSys: fxSys, vm: vm, audio: audioDirector,
		keys: make(map[int]bool), mouse: make(map[int]bool),
	}
	return scene, nil
}
