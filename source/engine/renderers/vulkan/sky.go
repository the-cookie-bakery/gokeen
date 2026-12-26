package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"math"
	"unsafe"

	maths "gokeen/engine/mathematics"
	"gokeen/shaders"
)

type skyState struct {
	pipeline C.VkPipeline
	layout   C.VkPipelineLayout
}

type skyPush struct {
	InvViewProjection maths.Mat4
	CameraPos         [4]float32
	Zenith            [4]float32
	Horizon           [4]float32
	SunDirIntensity   [4]float32
}

func (r *Renderer) createSky() error {
	vert := C.CBytes(shaders.SkyVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.SkyFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_sky_pipeline(r.device, r.scenePass,
		(*C.uint32_t)(vert), C.size_t(len(shaders.SkyVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.SkyFragment)),
		&layout, &pipeline)
	if res != 0 {
		return fmt.Errorf("sky pipeline: %d", int(res))
	}
	r.sky = &skyState{pipeline: pipeline, layout: layout}
	return nil
}

func (r *Renderer) destroySky() {
	if r.sky == nil || r.device == nil {
		return
	}
	if r.sky.pipeline != nil {
		C.vkDestroyPipeline(r.device, r.sky.pipeline, nil)
	}
	if r.sky.layout != nil {
		C.vkDestroyPipelineLayout(r.device, r.sky.layout, nil)
	}
	r.sky = nil
}

func (r *Renderer) drawSky(cmd C.VkCommandBuffer) {
	r.drawSkyView(cmd, r.viewProjection, r.cameraPosition)
}

func (r *Renderer) drawSkyView(cmd C.VkCommandBuffer, viewProjection maths.Mat4, cameraPosition maths.Vec3) {
	if r.sky == nil {
		return
	}
	inv, ok := viewProjection.Inverse()
	if !ok {
		return
	}
	sun := maths.V3(-r.lightDirection[0], -r.lightDirection[1], -r.lightDirection[2])
	if sun.LengthSquared() < 1e-6 {
		sun = maths.V3(0, 1, 0)
	}
	sun = sun.Normalize()
	intensity := float32(math.Max(float64(r.lightColor[0]), math.Max(float64(r.lightColor[1]), float64(r.lightColor[2]))))
	if intensity < 0.2 {
		intensity = 0.2
	}
	if intensity > 2 {
		intensity = 2
	}
	push := skyPush{
		InvViewProjection: inv,
		CameraPos:         [4]float32{cameraPosition.X, cameraPosition.Y, cameraPosition.Z, 1},
		Zenith:            r.skyZenith,
		Horizon:           r.skyHorizon,
		SunDirIntensity:   [4]float32{sun.X, sun.Y, sun.Z, intensity},
	}
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.sky.pipeline)
	C.vkCmdPushConstants(cmd, r.sky.layout,
		C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
		0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
	C.vkCmdDraw(cmd, 3, 1, 0, 0)
}
