package editor

import maths "gokeen/engine/mathematics"
import "gokeen/levels"

func entityTriggerBox(e levels.EntitySpec) (center, size maths.Vec3, ok bool) {

	var vp levels.VolumeProps
	switch e.Type {

	case "checkpoint":
		p, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
		if err == nil {
			vp = p.VolumeProps
		} else {
			return maths.Vec3{}, maths.Vec3{}, false
		}

	case "exit", "level_exit":
		p, err := levels.DecodeEntityProps[levels.ExitProps](e)
		if err == nil {
			vp = p.VolumeProps
		} else {
			return maths.Vec3{}, maths.Vec3{}, false
		}

	case "sublevel_door":
		p, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
		if err == nil {
			vp = p.VolumeProps
		} else {
			return maths.Vec3{}, maths.Vec3{}, false
		}

	case "transport_door":
		p, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
		if err == nil {
			vp = p.VolumeProps
		} else {
			return maths.Vec3{}, maths.Vec3{}, false
		}

	default:
		return maths.Vec3{}, maths.Vec3{}, false

	}
	sz, radius := vp.ResolveVolume(levels.Vec3{2, 3, 2})
	center = e.Transform.Position.Vector().Add(vp.OffsetVector().Vector())
	if radius > 0 {

		d := radius * 2
		return center, maths.V3(d, d, d), true

	}
	return center, sz.Vector(), true

}
