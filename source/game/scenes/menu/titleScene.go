package menu

import "gokeen/assets"
import "gokeen/engine/animations"
import "gokeen/engine/camera"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/render"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"
import arenaPres "gokeen/game/presentation/arena"

// The title set shares the renderer with play and is rebuilt on return.
type titleScene struct {
	keen      *vulkan.SkinnedInstance
	ship      *presentation.Spaceship
	particles *fx.System
}

func newTitleScene(r *vulkan.Renderer, store *assets.Store) (*titleScene, error) {

	scene := render.Scene{
		Resources:        presentation.AssetResources{Store: store},
		FallbackMaterial: "shared/material/debug/default",
		Environment: render.Environment{
			Daylight: true,
			Ambient:  [3]float32{.55, .47, .54},
			Sun:      &render.Sun{Direction: maths.V3(.55, -.84, -.64), Color: [3]float32{1, .88, .79}, Intensity: 1.55},
			Fog:      &render.Fog{Start: 20, End: 74, Color: [3]float32{.54, .18, .21}},
		},
	}
	r.SetPortalFrame(vulkan.PortalFrame{}, nil)
	r.SetScreenFX(vulkan.ScreenFX{})
	r.SetBlood(nil)
	title := &titleScene{particles: fx.NewSystem(42)}
	err := r.UploadScene(scene)
	if err == nil {

		var ground *vulkan.MeshInstance
		ground, err = presentation.AddMeshInstance(r, store, "shared/mesh/prop/mars_landing")
		if err == nil {
			ground.SetTransform(maths.M4Identity())
		}

	}
	if err == nil {
		title.ship, err = presentation.NewSpaceship(r, store, true)
	}
	if err == nil {
		title.keen, err = presentation.AddSkinnedInstance(r, store, "shared/mesh/character/keen_skinned",
			map[string]animations.ClipID{"watch": "shared/clip/character/keen_watch"})
	}
	if err == nil {

		title.keen.SetClip("watch")
		return title, nil

	} else {
		return nil, err
	}

}

func (t *titleScene) draw(r *vulkan.Renderer, dt float32) {

	w, h := r.Extent()
	if w <= 0 || h <= 0 {
		return
	}
	aspect := float32(w) / float32(h)
	up := maths.V3(0, 1, 0)
	view := camera.State{
		Eye: maths.V3(0, 3.2, 0), Target: maths.V3(0, 3.2, -1), Up: up,
		Projection: camera.Projection{Kind: camera.ProjectionPerspective, FieldOfView: .9273, Near: .05, Far: 110},
	}
	r.SetClipPlanes(view.Projection.Near, view.Projection.Far)
	r.SetCamera(view.ViewProjection(aspect), view.Eye)
	// Frame the two subjects independently of the centre navigation column.
	span := min(aspect, 2.1)
	portrait := max(1.43, 2.21/span)
	keen := maths.M4Translate(maths.V3(-.31*span*portrait, 2.13, -portrait))
	t.keen.SetTransform(keen.Mul(maths.M4Rotation(maths.QFromAxisAngle(up, .42))))
	dt = min(dt, .1)
	t.keen.Update(dt)
	t.particles.Update(dt)
	distance := max(11.5, 23/span)
	model := maths.M4Translate(maths.V3(.325*span*distance, 0, -distance))
	t.ship.Update(model.Mul(maths.M4Rotation(maths.QFromAxisAngle(up, -1.47))), t.particles, dt)
	t.particles.Build(view.Eye, maths.V3(1, 0, 0), up)
	r.SetFX(t.particles.Additive, t.particles.Alpha)
	arenaPres.ApplyFXLights(r, t.particles)

}
