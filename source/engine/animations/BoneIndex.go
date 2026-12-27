package animations

// BoneIndex finds a bone by name in a skeleton, returning -1 when missing.
func BoneIndex(skeleton *Skeleton, name string) int {

	if skeleton != nil {

		for i, b := range skeleton.Bones {
			if b.Name == name {
				return i
			}
		}
		return -1

	} else {
		return -1
	}

}
