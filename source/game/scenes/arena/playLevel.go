package arena

import "gokeen/engine/runtime"
import "gokeen/game/netplay"
import "gokeen/game/session"
import "gokeen/levels"
import "time"

func playLevel(host Host, level *levels.Level, players []session.PlayerConfig, host_net *netplay.Host, entry_spawn string) (next string, quit bool, err error) {

	scene, err := newLevelSession(host, level, players, host_net, entry_spawn)
	if err == nil {

		defer scene.audio.StopArenaAmbience()
		config := runtime.DefaultConfig()
		config.FixedStep = 1.0 / 120.0
		config.MaxFrameTime = 0.1
		config.MaxSteps = 16
		config.FrameLimit = 2 * time.Millisecond
		rt := runtime.NewRuntime(config, &arenaDriver{session: scene})
		scene.loop = rt
		rt.SetScene(scene)
		if err := rt.Run(); err == nil {

			if campaign_state := host.Campaign(); campaign_state != nil && host.InPlaytest() == false && level.EffectiveMode() == levels.ModeCampaign {

				if scene.levelCompleted == true {

					campaign_state.CaptureFromSession(scene.sim)
					if scene.next == MenuSentinel {
						scene.next = ""
					}
					campaign_state.CompleteLevel(string(level.ID), scene.next)

				}
				if err := campaign_state.Save(); err != nil {
					return "", false, err
				}

			}
			return scene.next, scene.quit, nil

		} else {
			return "", false, err
		}

	} else {
		return "", false, err
	}

}
