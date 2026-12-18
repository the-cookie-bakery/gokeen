package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"

	"gokeen/engine/ui"
	"gokeen/shaders"
)

type uiState struct {
	pipeline         C.VkPipeline
	layout           C.VkPipelineLayout
	descriptorLayout C.VkDescriptorSetLayout
	pool             C.VkDescriptorPool
	set              C.VkDescriptorSet
	texture          *gpuTexture
	buffer           C.VkBuffer
	memory           C.VkDeviceMemory
	mapped           unsafe.Pointer
	capacity         int
	vertexCount      int
	vertices         []ui.Vertex
}

func (r *Renderer) createUI() error {
	if unsafe.Sizeof(ui.Vertex{}) != 32 {
		return fmt.Errorf("unexpected UI vertex size %d", unsafe.Sizeof(ui.Vertex{}))
	}
	u := &uiState{capacity: 65536}
	if res := C.gk_vk_create_ui_descriptor_layout(r.device, &u.descriptorLayout); res != 0 {
		return fmt.Errorf("ui descriptor layout: %d", int(res))
	}
	if res := C.gk_vk_create_descriptor_pool(r.device, 1, &u.pool); res != 0 {
		r.destroyUIState(u)
		return fmt.Errorf("ui descriptor pool: %d", int(res))
	}
	atlas := ui.FontAtlas()
	tex, err := r.uploadTexturePixels(ui.AtlasWidth, ui.AtlasHeight, atlas)
	if err != nil {
		r.destroyUIState(u)
		return fmt.Errorf("ui font atlas: %w", err)
	}
	u.texture = tex
	sets := make([]C.VkDescriptorSet, 1)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, u.pool, u.descriptorLayout, 1, &sets[0]); res != 0 {
		r.destroyUIState(u)
		return fmt.Errorf("ui descriptor set: %d", int(res))
	}
	u.set = sets[0]
	C.gk_vk_update_ui_descriptor(r.device, u.set, tex.view, tex.sampler)

	vert := C.CBytes(shaders.UIVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.UIFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_ui_pipeline(r.device, r.renderPass, u.descriptorLayout,
		(*C.uint32_t)(vert), C.size_t(len(shaders.UIVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.UIFragment)),
		&layout, &pipeline)
	if res != 0 {
		r.destroyUIState(u)
		return fmt.Errorf("ui pipeline: %d", int(res))
	}
	u.layout = layout
	u.pipeline = pipeline
	size := C.VkDeviceSize(u.capacity * int(unsafe.Sizeof(ui.Vertex{})))
	if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
		&u.buffer, &u.memory, &u.mapped); res != 0 {
		r.destroyUIState(u)
		return fmt.Errorf("ui vertex buffer: %d", int(res))
	}
	r.ui = u
	return nil
}

func (r *Renderer) destroyUI() {
	if r.ui != nil {
		r.destroyUIState(r.ui)
		r.ui = nil
	}
}

func (r *Renderer) destroyUIState(u *uiState) {
	if u == nil || r.device == nil {
		return
	}
	if u.buffer != nil || u.memory != nil {
		if u.mapped != nil {
			C.vkUnmapMemory(r.device, u.memory)
			u.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, u.buffer, u.memory)
		u.buffer = nil
		u.memory = nil
	}
	if u.texture != nil {
		C.gk_vk_destroy_texture(r.device, u.texture.image, u.texture.memory, u.texture.view, u.texture.sampler)
		u.texture = nil
	}
	if u.pipeline != nil {
		C.vkDestroyPipeline(r.device, u.pipeline, nil)
		u.pipeline = nil
	}
	if u.layout != nil {
		C.vkDestroyPipelineLayout(r.device, u.layout, nil)
		u.layout = nil
	}
	if u.pool != nil {
		C.vkDestroyDescriptorPool(r.device, u.pool, nil)
		u.pool = nil
	}
	if u.descriptorLayout != nil {
		C.vkDestroyDescriptorSetLayout(r.device, u.descriptorLayout, nil)
		u.descriptorLayout = nil
	}
}

// SetUI replaces the UI vertex list for the next frame. Positions are in
// pixels with a top-left origin.
func (r *Renderer) SetUI(vertices []ui.Vertex) {
	if r.ui == nil {
		return
	}
	r.ui.vertices = append(r.ui.vertices[:0], vertices...)
}

// uploadUI converts pixel coordinates to NDC and copies the vertices to the
// mapped UI vertex buffer. It is called after the previous frame's fence has
// been waited on so the GPU is no longer reading the buffer.
func (r *Renderer) uploadUI() error {
	u := r.ui
	u.vertexCount = 0
	if u == nil || len(u.vertices) == 0 || r.width <= 0 || r.height <= 0 {
		return nil
	}
	if len(u.vertices) > u.capacity {
		newCap := u.capacity
		for newCap < len(u.vertices) {
			newCap *= 2
		}
		C.vkDeviceWaitIdle(r.device)
		if u.mapped != nil {
			C.vkUnmapMemory(r.device, u.memory)
			u.mapped = nil
		}
		C.gk_vk_destroy_buffer(r.device, u.buffer, u.memory)
		u.buffer, u.memory = nil, nil
		size := C.VkDeviceSize(newCap * int(unsafe.Sizeof(ui.Vertex{})))
		if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
			&u.buffer, &u.memory, &u.mapped); res != 0 {
			return fmt.Errorf("grow ui vertex buffer: %d", int(res))
		}
		u.capacity = newCap
	}
	if u.mapped == nil {
		return nil
	}
	dst := unsafe.Slice((*ui.Vertex)(u.mapped), u.capacity)[:len(u.vertices)]
	invW := 2 / float32(r.width)
	invH := 2 / float32(r.height)
	for i, v := range u.vertices {
		v.Pos[0] = v.Pos[0]*invW - 1
		// Vulkan's framebuffer origin is top-left: y=0 maps to NDC -1.
		v.Pos[1] = v.Pos[1]*invH - 1
		dst[i] = v
	}
	u.vertexCount = len(u.vertices)
	return nil
}

func (r *Renderer) drawUI(cmd C.VkCommandBuffer) {
	u := r.ui
	if u == nil || u.vertexCount == 0 || u.pipeline == nil {
		return
	}
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, u.pipeline)
	set := u.set
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, u.layout, 0, 1, &set, 0, nil)
	offset := C.VkDeviceSize(0)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &u.buffer, &offset)
	C.vkCmdDraw(cmd, C.uint32_t(u.vertexCount), 1, 0, 0)
}
