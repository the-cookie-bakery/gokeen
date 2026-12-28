//go:build linux

package main

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/scenes/arena"
import "gokeen/levels"
import "flag"
import "fmt"
import _ "image/jpeg"
import "os"
import "path/filepath"
import "strings"

func main() {

	level_id := flag.String("level", "showcase_test", "showcase level id")
	ids := flag.String("ids", "keen_idle,keen_walk,keen_run,keen_attack,keen_die", "comma separated showcase or pickup entity ids")
	out_dir := flag.String("out", filepath.Join("source", "build", "showcase_shots"), "output directory")
	width := flag.Int("width", 720, "render width")
	height := flag.Int("height", 900, "render height")
	fov := flag.Float64("fov", 32.0, "vertical field of view in degrees")
	distance := flag.Float64("distance", 0.0, "camera distance (0 = automatic from entity height)")
	angles_raw := flag.String("angles", "0,90,180,270", "comma separated yaw angles in degrees")
	frames := flag.Int("frames", 3, "frames to render before capture")
	flag.Parse()

	pack, err := assets.LoadEmbedded()
	if err == nil {

		store, store_err := assets.NewStore(pack)
		if store_err == nil {

			library := levels.NewLibrary(levels.DefaultDir(), levels.StoreResolver{Store: store})
			level, _, load_err := library.Load(levels.LevelID(*level_id))
			if load_err == nil {

				renderer, render_err := vulkan.NewHeadless(*width, *height)
				if render_err == nil {

					renderer.SetPostSettings(0.9, true, true)
					renderer.SetShadowsEnabled(true)
					renderer.SetSSAOEnabled(true)
					host := &showcaseHost{store: store, renderer: renderer, library: library}
					scene, scene_err := arena.NewOffscreenScene(host, level)
					if scene_err == nil {

						runCapture(scene, renderer, level, *ids, *out_dir, *angles_raw, *width, *height, *fov, *distance, *frames)
						renderer.Destroy()
						return

					} else {

						renderer.Destroy()
						fmt.Fprintln(os.Stderr, scene_err)

					}

				} else {
					fmt.Fprintln(os.Stderr, render_err)
				}

			} else {
				fmt.Fprintln(os.Stderr, load_err)
			}

		} else {
			fmt.Fprintln(os.Stderr, store_err)
		}

	} else {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(1)

}

func runCapture(scene *arena.OffscreenScene, renderer *vulkan.Renderer, level *levels.Level, ids, out_dir, angles_raw string, width, height int, fov, distance float64, frames int) {

	entities := loadEntities(level)
	angles, err := parseFloats(angles_raw)
	if err != nil {

		fmt.Fprintln(os.Stderr, err)
		return

	}
	if err = os.MkdirAll(out_dir, 0o755); err == nil {

		for _, raw_id := range strings.Split(ids, ",") {

			id := strings.TrimSpace(raw_id)
			entity, ok := entities[id]
			if ok == true {

				if cap_err := captureEntity(scene, renderer, entity, angles, out_dir, float64(width), float64(height), fov, distance, frames); cap_err != nil {
					fmt.Fprintln(os.Stderr, cap_err)
				}

			} else {
				fmt.Fprintln(os.Stderr, "missing showcase entity", id)
			}

		}

	} else {
		fmt.Fprintln(os.Stderr, err)
	}

}
