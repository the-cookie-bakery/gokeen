package animations

import maths "gokeen/engine/mathematics"

// Sample evaluates a clip at the given time in seconds and returns local bone
// transforms. Missing tracks keep the skeleton bind-pose local transform.
func Sample(skeleton *Skeleton, clip *Clip, time float32) []maths.Transform {

	local := make([]maths.Transform, len(skeleton.Bones))
	for i, bone := range skeleton.Bones {
		local[i] = bone.Local
	}
	if (clip == nil || len(clip.Tracks) == 0) == false {

		if clip.Duration > 0 {
			if clip.Loop == true {
				time = float32(int(time*1000)%int(clip.Duration*1000)) / 1000
			} else {

				if time < 0 {
					time = 0
				}
				if time > clip.Duration {
					time = clip.Duration
				}

			}
		}
		for _, track := range clip.Tracks {

			if track.Bone < 0 || int(track.Bone) >= len(local) {
				continue
			}
			tr := local[track.Bone]
			if len(track.Position) > 0 {
				tr.Position = sampleVec3(track.Position, time)
			}
			if len(track.Scale) > 0 {
				tr.Scale = sampleVec3(track.Scale, time)
			}
			if len(track.Rotation) > 0 {
				tr.Rotation = sampleQuat(track.Rotation, time)
			}
			local[track.Bone] = tr

		}
		return local

	} else {
		return local
	}

}
