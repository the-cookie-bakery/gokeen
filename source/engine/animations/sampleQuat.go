package animations

import maths "gokeen/engine/mathematics"
import "sort"

func sampleQuat(keys []QuatKey, time float32) maths.Quat {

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
				return a.Value.Slerp(b.Value, (time-a.Time)/span)
			} else {
				return b.Value
			}

		}

	} else {
		return maths.QIdentity()
	}

}
