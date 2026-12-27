package vulkan

// DynamicLight is a transient world light (muzzle flash, impacts, etc.).
type DynamicLight struct {
	Position  mathsVec3
	Color     [3]float32
	Radius    float32
	Intensity float32
}
