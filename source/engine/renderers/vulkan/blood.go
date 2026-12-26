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
	"gokeen/shaders"
)

type bloodState struct {
	descriptorLayout C.VkDescriptorSetLayout
	pool             C.VkDescriptorPool
	set              C.VkDescriptorSet
	portalSets       []C.VkDescriptorSet
	texture          *gpuTexture
	pipeline         C.VkPipeline
	layout           C.VkPipelineLayout
	buffer           C.VkBuffer
	memory           C.VkDeviceMemory
	mapped           unsafe.Pointer
	capacity         int
	count            int
	vertices         []fx.BloodVertex
}

func (r *Renderer) createBlood() error {
	if unsafe.Sizeof(fx.BloodVertex{}) != 64 {
		return fmt.Errorf("unexpected blood vertex size %d", unsafe.Sizeof(fx.BloodVertex{}))
	}
	b := &bloodState{capacity: 8192}
	if res := C.gk_vk_create_blood_descriptor_layout(r.device, &b.descriptorLayout); res != 0 {
		return fmt.Errorf("blood descriptor layout: %d", int(res))
	}
	if res := C.gk_vk_create_blood_pool(r.device, &b.pool); res != 0 {
		r.destroyBloodState(b)
		return fmt.Errorf("blood descriptor pool: %d", int(res))
	}
	// The blood descriptor pool allocates maxPortalViews+1 sets.
	tex, err := r.uploadTexturePixels(fx.BloodAtlasSize, fx.BloodAtlasSize, fx.BloodAtlas())
	if err != nil {
		r.destroyBloodState(b)
		return fmt.Errorf("blood atlas: %w", err)
	}
	b.texture = tex
	sets := make([]C.VkDescriptorSet, maxPortalViews+1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, b.pool, b.descriptorLayout, C.uint32_t(len(sets)), &sets[0]); res != 0 {
		r.destroyBloodState(b)
		return fmt.Errorf("blood descriptor set: %d", int(res))
	}
	b.set = sets[0]
	b.portalSets = sets[1:]

	vert := C.CBytes(shaders.BloodVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.BloodFragment)
	defer C.free(frag)
	if res := C.gk_vk_create_blood_pipeline(r.device, r.scenePass, b.descriptorLayout,
		(*C.uint32_t)(vert), C.size_t(len(shaders.BloodVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.BloodFragment)),
		&b.layout, &b.pipeline); res != 0 {
		r.destroyBloodState(b)
		return fmt.Errorf("blood pipeline: %d", int(res))
	}
	size := C.VkDeviceSize(b.capacity * int(unsafe.Sizeof(fx.BloodVertex{})))
	if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
		&b.buffer, &b.memory, &b.mapped); res != 0 {
		r.destroyBloodState(b)
		return fmt.Errorf("blood vertex buffer: %d", int(res))
	}
	r.blood = b
	return nil
}

func (r *Renderer) destroyBlood() {
	if r.blood != nil {
		r.destroyBloodState(r.blood)
		r.blood = nil
	}
}

func (r *Renderer) destroyBloodState(b *bloodState) {
	if b == nil || r.device == nil {
		return
	}
	if b.buffer != nil || b.memory != nil {
		if b.mapped != nil {
			C.vkUnmapMemory(r.device, b.memory)
			b.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, b.buffer, b.memory)
		b.buffer, b.memory = nil, nil
	}
	if b.texture != nil {
		C.gk_vk_destroy_texture(r.device, b.texture.image, b.texture.memory, b.texture.view, b.texture.sampler)
		b.texture = nil
	}
	if b.pipeline != nil {
		C.vkDestroyPipeline(r.device, b.pipeline, nil)
	}
	if b.layout != nil {
		C.vkDestroyPipelineLayout(r.device, b.layout, nil)
	}
	if b.pool != nil {
		C.vkDestroyDescriptorPool(r.device, b.pool, nil)
		b.pool = nil
	}
	if b.descriptorLayout != nil {
		C.vkDestroyDescriptorSetLayout(r.device, b.descriptorLayout, nil)
		b.descriptorLayout = nil
	}
}

// SetBlood replaces the lit blood decal vertex list for the next frame.
func (r *Renderer) SetBlood(vertices []fx.BloodVertex) {
	if r == nil || r.blood == nil {
		return
	}
	r.blood.vertices = append(r.blood.vertices[:0], vertices...)
}

func (r *Renderer) uploadBlood() error {
	b := r.blood
	if b == nil {
		return nil
	}
	b.count = 0
	if len(b.vertices) == 0 {
		return nil
	}
	if len(b.vertices) > b.capacity {
		newCap := b.capacity
		for newCap < len(b.vertices) {
			newCap *= 2
		}
		C.vkDeviceWaitIdle(r.device)
		if b.mapped != nil {
			C.vkUnmapMemory(r.device, b.memory)
			b.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, b.buffer, b.memory)
		b.buffer, b.memory = nil, nil
		size := C.VkDeviceSize(newCap * int(unsafe.Sizeof(fx.BloodVertex{})))
		if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
			&b.buffer, &b.memory, &b.mapped); res != 0 {
			return fmt.Errorf("grow blood vertex buffer: %d", int(res))
		}
		b.capacity = newCap
	}
	if b.mapped == nil {
		return nil
	}
	dst := unsafe.Slice((*fx.BloodVertex)(b.mapped), b.capacity)
	copy(dst, b.vertices)
	b.count = len(b.vertices)

	views, samplers := r.shadowDescriptorViews()
	C.gk_vk_update_blood_descriptors(r.device, b.set, r.uniformBuffer,
		b.texture.view, b.texture.sampler,
		views[0], samplers[0], views[1], samplers[1], views[2], samplers[2])
	return nil
}

func (r *Renderer) drawBlood(cmd C.VkCommandBuffer) {
	b := r.blood
	if b == nil || b.buffer == nil || b.count == 0 {
		return
	}
	offset := C.VkDeviceSize(0)
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, b.pipeline)
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, b.layout, 0, 1, &b.set, 0, nil)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &b.buffer, &offset)
	C.vkCmdDraw(cmd, C.uint32_t(b.count), 1, 0, 0)
}

func (r *Renderer) drawBloodPortal(cmd C.VkCommandBuffer, slot int, vb *portalViewBuffer) {
	b := r.blood
	if b == nil || vb == nil || vb.bloodBuf == nil || vb.bloodCount == 0 || slot >= len(b.portalSets) {
		return
	}
	offset := C.VkDeviceSize(0)
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, b.pipeline)
	set := b.portalSets[slot]
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, b.layout, 0, 1, &set, 0, nil)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &vb.bloodBuf, &offset)
	C.vkCmdDraw(cmd, C.uint32_t(vb.bloodCount), 1, 0, 0)
}
