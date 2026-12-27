package assets

import "gokeen/engine/animations"
import "fmt"

func validateVectorKeys(keys []animations.VectorKey) error {

	last := float32(-1)
	for i, k := range keys {

		if finite32(k.Time) == false || k.Time < last {
			return fmt.Errorf("assets.ValidateVectorKeys: Invalid or unsorted key time at %d", i)
		} else if k.Value.IsFinite() == false {
			return fmt.Errorf("assets.ValidateVectorKeys: non-finite value at key %d", i)
		} else {
			last = k.Time
		}

	}
	return nil

}
