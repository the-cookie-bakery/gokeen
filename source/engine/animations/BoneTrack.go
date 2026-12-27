package animations

type BoneTrack struct {
	Bone     int32
	Position []VectorKey
	Scale    []VectorKey
	Rotation []QuatKey
}
