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

const (
	shadowMapSize      = 2048
	shadowCascadeCount = 3
	shadowMaxDistance  = float32(140)
)

// Near cascade gets full resolution; farther cascades use progressively
// smaller maps because their world-space texel footprint is already larger.
var shadowCascadeSizes = [shadowCascadeCount]int{2048, 1024, 512}

type shadowCascade struct {
	size      int
	image     C.VkImage
	memory    C.VkDeviceMemory
	view      C.VkImageView
	sampler   C.VkSampler
	fb        C.VkFramebuffer
	set       C.VkDescriptorSet
	ubo       C.VkBuffer
	uboMemory C.VkDeviceMemory
	uboMapped unsafe.Pointer
}

type shadowState struct {
	pass          C.VkRenderPass
	cascades      [shadowCascadeCount]shadowCascade
	setLayout     C.VkDescriptorSetLayout
	pool          C.VkDescriptorPool
	pipeStatic    C.VkPipeline
	layoutStatic  C.VkPipelineLayout
	pipeSkinned   C.VkPipeline
	layoutSkinned C.VkPipelineLayout
}

func (r *Renderer) createShadow() error {
	s := &shadowState{}
	if res := C.gk_vk_create_shadow_render_pass(r.device, r.depthFormat, &s.pass); res != 0 {
		return fmt.Errorf("shadow render pass: %d", int(res))
	}
	for i := 0; i < shadowCascadeCount; i++ {
		c := &s.cascades[i]
		c.size = shadowCascadeSizes[i]
		if res := C.gk_vk_create_shadow_target(r.device, r.physical, C.uint32_t(c.size), r.depthFormat,
			&c.image, &c.memory, &c.view, &c.sampler); res != 0 {
			r.destroyShadowState(s)
			return fmt.Errorf("shadow target %d: %d", i, int(res))
		}
		if res := C.gk_vk_create_framebuffer_depth(r.device, s.pass, c.view, C.uint32_t(c.size), C.uint32_t(c.size), &c.fb); res != 0 {
			r.destroyShadowState(s)
			return fmt.Errorf("shadow framebuffer %d: %d", i, int(res))
		}
		if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(64), C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT,
			&c.ubo, &c.uboMemory, &c.uboMapped); res != 0 {
			r.destroyShadowState(s)
			return fmt.Errorf("shadow uniform buffer %d: %d", i, int(res))
		}
	}
	if res := C.gk_vk_create_shadow_descriptor_layout(r.device, &s.setLayout); res != 0 {
		r.destroyShadowState(s)
		return fmt.Errorf("shadow descriptor layout: %d", int(res))
	}
	if res := C.gk_vk_create_descriptor_pool(r.device, shadowCascadeCount, &s.pool); res != 0 {
		r.destroyShadowState(s)
		return fmt.Errorf("shadow descriptor pool: %d", int(res))
	}
	sets := make([]C.VkDescriptorSet, shadowCascadeCount)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, s.pool, s.setLayout, shadowCascadeCount, &sets[0]); res != 0 {
		r.destroyShadowState(s)
		return fmt.Errorf("shadow descriptor sets: %d", int(res))
	}
	for i := range sets {
		s.cascades[i].set = sets[i]
		C.gk_vk_update_bone_descriptor(r.device, sets[i], s.cascades[i].ubo)
	}

	frag := C.CBytes(shaders.ShadowFragment)
	defer C.free(frag)
	makePipe := func(skinned int32, vert []byte) (C.VkPipelineLayout, C.VkPipeline, error) {
		vertBytes := C.CBytes(vert)
		defer C.free(vertBytes)
		var layout C.VkPipelineLayout
		var pipeline C.VkPipeline
		res := C.gk_vk_create_shadow_pipeline(r.device, s.pass, s.setLayout, r.boneLayout, C.int32_t(skinned),
			(*C.uint32_t)(vertBytes), C.size_t(len(vert)),
			(*C.uint32_t)(frag), C.size_t(len(shaders.ShadowFragment)),
			&layout, &pipeline)
		if res != 0 {
			return nil, nil, fmt.Errorf("shadow pipeline (skinned=%d): %d", skinned, int(res))
		}
		return layout, pipeline, nil
	}
	var err error
	if s.layoutStatic, s.pipeStatic, err = makePipe(0, shaders.ShadowVertex); err != nil {
		r.destroyShadowState(s)
		return err
	}
	if s.layoutSkinned, s.pipeSkinned, err = makePipe(1, shaders.ShadowSkinnedVertex); err != nil {
		r.destroyShadowState(s)
		return err
	}
	r.shadow = s
	return nil
}

func (r *Renderer) destroyShadow() {
	if r.shadow != nil {
		r.destroyShadowState(r.shadow)
		r.shadow = nil
	}
	r.shadowReady = false
}

func (r *Renderer) destroyShadowState(s *shadowState) {
	if s == nil || r.device == nil {
		return
	}
	for i := range s.cascades {
		c := &s.cascades[i]
		if c.fb != nil {
			C.vkDestroyFramebuffer(r.device, c.fb, nil)
			c.fb = nil
		}
		if c.image != nil || c.memory != nil || c.view != nil || c.sampler != nil {
			C.gk_vk_destroy_target(r.device, c.image, c.memory, c.view, c.sampler)
			c.image, c.memory, c.view, c.sampler = nil, nil, nil, nil
		}
		if c.ubo != nil || c.uboMemory != nil {
			if c.uboMapped != nil {
				C.vkUnmapMemory(r.device, c.uboMemory)
			}
			C.gk_vk_destroy_buffer(r.device, c.ubo, c.uboMemory)
			c.ubo, c.uboMemory, c.uboMapped = nil, nil, nil
		}
	}
	destroyPipe := func(pipe *C.VkPipeline, layout *C.VkPipelineLayout) {
		if *pipe != nil {
			C.vkDestroyPipeline(r.device, *pipe, nil)
			*pipe = nil
		}
		if *layout != nil {
			C.vkDestroyPipelineLayout(r.device, *layout, nil)
			*layout = nil
		}
	}
	destroyPipe(&s.pipeStatic, &s.layoutStatic)
	destroyPipe(&s.pipeSkinned, &s.layoutSkinned)
	if s.pool != nil {
		C.vkDestroyDescriptorPool(r.device, s.pool, nil)
		s.pool = nil
	}
	if s.setLayout != nil {
		C.vkDestroyDescriptorSetLayout(r.device, s.setLayout, nil)
		s.setLayout = nil
	}
	if s.pass != nil {
		C.vkDestroyRenderPass(r.device, s.pass, nil)
		s.pass = nil
	}
}

// SetShadowsEnabled toggles directional sun shadowing at runtime.
func (r *Renderer) SetShadowsEnabled(enabled bool) {
	if r != nil {
		r.shadowsEnabled = enabled
	}
}

func (r *Renderer) shadowDescriptorViews() ([shadowCascadeCount]C.VkImageView, [shadowCascadeCount]C.VkSampler) {
	var views [shadowCascadeCount]C.VkImageView
	var samplers [shadowCascadeCount]C.VkSampler
	fallbackView, fallbackSampler := C.VkImageView(nil), C.VkSampler(nil)
	if r.whiteTexture != nil {
		fallbackView, fallbackSampler = r.whiteTexture.view, r.whiteTexture.sampler
	}
	for i := 0; i < shadowCascadeCount; i++ {
		views[i], samplers[i] = fallbackView, fallbackSampler
		if r.shadow != nil && r.shadow.cascades[i].view != nil {
			views[i], samplers[i] = r.shadow.cascades[i].view, r.shadow.cascades[i].sampler
		}
	}
	return views, samplers
}

func unproject(inv maths.Mat4, x, y, z float32) maths.Vec3 {
	return inv.TransformPoint(maths.V3(x, y, z))
}

func (r *Renderer) computeShadowMatrix() bool {
	r.shadowReady = false
	if !r.shadowsEnabled || r.shadow == nil {
		return false
	}
	inv, ok := r.viewProjection.Inverse()
	if !ok {
		return false
	}
	nearCenter := unproject(inv, 0, 0, 0)
	farCenter := unproject(inv, 0, 0, 1)
	toFar := farCenter.Sub(nearCenter)
	if toFar.LengthSquared() < 1e-8 {
		return false
	}
	forward := toFar.Normalize()
	nearDist := nearCenter.Sub(r.cameraPosition).Length()
	farDist := farCenter.Sub(r.cameraPosition).Length()
	if !isFinite32(nearDist) || !isFinite32(farDist) || farDist <= nearDist || nearDist <= 0 {
		return false
	}
	if farDist-nearDist < 0.01 {
		return false
	}
	shadowFar := farDist
	if shadowFar > shadowMaxDistance {
		shadowFar = shadowMaxDistance
	}
	if shadowFar < nearDist+1 {
		shadowFar = nearDist + 1
	}
	nearClip := nearDist
	if nearClip < 0.01 {
		nearClip = 0.01
	}
	const cascadeCountF = float32(shadowCascadeCount)
	const lambda = float32(0.85)
	split := func(i int) float32 {
		p := float32(i) / cascadeCountF
		logSplit := nearClip * float32(math.Pow(float64(shadowFar/nearClip), float64(p)))
		linSplit := nearClip + (shadowFar-nearClip)*p
		return lambda*logSplit + (1-lambda)*linSplit
	}
	split0 := split(1)
	split1 := split(2)
	if split0 <= nearClip || split1 <= split0 || shadowFar <= split1 {
		return false
	}

	dir := maths.V3(r.lightDirection[0], r.lightDirection[1], r.lightDirection[2])
	if dir.LengthSquared() < 1e-8 {
		dir = maths.V3(0, -1, 0)
	}
	dir = dir.Normalize()
	up := maths.V3(0, 1, 0)
	if math.Abs(float64(dir.Dot(up))) > 0.95 {
		up = maths.V3(1, 0, 0)
	}

	var farCorners [4]maths.Vec3
	farCorners[0] = unproject(inv, -1, -1, 1)
	farCorners[1] = unproject(inv, 1, -1, 1)
	farCorners[2] = unproject(inv, 1, 1, 1)
	farCorners[3] = unproject(inv, -1, 1, 1)
	for _, c := range farCorners {
		if !c.IsFinite() {
			return false
		}
	}

	splits := [3][2]float32{
		{nearClip, split0},
		{split0, split1},
		{split1, shadowFar},
	}
	for cascade := 0; cascade < shadowCascadeCount; cascade++ {
		start, end := splits[cascade][0], splits[cascade][1]
		var corners [8]maths.Vec3
		for i := 0; i < 4; i++ {
			ray := farCorners[i].Sub(r.cameraPosition)
			corners[i] = r.cameraPosition.Add(ray.Scale(start / farDist))
			corners[4+i] = r.cameraPosition.Add(ray.Scale(end / farDist))
		}
		center := maths.Vec3{}
		for _, c := range corners {
			center = center.Add(c)
		}
		center = center.Scale(1.0 / 8.0)
		const lightPull = float32(200)
		lightView := maths.LookAtRH(center.Sub(dir.Scale(lightPull)), center, up)

		minX, minY, minZ := float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32)
		maxX, maxY, maxZ := float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32)
		for _, c := range corners {
			p := lightView.TransformPoint(c)
			if p.X < minX {
				minX = p.X
			}
			if p.X > maxX {
				maxX = p.X
			}
			if p.Y < minY {
				minY = p.Y
			}
			if p.Y > maxY {
				maxY = p.Y
			}
			if p.Z < minZ {
				minZ = p.Z
			}
			if p.Z > maxZ {
				maxZ = p.Z
			}
		}
		depthNear := -maxZ
		depthFar := -minZ
		near := depthNear - 90
		if near < 0.1 {
			near = 0.1
		}
		far := depthFar + 10
		if far <= near {
			far = near + 1
		}
		width := maxX - minX
		height := maxY - minY
		half := 0.5 * width
		if height*0.5 > half {
			half = 0.5 * height
		}
		if half < 1 {
			half = 1
		}
		half *= 1.08
		half += 0.25
		cascadeSize := float32(shadowCascadeSizes[cascade])
		texel := 2 * half / cascadeSize
		cx := float32(math.Round(float64((minX+maxX)*0.5/texel))) * texel
		cy := float32(math.Round(float64((minY+maxY)*0.5/texel))) * texel
		proj := maths.OrthographicRH(cx-half, cx+half, cy-half, cy+half, near, far)
		r.shadowVPs[cascade] = proj.Mul(lightView)
		r.shadowTexels[cascade] = 1 / cascadeSize
		bias := float32(0.11) / (far - near)
		if bias < 0.00035 {
			bias = 0.00035
		}
		if bias > 0.006 {
			bias = 0.006
		}
		r.shadowBiases[cascade] = bias
	}
	r.shadowSplits = [4]float32{split0, split1, shadowFar, 0.14}
	r.cameraForward = forward
	r.shadowReady = true
	return true
}

// ShadowCoversPoint reports whether a world point lies inside any active sun
// shadow cascade. Gameplay uses it to choose between a subtle grounding blob
// and a stronger fallback blob outside shadow coverage.
func (r *Renderer) ShadowCoversPoint(p maths.Vec3) bool {
	if r == nil || !r.shadowsEnabled || r.shadow == nil || !r.shadowReady {
		return false
	}
	for c := 0; c < shadowCascadeCount; c++ {
		clip := r.shadowVPs[c].TransformPoint(p)
		if clip.X >= -1 && clip.X <= 1 && clip.Y >= -1 && clip.Y <= 1 && clip.Z >= 0 && clip.Z <= 1 {
			return true
		}
	}
	return false
}

func isFinite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func (r *Renderer) drawShadowPass(cmd C.VkCommandBuffer) {
	s := r.shadow
	if s == nil || !r.shadowsEnabled || !r.shadowReady {
		return
	}
	for cascade := 0; cascade < shadowCascadeCount; cascade++ {
		c := &s.cascades[cascade]
		if c.uboMapped == nil || c.fb == nil || c.set == nil {
			continue
		}
		extent := C.VkExtent2D{width: C.uint32_t(c.size), height: C.uint32_t(c.size)}
		*(*maths.Mat4)(c.uboMapped) = r.shadowVPs[cascade]
		C.gk_vk_cmd_begin_shadow_pass(cmd, s.pass, c.fb, extent, C.float(1.0))

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.pipeStatic)
		set := c.set
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.layoutStatic, 0, 1, &set, 0, nil)
		drawStatic := func(d drawItem) {
			if d.mesh == nil {
				return
			}
			offset := C.VkDeviceSize(0)
			C.vkCmdBindVertexBuffers(cmd, 0, 1, &d.mesh.vertexBuffer, &offset)
			C.vkCmdBindIndexBuffer(cmd, d.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
			push := pushConstants{Model: d.model}
			C.vkCmdPushConstants(cmd, s.layoutStatic, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDrawIndexed(cmd, C.uint32_t(d.indexCount), 1, C.uint32_t(d.indexStart), 0, 0)
		}
		for _, d := range r.draws {
			drawStatic(d)
		}
		for _, inst := range r.instances {
			if inst == nil || inst.overlay || inst.portalOnly {
				continue
			}
			for _, d := range inst.draws {
				drawStatic(d)
			}
		}

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.pipeSkinned)
		for _, inst := range r.skinnedInstances {
			if inst == nil || inst.portalOnly {
				continue
			}
			for _, sub := range inst.submeshes {
				sets := []C.VkDescriptorSet{c.set, inst.boneSet}
				C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.layoutSkinned, 0, 2, &sets[0], 0, nil)
				offset := C.VkDeviceSize(0)
				C.vkCmdBindVertexBuffers(cmd, 0, 1, &inst.mesh.vertexBuffer, &offset)
				C.vkCmdBindIndexBuffer(cmd, inst.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
				push := pushConstants{Model: inst.model}
				C.vkCmdPushConstants(cmd, s.layoutSkinned, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT),
					0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
				C.vkCmdDrawIndexed(cmd, C.uint32_t(sub.indexCount), 1, C.uint32_t(sub.indexStart), 0, 0)
			}
		}
		C.gk_vk_cmd_end_pass(cmd)
	}
}
