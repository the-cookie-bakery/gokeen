package main

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/scenes/arena"
import "fmt"
import "math"
import "os"
import "path/filepath"

func captureEntity(scene *arena.OffscreenScene, renderer *vulkan.Renderer, entity shotEntity, angles []float32,
	out_dir string, width, height, fov, distance float64, frames int) error {

	_ = width
	_ = height
	_ = fov
	names := map[int]string{0: "front", 90: "right", 180: "back", 270: "left"}
	paths := make([]string, 0, len(angles))
	for _, angle := range angles {

		degree := int(math.Round(float64(angle)))
		mod := ((degree % 360) + 360) % 360
		label, known := names[mod]
		if known == false {
			label = fmt.Sprintf("az%d", mod)
		}
		entity_height := heightsForKind(entity.kind)
		target := maths.V3(entity.position.X, entity.position.Y+entity_height*0.52, entity.position.Z)
		dist := float32(distance)
		if dist <= 0 {
			dist = float32(math.Max(2.6, float64(entity_height)*2.0))
		}
		rad := float32(degree) * maths.DegToRad
		eye := maths.V3(target.X+dist*float32(math.Sin(float64(rad))), target.Y+0.12,
			target.Z+dist*float32(math.Cos(float64(rad))))
		scene.SetCamera(eye, target, float32(fov)*maths.DegToRad)
		capture_err := error(nil)
		for i := 0; i < frames; i++ {

			_ = scene.Step(float32(1.0 / 60.0))
			if render_err := scene.Render(0, float32(1.0/30.0)); render_err != nil {

				capture_err = render_err
				break

			}
			if frame_err := renderer.Frame(); frame_err != nil {

				capture_err = frame_err
				break

			}

		}
		if capture_err == nil {

			out_path := filepath.Join(out_dir, fmt.Sprintf("%s_%s.png", entity.id, label))
			if save_err := renderer.SavePNG(out_path); save_err == nil {

				fmt.Println("capture", entity.id, label, "->", out_path)
				paths = append(paths, out_path)

			} else {
				return save_err
			}

		} else {
			return capture_err
		}

	}
	_ = os.MkdirAll(out_dir, 0o755)
	return stitchSheet(paths, filepath.Join(out_dir, fmt.Sprintf("%s_angles.png", entity.id)))

}
