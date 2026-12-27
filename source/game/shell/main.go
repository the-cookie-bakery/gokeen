package shell

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"gokeen/assets"
	"gokeen/engine/audio"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/campaign"
	"gokeen/game/editor"
	arenaScene "gokeen/game/scenes/arena"
	"gokeen/game/scenes/menu"
	"gokeen/game/settings"
	"gokeen/levels"
)

type Config struct {
	Width         int
	Height        int
	Fullscreen    bool
	Frames        int
	Title         string
	YorpCount     int
	GargCount     int
	VorticonCount int
	Menu          bool
	LevelsDir     string
	Edit          bool
}

// gameRuntime is the shell's shared service wiring. Gameplay and UI behavior
// live in presentation/scenes packages; methods here adapt the runtime to
// those package Host interfaces.
type gameRuntime struct {
	window          *sdl2.Window
	renderer        *vulkan.Renderer
	store           *assets.Store
	pack            *assets.Pack
	cfg             Config
	frameCount      int
	signals         chan os.Signal
	uiMouseX        float32
	uiMouseY        float32
	lastMenuMessage string
	audio           *audio.Mixer
	settings        settings.Settings
	library         *levels.Library
	pendingSpawn    string
	inPlaytest      bool
	campaign        *campaign.State
}

func Run(cfg Config, start levels.LevelID) error {
	pack, err := assets.LoadEmbedded()
	if err != nil {
		return fmt.Errorf("load embedded assets: %w", err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		return fmt.Errorf("validate embedded assets: %w", err)
	}
	if err := sdl2.Init(); err != nil {
		return err
	}
	defer sdl2.Quit()
	window, err := sdl2.CreateWindow(cfg.Title, cfg.Width, cfg.Height, cfg.Fullscreen)
	if err != nil {
		return err
	}
	defer window.Destroy()
	defer func() {
		// Guaranteed cleanup on every return/panic path: drop relative mouse
		// mode, release grabs and restore the visible arrow cursor.
		window.ReleaseMouse()
		window.SetCursorVisible(true)
		window.RestoreCursor()
	}()
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	defer signal.Stop(signals)
	renderer, err := vulkan.New(window, cfg.Width, cfg.Height)
	if err != nil {
		return err
	}
	defer renderer.Destroy()
	loadedSettings := loadSettings()
	renderer.SetPostSettings(loadedSettings.Exposure, loadedSettings.Bloom, loadedSettings.FXAA)
	renderer.SetShadowsEnabled(loadedSettings.Shadows)
	renderer.SetSSAOEnabled(loadedSettings.SSAO)

	var mixer *audio.Mixer
	if dev, aerr := sdl2.OpenAudio(); aerr == nil {
		clips := make(map[audio.ClipID]audio.Clip, len(pack.Audio))
		for id, source := range pack.Audio {
			clips[audio.ClipID(id)] = audio.Clip{
				ID: audio.ClipID(id), Name: source.Name, Channels: source.Channels, Rate: source.Rate, PCM: source.PCM,
			}
		}
		mixer = audio.NewMixer(clips, dev)
		mixer.SetVolumes(loadedSettings.MasterVolume, loadedSettings.SFXVolume, 0.85, loadedSettings.AmbienceVolume)
		mixer.Start()
		defer mixer.Close()
	}
	levelDir := cfg.LevelsDir
	if levelDir == "" {
		levelDir = levels.DefaultDir()
	}
	rt := &gameRuntime{
		window: window, renderer: renderer, store: store, pack: pack, cfg: cfg,
		signals: signals, audio: mixer, settings: loadedSettings,
		library:  levels.NewLibrary(levelDir, levels.StoreResolver{Store: store}),
		campaign: campaign.LoadState(),
	}
	if cfg.Menu {
		return menu.Run(rt)
	}
	if cfg.Edit {
		_, _, err := editor.Run(editorHost{runtime: rt}, start)
		return err
	}
	window.CaptureMouse()
	current := start
	for {
		next, quit, err := rt.PlayArena(current)
		if err != nil {
			return err
		}
		if quit || next == "" || next == arenaScene.MenuSentinel {
			return nil
		}
		current = levels.LevelID(next)
	}
}

// RunEditor configures the shared shell for standalone editor execution.
func RunEditor(cfg Config, start levels.LevelID) error {
	cfg.Menu = false
	cfg.Edit = true
	return Run(cfg, start)
}
