//go:build linux

package vulkan

/*
#cgo LDFLAGS: -lvulkan
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

import maths "gokeen/engine/mathematics"

// ShimmerPreviewBox is a world-space box drawn with the same animated portal
// shimmer material used by fallback portal surfaces. The Elder uses it to
// preview the exact dimensions of pending creations.
type ShimmerPreviewBox struct {
	Center mathsVec3
	Size   mathsVec3
	Yaw    float32
	Tint   [4]float32
}

// SetShimmerPreviewBoxes replaces the world-space boxes drawn with the portal
// shimmer pipeline. The slice is copied.
func (r *Renderer) SetShimmerPreviewBoxes(boxes []ShimmerPreviewBox) {
	if r == nil {
		return
	}
	r.shimmerBoxes = append(r.shimmerBoxes[:0], boxes...)
}

func (r *Renderer) drawShimmerPreviewBoxes(cmd C.VkCommandBuffer, view_projection mathsMat4, width, height int) {
	p := r.portal
	if p == nil || p.previewPipe == nil || len(r.shimmerBoxes) == 0 || width <= 0 || height <= 0 {
		return
	}
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.previewPipe)
	for _, box := range r.shimmerBoxes {
		size := box.Size
		if size.LengthSquared() < 1e-8 {
			size = maths.V3(1, 1, 1)
		}
		rotation := maths.QFromAxisAngle(maths.V3(0, 1, 0), box.Yaw)
		ax := rotation.Rotate(maths.V3(1, 0, 0))
		ay := rotation.Rotate(maths.V3(0, 1, 0))
		az := rotation.Rotate(maths.V3(0, 0, 1))
		sx, sy, sz := size.X*0.5, size.Y*0.5, size.Z*0.5
		faces := []mathsMat4{
			boxFaceModel(box.Center.Add(ax.Scale(sx)), az.Scale(size.Z), ay.Scale(size.Y)),
			boxFaceModel(box.Center.Add(ax.Scale(-sx)), az.Scale(size.Z), ay.Scale(size.Y)),
			boxFaceModel(box.Center.Add(az.Scale(sz)), ax.Scale(size.X), ay.Scale(size.Y)),
			boxFaceModel(box.Center.Add(az.Scale(-sz)), ax.Scale(size.X), ay.Scale(size.Y)),
			boxFaceModel(box.Center.Add(ay.Scale(sy)), ax.Scale(size.X), az.Scale(size.Z)),
			boxFaceModel(box.Center.Add(ay.Scale(-sy)), ax.Scale(size.X), az.Scale(size.Z)),
		}
		tint := box.Tint
		if tint[3] <= 0 {
			tint = [4]float32{0.55, 0.84, 1.0, 1.0}
		}
		for _, model := range faces {
			push := portalPush{
				ViewProjection: view_projection,
				Model:          model,
				Tint:           tint,
				Viewport:       [4]float32{float32(width), float32(height), 1 / float32(width), r.time},
				ClipPlane:      [4]float32{0, 0, 0, 1},
			}
			C.vkCmdPushConstants(cmd, p.previewLayout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)
		}
	}
}

func boxFaceModel(center, axis_u, axis_v mathsVec3) mathsMat4 {
	return mathsMat4{
		axis_u.X, axis_u.Y, axis_u.Z, 0,
		axis_v.X, axis_v.Y, axis_v.Z, 0,
		0, 0, 0, 0,
		center.X, center.Y, center.Z, 1,
	}
}
