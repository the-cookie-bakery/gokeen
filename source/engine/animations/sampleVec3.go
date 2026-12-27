package animations

import maths "gokeen/engine/mathematics"
import "sort"

func sampleVec3(keys []VectorKey, time float32) maths.Vec3 {

	if len(keys) != 0 {

		i := sort.Search(len(keys), func(i int) bool { return keys[i].Time >= time })
		if i == 0 {
			return keys[0].Value
		} else if i >= len(keys) {
			return keys[len(keys)-1].Value
		} else {

			a, b := keys[i-1], keys[i]
			span := b.Time - a.Time
			if span > maths.Epsilon {
				return a.Value.Lerp(b.Value, (time-a.Time)/span)
			} else {
				return b.Value
			}

		}

	} else {
		return maths.Vec3{}
	}

}
