package levels

type VolumeProps struct {
	Size   *Vec3   `json:"size,omitempty"`
	Radius float32 `json:"radius,omitempty"`
	Offset *Vec3   `json:"offset,omitempty"`
}

// ResolveVolume returns the trigger box size or radius for an entity. The
// trigger volume is centred on the entity position plus Offset.
func (v VolumeProps) ResolveVolume(default_size Vec3) (Vec3, float32) {

	if v.Radius > 0 {
		return Vec3{}, v.Radius
	} else if v.Size != nil {
		return *v.Size, 0
	} else {
		return default_size, 0
	}

}

func (v VolumeProps) OffsetVector() Vec3 {

	if v.Offset != nil {
		return *v.Offset
	} else {
		return Vec3{}
	}

}
