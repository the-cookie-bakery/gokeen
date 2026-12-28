//go:build linux

package vulkan

// ShimmerPreviewBox is a world-space box drawn with the same animated portal
// shimmer material used by fallback portal surfaces. The Elder uses it to
// preview the exact dimensions of pending creations.
type ShimmerPreviewBox struct {
	Center mathsVec3
	Size   mathsVec3
	Yaw    float32
	Tint   [4]float32
	Ice    bool
	Cracks float32
}
