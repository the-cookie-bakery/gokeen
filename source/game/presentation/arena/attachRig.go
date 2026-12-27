package arena

import "gokeen/assets"
import "gokeen/engine/animations"

// attachRig wires a procedural rig and an optional idle clip onto a
// rendered actor visual.
func attachRig(store *assets.Store, v *Visual, meshID assets.MeshID, spec animations.RigSpec, idle_clip animations.ClipID) {

	rig, sk, ok := buildLocomotionRig(store, meshID, spec)
	if ok == false {
		return
	}
	v.rig = rig
	v.rigSkeleton = &sk
	if idle_clip != "" {
		if clip, err := store.Clip(idle_clip); err == nil {
			v.rigClip = &clip
		}
	}
	if clip, err := store.Clip(animations.ClipID("shared/clip/enemy/" + spec.Name + "_die")); err == nil {
		v.deathClip = &clip
	}

}
