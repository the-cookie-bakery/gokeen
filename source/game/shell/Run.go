package shell

import "gokeen/assets"
import "gokeen/engine/audio"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/campaign"
import "gokeen/game/editor"
import arenaScene "gokeen/game/scenes/arena"
import "gokeen/game/scenes/menu"
import "gokeen/levels"
import "fmt"
import "os"
import "os/signal"
import "syscall"

func Run(cfg Config, start levels.LevelID) error {

	pack, err := assets.LoadEmbedded()
	if err == nil {

		store, err := assets.NewStore(pack)
		if err == nil {
			if err := sdl2.Init(); err == nil {

				defer sdl2.Quit()
				window, err := sdl2.CreateWindow(cfg.Title, cfg.Width, cfg.Height, cfg.Fullscreen)
				if err == nil {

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
					if err == nil {

						defer renderer.Destroy()
						loaded_settings := loadSettings()
						renderer.SetPostSettings(loaded_settings.Exposure, loaded_settings.Bloom, loaded_settings.FXAA)
						renderer.SetShadowsEnabled(loaded_settings.Shadows)
						renderer.SetSSAOEnabled(loaded_settings.SSAO)

						var mixer *audio.Mixer
						if dev, aerr := sdl2.OpenAudio(); aerr == nil {

							clips := make(map[audio.ClipID]audio.Clip, len(pack.Audio))
							for id, source := range pack.Audio {
								clips[audio.ClipID(id)] = audio.Clip{
									ID: audio.ClipID(id), Name: source.Name, Channels: source.Channels, Rate: source.Rate, PCM: source.PCM,
								}
							}
							mixer = audio.NewMixer(clips, dev)
							mixer.SetVolumes(loaded_settings.MasterVolume, loaded_settings.SFXVolume, 0.85, loaded_settings.AmbienceVolume)
							mixer.Start()
							defer mixer.Close()

						}
						level_dir := cfg.LevelsDir
						if level_dir == "" {
							level_dir = levels.DefaultDir()
						}
						rt := &gameRuntime{
							window: window, renderer: renderer, store: store, pack: pack, cfg: cfg,
							signals: signals, audio: mixer, settings: loaded_settings,
							library:  levels.NewLibrary(level_dir, levels.StoreResolver{Store: store}),
							campaign: campaign.LoadState(),
						}
						if cfg.Menu == false {

							if cfg.Edit == true {

								_, _, err := editor.Run(editorHost{runtime: rt}, start)
								return err

							}
							window.CaptureMouse()
							current := start
							for {

								next, quit, err := rt.PlayArena(current)
								if err == nil {
									if quit || next == "" || next == arenaScene.MenuSentinel {
										return nil
									} else {
										current = levels.LevelID(next)
									}
								} else {
									return err
								}

							}

						} else {
							return menu.Run(rt)
						}

					} else {
						return err
					}

				} else {
					return err
				}

			} else {
				return err
			}
		} else {
			return fmt.Errorf("shell.Run: Validate embedded assets: %w", err)
		}

	} else {
		return fmt.Errorf("shell.Run: Load embedded assets: %w", err)
	}

}
