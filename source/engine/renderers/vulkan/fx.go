package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"

	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/shaders"
)

type fxPushConstants struct {
	ViewProjection maths.Mat4
	DepthParams    [4]float32 // x=near, y=far, z=time, w=unused
	ClipPlane      [4]float32
}

type fxState struct {
	descriptorLayout C.VkDescriptorSetLayout
	pool             C.VkDescriptorPool
	set              C.VkDescriptorSet
	texture          *gpuTexture
	pipelineAlpha    C.VkPipeline
	layoutAlpha      C.VkPipelineLayout
	pipelineAdd      C.VkPipeline
	layoutAdd        C.VkPipelineLayout
	buffer           C.VkBuffer
	memory           C.VkDeviceMemory
	mapped           unsafe.Pointer
	capacity         int
	alphaStart       int
	alphaCount       int
	addStart         int
	addCount         int
	additive         []fx.Vertex
	alpha            []fx.Vertex
	framebuffer      C.VkFramebuffer
	portalSets       []C.VkDescriptorSet
}

func (r *Renderer) createFX() error {
	if unsafe.Sizeof(fx.Vertex{}) != 44 {
		return fmt.Errorf("unexpected FX vertex size %d", unsafe.Sizeof(fx.Vertex{}))
	}
	if r.post == nil {
		return fmt.Errorf("fx requires post targets")
	}
	f := &fxState{capacity: 65536}
	if res := C.gk_vk_create_fx_descriptor_layout(r.device, &f.descriptorLayout); res != 0 {
		return fmt.Errorf("fx descriptor layout: %d", int(res))
	}
	if res := C.gk_vk_create_descriptor_pool(r.device, maxPortalViews+1, &f.pool); res != 0 {
		r.destroyFXState(f)
		return fmt.Errorf("fx descriptor pool: %d", int(res))
	}
	tex, err := r.uploadTexturePixels(fx.AtlasSize, fx.AtlasSize, fx.Atlas())
	if err != nil {
		r.destroyFXState(f)
		return fmt.Errorf("fx atlas: %w", err)
	}
	f.texture = tex
	sets := make([]C.VkDescriptorSet, maxPortalViews+1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, f.pool, f.descriptorLayout, C.uint32_t(len(sets)), &sets[0]); res != 0 {
		r.destroyFXState(f)
		return fmt.Errorf("fx descriptor set: %d", int(res))
	}
	f.set = sets[0]
	f.portalSets = sets[1:]
	C.gk_vk_update_fx_descriptor(r.device, f.set, tex.view, tex.sampler, r.depthView, r.post.depthSampler)
	if res := C.gk_vk_create_framebuffer_color(r.device, r.fxPass, r.post.sceneView,
		C.uint32_t(r.width), C.uint32_t(r.height), &f.framebuffer); res != 0 {
		r.destroyFXState(f)
		return fmt.Errorf("fx framebuffer: %d", int(res))
	}

	vert := C.CBytes(shaders.FXVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.FXFragment)
	defer C.free(frag)
	makePipe := func(additive int32) (C.VkPipelineLayout, C.VkPipeline, error) {
		var layout C.VkPipelineLayout
		var pipeline C.VkPipeline
		res := C.gk_vk_create_fx_pipeline(r.device, r.fxPass, f.descriptorLayout, C.int32_t(additive),
			(*C.uint32_t)(vert), C.size_t(len(shaders.FXVertex)),
			(*C.uint32_t)(frag), C.size_t(len(shaders.FXFragment)),
			&layout, &pipeline)
		if res != 0 {
			return nil, nil, fmt.Errorf("fx pipeline (additive=%d): %d", additive, int(res))
		}
		return layout, pipeline, nil
	}
	layoutA, pipeA, err := makePipe(0)
	if err != nil {
		r.destroyFXState(f)
		return err
	}
	f.layoutAlpha, f.pipelineAlpha = layoutA, pipeA
	layoutAdd, pipeAdd, err := makePipe(1)
	if err != nil {
		r.destroyFXState(f)
		return err
	}
	f.layoutAdd, f.pipelineAdd = layoutAdd, pipeAdd

	size := C.VkDeviceSize(f.capacity * int(unsafe.Sizeof(fx.Vertex{})))
	if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
		&f.buffer, &f.memory, &f.mapped); res != 0 {
		r.destroyFXState(f)
		return fmt.Errorf("fx vertex buffer: %d", int(res))
	}
	r.fx = f
	return nil
}

func (r *Renderer) destroyFX() {
	if r.fx != nil {
		r.destroyFXState(r.fx)
		r.fx = nil
	}
}

func (r *Renderer) destroyFXState(f *fxState) {
	if f == nil || r.device == nil {
		return
	}
	if f.framebuffer != nil {
		C.vkDestroyFramebuffer(r.device, f.framebuffer, nil)
		f.framebuffer = nil
	}
	if f.buffer != nil || f.memory != nil {
		if f.mapped != nil {
			C.vkUnmapMemory(r.device, f.memory)
			f.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, f.buffer, f.memory)
		f.buffer, f.memory = nil, nil
	}
	if f.texture != nil {
		C.gk_vk_destroy_texture(r.device, f.texture.image, f.texture.memory, f.texture.view, f.texture.sampler)
		f.texture = nil
	}
	destroyPipe := func(p C.VkPipeline, l C.VkPipelineLayout) {
		if p != nil {
			C.vkDestroyPipeline(r.device, p, nil)
		}
		if l != nil {
			C.vkDestroyPipelineLayout(r.device, l, nil)
		}
	}
	destroyPipe(f.pipelineAlpha, f.layoutAlpha)
	destroyPipe(f.pipelineAdd, f.layoutAdd)
	if f.pool != nil {
		C.vkDestroyDescriptorPool(r.device, f.pool, nil)
		f.pool = nil
	}
	if f.descriptorLayout != nil {
		C.vkDestroyDescriptorSetLayout(r.device, f.descriptorLayout, nil)
		f.descriptorLayout = nil
	}
}

// SetFX replaces the alpha and additive world-space FX vertex lists for the
// next frame. Slices are copied because callers reuse their batch storage.
func (r *Renderer) SetFX(additive, alpha []fx.Vertex) {
	if r.fx == nil {
		return
	}
	r.fx.additive = append(r.fx.additive[:0], additive...)
	r.fx.alpha = append(r.fx.alpha[:0], alpha...)
}

func (r *Renderer) uploadFX() error {
	f := r.fx
	if f == nil {
		return nil
	}
	f.alphaCount, f.addCount = 0, 0
	total := len(f.alpha) + len(f.additive)
	if total == 0 {
		return nil
	}
	f.alphaStart = 0
	f.alphaCount = len(f.alpha)
	f.addStart = len(f.alpha)
	f.addCount = len(f.additive)
	if total > f.capacity {
		newCap := f.capacity
		for newCap < total {
			newCap *= 2
		}
		C.vkDeviceWaitIdle(r.device)
		if f.mapped != nil {
			C.vkUnmapMemory(r.device, f.memory)
			f.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, f.buffer, f.memory)
		f.buffer, f.memory = nil, nil
		size := C.VkDeviceSize(newCap * int(unsafe.Sizeof(fx.Vertex{})))
		if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
			&f.buffer, &f.memory, &f.mapped); res != 0 {
			return fmt.Errorf("grow fx vertex buffer: %d", int(res))
		}
		f.capacity = newCap
	}
	if f.mapped == nil {
		return nil
	}
	dst := unsafe.Slice((*fx.Vertex)(f.mapped), f.capacity)
	copy(dst[:len(f.alpha)], f.alpha)
	copy(dst[len(f.alpha):], f.additive)
	return nil
}

func (r *Renderer) drawFXPass(cmd C.VkCommandBuffer) {
	f := r.fx
	if f == nil || f.buffer == nil || f.framebuffer == nil || r.fxPass == nil {
		return
	}
	if f.alphaCount == 0 && f.addCount == 0 {
		return
	}
	C.gk_vk_cmd_begin_pass(cmd, r.fxPass, f.framebuffer, r.swapExtent, 0, 0, 0, 0, 0)
	offset := C.VkDeviceSize(0)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &f.buffer, &offset)
	push := fxPushConstants{
		ViewProjection: r.viewProjection,
		DepthParams:    [4]float32{r.nearPlane, r.farPlane, r.time, 0},
		ClipPlane:      [4]float32{0, 0, 0, 1},
	}
	if f.alphaCount > 0 {
		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.pipelineAlpha)
		set := f.set
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.layoutAlpha, 0, 1, &set, 0, nil)
		C.vkCmdPushConstants(cmd, f.layoutAlpha, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDraw(cmd, C.uint32_t(f.alphaCount), 1, C.uint32_t(f.alphaStart), 0)
	}
	if f.addCount > 0 {
		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.pipelineAdd)
		set := f.set
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.layoutAdd, 0, 1, &set, 0, nil)
		C.vkCmdPushConstants(cmd, f.layoutAdd, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDraw(cmd, C.uint32_t(f.addCount), 1, C.uint32_t(f.addStart), 0)
	}
	C.gk_vk_cmd_end_pass(cmd)
}
