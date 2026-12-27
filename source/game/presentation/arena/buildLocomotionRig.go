package arena

import "gokeen/assets"
import "gokeen/engine/animations"

// buildLocomotionRig resolves the skeleton for a mesh and constructs a fresh
// per-instance rig.
func buildLocomotionRig(store *assets.Store, meshID assets.MeshID, spec animations.RigSpec) (*animations.LocomotionRig, animations.Skeleton, bool) {

	mesh, err := store.Mesh(meshID)
	if (err != nil || mesh.Skeleton == "") == false {

		sk, err := store.Skeleton(mesh.Skeleton)
		if err == nil {

			rig, err := animations.NewLocomotionRig(&sk, spec)
			if err == nil {
				return rig, sk, true
			} else {
				return nil, sk, false
			}

		} else {
			return nil, animations.Skeleton{}, false
		}

	} else {
		return nil, animations.Skeleton{}, false
	}

}
