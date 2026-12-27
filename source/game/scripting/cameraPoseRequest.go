package scripting

import enginecamera "gokeen/engine/camera"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/script"

// cameraPoseRequest builds an explicit eye/target camera request.
func cameraPoseRequest(args script.Args, kind enginecamera.RequestKind) enginecamera.Request {

	eye := maths.V3(args.Float("eye_x", 0), args.Float("eye_y", 0), args.Float("eye_z", 0))
	target := maths.V3(args.Float("target_x", 0), args.Float("target_y", 0), args.Float("target_z", 0))
	if _, has_target := args["target_x"]; has_target == false {
		if _, has_target_y := args["target_y"]; has_target_y == false {
			if _, has_target_z := args["target_z"]; has_target_z == false {

				target = eye.Add(maths.V3(0, 0, -1))
			}
		}
	}

	projection := enginecamera.ProjectionPerspective
	if args.String("projection", "perspective") == "orthographic" {

		projection = enginecamera.ProjectionOrthographic
	}

	request := enginecamera.Request{
		Kind: kind,
		State: enginecamera.State{
			Eye:    eye,
			Target: target,
			Up:     maths.V3(0, 1, 0),
			Projection: enginecamera.Projection{
				Kind:        projection,
				FieldOfView: args.Float("fov", 75*maths.DegToRad),
				Near:        args.Float("near", 0.05),
				Far:         args.Float("far", 250),
				OrthoHeight: args.Float("ortho_height", 2),
			},
		},
		Duration: args.Float("duration", 0),
		Easing:   args.String("easing", "smoothstep"),
		Shake:    args.Float("shake", 0),
	}
	if kind == enginecamera.RequestBlend && request.Duration <= 0 {

		request.Duration = 0.5
	}

	return request

}
