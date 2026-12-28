//go:build linux

package vulkan

/*
#cgo LDFLAGS: -lvulkan
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import maths "gokeen/engine/mathematics"
import "bytes"
import "fmt"
import "image"
import "image/draw"
import "image/png"
import "math"
import "os"
import "path/filepath"
import "unsafe"

func (r *Renderer) createBlood() error {

	if unsafe.Sizeof(fxBloodVertex{}) == 64 {

		b := &bloodState{capacity: 8192}
		if res := C.gk_vk_create_blood_descriptor_layout(r.device, &b.descriptorLayout); res == 0 {

			if res := C.gk_vk_create_blood_pool(r.device, &b.pool); res != 0 {

				r.destroyBloodState(b)
				return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood descriptor pool: %d", int(res))

			}
			// The blood descriptor pool allocates maxPortalViews+1 sets.
			tex, err := r.uploadTexturePixels(fxBloodAtlasSize, fxBloodAtlasSize, fxBloodAtlas())
			if err != nil {

				r.destroyBloodState(b)
				return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood atlas: %w", err)

			}
			b.texture = tex
			sets := make([]C.VkDescriptorSet, maxPortalViews+1)
			if res := C.gk_vk_allocate_descriptor_sets(r.device, b.pool, b.descriptorLayout, C.uint32_t(len(sets)), &sets[0]); res != 0 {

				r.destroyBloodState(b)
				return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood descriptor set: %d", int(res))

			}
			b.set = sets[0]
			b.portalSets = sets[1:]

			vert := C.CBytes(shadersBloodVertex)
			defer C.free(vert)
			frag := C.CBytes(shadersBloodFragment)
			defer C.free(frag)
			if res := C.gk_vk_create_blood_pipeline(r.device, r.scenePass, b.descriptorLayout,
				(*C.uint32_t)(vert), C.size_t(len(shadersBloodVertex)),
				(*C.uint32_t)(frag), C.size_t(len(shadersBloodFragment)),
				&b.layout, &b.pipeline); res != 0 {

				r.destroyBloodState(b)
				return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood pipeline: %d", int(res))

			}
			size := C.VkDeviceSize(b.capacity * int(unsafe.Sizeof(fxBloodVertex{})))
			if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
				&b.buffer, &b.memory, &b.mapped); res != 0 {

				r.destroyBloodState(b)
				return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood vertex buffer: %d", int(res))

			}
			r.blood = b
			return nil

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateBlood: Blood descriptor layout: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateBlood: Unexpected blood vertex size %d", unsafe.Sizeof(fxBloodVertex{}))
	}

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
func (r *Renderer) SetBlood(vertices []fxBloodVertex) {

	if r == nil || r.blood == nil {
		return
	}
	r.blood.vertices = append(r.blood.vertices[:0], vertices...)

}

func (r *Renderer) uploadBlood() error {

	b := r.blood
	if b != nil {

		b.count = 0
		if len(b.vertices) != 0 {

			if len(b.vertices) > b.capacity {

				new_cap := b.capacity
				for new_cap < len(b.vertices) {
					new_cap *= 2
				}
				C.vkDeviceWaitIdle(r.device)
				if b.mapped != nil {

					C.vkUnmapMemory(r.device, b.memory)
					b.mapped = nil

				}
				C.gk_vk_destroy_buffer(r.device, b.buffer, b.memory)
				b.buffer, b.memory = nil, nil
				size := C.VkDeviceSize(new_cap * int(unsafe.Sizeof(fxBloodVertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&b.buffer, &b.memory, &b.mapped); res == 0 {
					b.capacity = new_cap
				} else {
					return fmt.Errorf("vulkan.Renderer.UploadBlood: Grow blood vertex buffer: %d", int(res))
				}

			}
			if b.mapped != nil {

				dst := unsafe.Slice((*fxBloodVertex)(b.mapped), b.capacity)
				copy(dst, b.vertices)
				b.count = len(b.vertices)

				views, samplers := r.shadowDescriptorViews()
				C.gk_vk_update_blood_descriptors(r.device, b.set, r.uniformBuffer,
					b.texture.view, b.texture.sampler,
					views[0], samplers[0], views[1], samplers[1], views[2], samplers[2])
				return nil

			} else {
				return nil
			}

		} else {
			return nil
		}

	} else {
		return nil
	}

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

func (r *Renderer) createFX() error {

	if unsafe.Sizeof(fxVertex{}) != 44 {
		return fmt.Errorf("vulkan.Renderer.CreateFX: Unexpected FX vertex size %d", unsafe.Sizeof(fxVertex{}))
	} else if r.post == nil {
		return fmt.Errorf("vulkan.Renderer.CreateFX: Fx requires post targets")
	} else {

		f := &fxState{capacity: 65536}
		if res := C.gk_vk_create_fx_descriptor_layout(r.device, &f.descriptorLayout); res == 0 {

			if res := C.gk_vk_create_descriptor_pool(r.device, maxPortalViews+1, &f.pool); res != 0 {

				r.destroyFXState(f)
				return fmt.Errorf("vulkan.Renderer.CreateFX: Fx descriptor pool: %d", int(res))

			}
			tex, err := r.uploadTexturePixels(fxAtlasSize, fxAtlasSize, fxAtlas())
			if err != nil {

				r.destroyFXState(f)
				return fmt.Errorf("vulkan.Renderer.CreateFX: Fx atlas: %w", err)

			}
			f.texture = tex
			sets := make([]C.VkDescriptorSet, maxPortalViews+1)
			if res := C.gk_vk_allocate_descriptor_sets(r.device, f.pool, f.descriptorLayout, C.uint32_t(len(sets)), &sets[0]); res != 0 {

				r.destroyFXState(f)
				return fmt.Errorf("vulkan.Renderer.CreateFX: Fx descriptor set: %d", int(res))

			}
			f.set = sets[0]
			f.portalSets = sets[1:]
			C.gk_vk_update_fx_descriptor(r.device, f.set, tex.view, tex.sampler, r.depthView, r.post.depthSampler)
			if res := C.gk_vk_create_framebuffer_color(r.device, r.fxPass, r.post.sceneView,
				C.uint32_t(r.width), C.uint32_t(r.height), &f.framebuffer); res != 0 {

				r.destroyFXState(f)
				return fmt.Errorf("vulkan.Renderer.CreateFX: Fx framebuffer: %d", int(res))

			}

			vert := C.CBytes(shadersFXVertex)
			defer C.free(vert)
			frag := C.CBytes(shadersFXFragment)
			defer C.free(frag)
			make_pipe := func(additive int32) (C.VkPipelineLayout, C.VkPipeline, error) {

				var layout C.VkPipelineLayout
				var pipeline C.VkPipeline
				res := C.gk_vk_create_fx_pipeline(r.device, r.fxPass, f.descriptorLayout, C.int32_t(additive),
					(*C.uint32_t)(vert), C.size_t(len(shadersFXVertex)),
					(*C.uint32_t)(frag), C.size_t(len(shadersFXFragment)),
					&layout, &pipeline)
				if res == 0 {
					return layout, pipeline, nil
				} else {
					return nil, nil, fmt.Errorf("vulkan.Renderer.CreateFX: Fx pipeline (additive=%d): %d", additive, int(res))
				}

			}
			layout_a, pipe_a, err := make_pipe(0)
			if err != nil {

				r.destroyFXState(f)
				return err

			}
			f.layoutAlpha, f.pipelineAlpha = layout_a, pipe_a
			layout_add, pipe_add, err := make_pipe(1)
			if err != nil {

				r.destroyFXState(f)
				return err

			}
			f.layoutAdd, f.pipelineAdd = layout_add, pipe_add

			size := C.VkDeviceSize(f.capacity * int(unsafe.Sizeof(fxVertex{})))
			if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
				&f.buffer, &f.memory, &f.mapped); res != 0 {

				r.destroyFXState(f)
				return fmt.Errorf("vulkan.Renderer.CreateFX: Fx vertex buffer: %d", int(res))

			}
			r.fx = f
			return nil

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateFX: Fx descriptor layout: %d", int(res))
		}

	}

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
	destroy_pipe := func(p C.VkPipeline, l C.VkPipelineLayout) {

		if p != nil {
			C.vkDestroyPipeline(r.device, p, nil)
		}
		if l != nil {
			C.vkDestroyPipelineLayout(r.device, l, nil)
		}

	}
	destroy_pipe(f.pipelineAlpha, f.layoutAlpha)
	destroy_pipe(f.pipelineAdd, f.layoutAdd)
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
func (r *Renderer) SetFX(additive, alpha []fxVertex) {

	if r.fx == nil {
		return
	}
	r.fx.additive = append(r.fx.additive[:0], additive...)
	r.fx.alpha = append(r.fx.alpha[:0], alpha...)

}

func (r *Renderer) uploadFX() error {

	f := r.fx
	if f != nil {

		f.alphaCount, f.addCount = 0, 0
		total := len(f.alpha) + len(f.additive)
		if total != 0 {

			f.alphaStart = 0
			f.alphaCount = len(f.alpha)
			f.addStart = len(f.alpha)
			f.addCount = len(f.additive)
			if total > f.capacity {

				new_cap := f.capacity
				for new_cap < total {
					new_cap *= 2
				}
				C.vkDeviceWaitIdle(r.device)
				if f.mapped != nil {

					C.vkUnmapMemory(r.device, f.memory)
					f.mapped = nil

				}
				C.gk_vk_destroy_buffer(r.device, f.buffer, f.memory)
				f.buffer, f.memory = nil, nil
				size := C.VkDeviceSize(new_cap * int(unsafe.Sizeof(fxVertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&f.buffer, &f.memory, &f.mapped); res == 0 {
					f.capacity = new_cap
				} else {
					return fmt.Errorf("vulkan.Renderer.UploadFX: Grow fx vertex buffer: %d", int(res))
				}

			}
			if f.mapped != nil {

				dst := unsafe.Slice((*fxVertex)(f.mapped), f.capacity)
				copy(dst[:len(f.alpha)], f.alpha)
				copy(dst[len(f.alpha):], f.additive)
				return nil

			} else {
				return nil
			}

		} else {
			return nil
		}

	} else {
		return nil
	}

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

// SetPortalFrame submits the recursive portal rendering graph and its per-view
// FX streams for the next frame.
func (r *Renderer) SetPortalFrame(frame PortalFrame, view_fx []PortalViewFX) {

	if r == nil || r.portal == nil {
		return
	}
	if len(frame.Views) > maxPortalViews {
		frame.Views = frame.Views[:maxPortalViews]
	}
	r.portal.frame = PortalFrame{Main: append([]PortalSurfaceSpec(nil), frame.Main...), Views: make([]PortalViewSpec, len(frame.Views))}
	for i, v := range frame.Views {

		v.Surfaces = append([]PortalSurfaceSpec(nil), v.Surfaces...)
		r.portal.frame.Views[i] = v

	}
	r.portal.viewFX = r.portal.viewFX[:0]
	for i := 0; i < len(r.portal.frame.Views); i++ {

		var vf PortalViewFX
		if i < len(view_fx) {
			vf = view_fx[i]
		}
		r.portal.viewFX = append(r.portal.viewFX, PortalViewFX{
			Additive: append([]fxVertex(nil), vf.Additive...),
			Alpha:    append([]fxVertex(nil), vf.Alpha...),
			Blood:    append([]fxBloodVertex(nil), vf.Blood...),
		})

	}

}

func (r *Renderer) createPortalPipeline() error {

	var surface_layout C.VkDescriptorSetLayout
	if res := C.gk_vk_create_ui_descriptor_layout(r.device, &surface_layout); res == 0 {

		vert := C.CBytes(shadersPortalVertex)
		defer C.free(vert)
		frag := C.CBytes(shadersPortalFragment)
		defer C.free(frag)
		var pipe_layout C.VkPipelineLayout
		var pipeline C.VkPipeline
		res := C.gk_vk_create_portal_pipeline(r.device, r.scenePass, surface_layout,
			(*C.uint32_t)(vert), C.size_t(len(shadersPortalVertex)),
			(*C.uint32_t)(frag), C.size_t(len(shadersPortalFragment)),
			&pipe_layout, &pipeline)
		if res != 0 {

			C.vkDestroyDescriptorSetLayout(r.device, surface_layout, nil)
			return fmt.Errorf("vulkan.Renderer.CreatePortalPipeline: Portal pipeline: %d", int(res))

		}
		svert := C.CBytes(shadersShimmerVertex)
		defer C.free(svert)
		sfrag := C.CBytes(shadersShimmerFragment)
		defer C.free(sfrag)
		var shimmer_layout C.VkPipelineLayout
		var shimmer_pipe C.VkPipeline
		res = C.gk_vk_create_shimmer_pipeline(r.device, r.scenePass,
			(*C.uint32_t)(svert), C.size_t(len(shadersShimmerVertex)),
			(*C.uint32_t)(sfrag), C.size_t(len(shadersShimmerFragment)),
			&shimmer_layout, &shimmer_pipe)
		if res != 0 {

			C.vkDestroyPipeline(r.device, pipeline, nil)
			C.vkDestroyPipelineLayout(r.device, pipe_layout, nil)
			C.vkDestroyDescriptorSetLayout(r.device, surface_layout, nil)
			return fmt.Errorf("vulkan.Renderer.CreatePortalPipeline: Shimmer pipeline: %d", int(res))

		}
		var preview_layout C.VkPipelineLayout
		var preview_pipe C.VkPipeline
		res = C.gk_vk_create_shimmer_preview_pipeline(r.device, r.scenePass,
			(*C.uint32_t)(svert), C.size_t(len(shadersShimmerVertex)),
			(*C.uint32_t)(sfrag), C.size_t(len(shadersShimmerFragment)),
			&preview_layout, &preview_pipe)
		if res != 0 {

			C.vkDestroyPipeline(r.device, pipeline, nil)
			C.vkDestroyPipelineLayout(r.device, pipe_layout, nil)
			C.vkDestroyDescriptorSetLayout(r.device, surface_layout, nil)
			C.vkDestroyPipeline(r.device, shimmer_pipe, nil)
			C.vkDestroyPipelineLayout(r.device, shimmer_layout, nil)
			return fmt.Errorf("vulkan.Renderer.CreatePortalPipeline: Shimmer preview pipeline: %d", int(res))

		}
		var portal_cmd C.VkCommandBuffer
		if res := C.gk_vk_allocate_command_buffers(r.device, r.commandPool, 1, &portal_cmd); res != 0 {

			C.vkDestroyPipeline(r.device, pipeline, nil)
			C.vkDestroyPipelineLayout(r.device, pipe_layout, nil)
			C.vkDestroyDescriptorSetLayout(r.device, surface_layout, nil)
			C.vkDestroyPipeline(r.device, shimmer_pipe, nil)
			C.vkDestroyPipelineLayout(r.device, shimmer_layout, nil)
			C.vkDestroyPipeline(r.device, preview_pipe, nil)
			C.vkDestroyPipelineLayout(r.device, preview_layout, nil)
			return fmt.Errorf("vulkan.Renderer.CreatePortalPipeline: Portal command buffer: %d", int(res))

		}
		r.portalCmd = portal_cmd
		r.portal = &portalState{
			pipeline: pipeline, layout: pipe_layout, setLayout: surface_layout,
			shimmerPipe: shimmer_pipe, shimmerLayout: shimmer_layout,
			previewPipe: preview_pipe, previewLayout: preview_layout,
		}
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreatePortalPipeline: Portal descriptor layout: %d", int(res))
	}

}

func (r *Renderer) destroyPortalTargets() {

	p := r.portal
	if p == nil || r.device == nil {
		return
	}
	for i := range p.targets {

		t := &p.targets[i]
		if t.fb != nil {

			C.vkDestroyFramebuffer(r.device, t.fb, nil)
			t.fb = nil

		}
		if t.fxFB != nil {

			C.vkDestroyFramebuffer(r.device, t.fxFB, nil)
			t.fxFB = nil

		}
		if t.depthView != nil {

			C.vkDestroyImageView(r.device, t.depthView, nil)
			t.depthView = nil

		}
		if t.depthImg != nil {

			C.vkDestroyImage(r.device, t.depthImg, nil)
			t.depthImg = nil

		}
		if t.depthMem != nil {

			C.vkFreeMemory(r.device, t.depthMem, nil)
			t.depthMem = nil

		}
		if t.image != nil || t.memory != nil || t.view != nil || t.sampler != nil {

			C.gk_vk_destroy_target(r.device, t.image, t.memory, t.view, t.sampler)
			t.image, t.memory, t.view, t.sampler = nil, nil, nil, nil

		}
		if t.ubo != nil || t.uboMem != nil {

			C.gk_vk_destroy_buffer(r.device, t.ubo, t.uboMem)
			t.ubo, t.uboMem, t.uboMapped = nil, nil, nil

		}

	}
	p.targets = nil
	p.surfaceSets = nil
	if p.pool != nil {

		C.vkDestroyDescriptorPool(r.device, p.pool, nil)
		p.pool = nil

	}
	for _, m := range p.materials {
		m.portalSets = nil
	}
	p.materials = nil
	p.materialsSet = false
	p.materialsOK = false

}

func (r *Renderer) destroyPortalBuffers() {

	p := r.portal
	if p == nil || r.device == nil {
		return
	}
	for i := range p.viewBuffers {

		vb := &p.viewBuffers[i]
		if vb.fxBuffer != nil || vb.fxMemory != nil {
			C.gk_vk_destroy_buffer(r.device, vb.fxBuffer, vb.fxMemory)
		}
		if vb.bloodBuf != nil || vb.bloodMem != nil {
			C.gk_vk_destroy_buffer(r.device, vb.bloodBuf, vb.bloodMem)
		}

	}
	p.viewBuffers = nil

}

func (r *Renderer) destroyPortal() {

	if r.portal == nil {
		return
	}
	r.destroyPortalTargets()
	r.destroyPortalBuffers()
	if r.device != nil {

		if r.portal.pipeline != nil {
			C.vkDestroyPipeline(r.device, r.portal.pipeline, nil)
		}
		if r.portal.shimmerPipe != nil {
			C.vkDestroyPipeline(r.device, r.portal.shimmerPipe, nil)
		}
		if r.portal.layout != nil {
			C.vkDestroyPipelineLayout(r.device, r.portal.layout, nil)
		}
		if r.portal.shimmerLayout != nil {
			C.vkDestroyPipelineLayout(r.device, r.portal.shimmerLayout, nil)
		}
		if r.portal.previewPipe != nil {
			C.vkDestroyPipeline(r.device, r.portal.previewPipe, nil)
		}
		if r.portal.previewLayout != nil {
			C.vkDestroyPipelineLayout(r.device, r.portal.previewLayout, nil)
		}
		if r.portal.setLayout != nil {
			C.vkDestroyDescriptorSetLayout(r.device, r.portal.setLayout, nil)
		}

	}
	r.portal = nil

}

func (r *Renderer) createPortalTarget(w, h int) (portalTarget, error) {

	var t portalTarget
	t.w, t.h = w, h
	hdr := C.VkFormat(C.VK_FORMAT_R16G16B16A16_SFLOAT)
	if res := C.gk_vk_create_target(r.device, r.physical, C.uint32_t(w), C.uint32_t(h), hdr,
		&t.image, &t.memory, &t.view, &t.sampler); res != 0 {
		return t, fmt.Errorf("vulkan.Renderer.CreatePortalTarget: Portal target: %d", int(res))
	} else if res := C.gk_vk_create_depth(r.device, r.physical, C.uint32_t(w), C.uint32_t(h), r.depthFormat,
		&t.depthImg, &t.depthMem, &t.depthView); res != 0 {
		return t, fmt.Errorf("vulkan.Renderer.CreatePortalTarget: Portal depth: %d", int(res))
	} else if res := C.gk_vk_create_framebuffer(r.device, r.scenePass, t.view, t.depthView,
		C.uint32_t(w), C.uint32_t(h), &t.fb); res != 0 {
		return t, fmt.Errorf("vulkan.Renderer.CreatePortalTarget: Portal framebuffer: %d", int(res))
	} else {

		if r.fxPass != nil {
			if res := C.gk_vk_create_framebuffer_color(r.device, r.fxPass, t.view,
				C.uint32_t(w), C.uint32_t(h), &t.fxFB); res != 0 {
				return t, fmt.Errorf("vulkan.Renderer.CreatePortalTarget: Portal fx framebuffer: %d", int(res))
			}
		}
		if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(unsafe.Sizeof(sceneUniforms{})),
			C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &t.ubo, &t.uboMem, &t.uboMapped); res == 0 {
			return t, nil
		} else {
			return t, fmt.Errorf("vulkan.Renderer.CreatePortalTarget: Portal uniform buffer: %d", int(res))
		}

	}

}

func (r *Renderer) ensurePortalTargets(count int) error {

	p := r.portal
	w, h := r.width/2, r.height/2
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	if len(p.targets) > 0 && (p.targets[0].w != w || p.targets[0].h != h) {
		r.destroyPortalTargets()
	}
	before := len(p.targets)
	for len(p.targets) < count && len(p.targets) < maxPortalViews {

		t, err := r.createPortalTarget(w, h)
		if err == nil {
			p.targets = append(p.targets, t)
		} else {
			return err
		}

	}
	if len(p.targets) != before {
		// Descriptor variants bind each target's uniform/depth image, so rebuild
		// the small portal descriptor pool when the target set grows.
		p.materialsSet = false
		p.materialsOK = false

	}
	return nil

}

func (r *Renderer) preparePortalResources() error {

	p := r.portal
	if p != nil {

		count := len(p.frame.Views)
		if count == 0 {
			return nil
		} else {
			if err := r.ensurePortalTargets(count); err == nil {

				if p.materialsSet == false {

					mats := make([]*gpuMaterial, 0, len(r.materials))
					seen := make(map[*gpuMaterial]bool)
					add := func(m *gpuMaterial) {
						if m != nil && seen[m] == false {

							seen[m] = true
							mats = append(mats, m)

						}
					}
					for _, d := range r.draws {
						add(d.material)
					}
					for _, inst := range r.instances {

						if inst == nil {
							continue
						}
						for _, d := range inst.draws {
							add(d.material)
						}

					}
					for _, inst := range r.skinnedInstances {

						if inst == nil {
							continue
						}
						for _, sub := range inst.submeshes {
							add(sub.material)
						}

					}
					for _, m := range r.materials {
						add(m)
					}
					view_count := len(p.targets)
					max_sets := len(mats)*view_count + view_count
					if max_sets < 4 {
						max_sets = 4
					}
					var pool C.VkDescriptorPool
					if res := C.gk_vk_create_descriptor_pool(r.device, C.uint32_t(max_sets), &pool); res == 0 {

						if p.pool != nil {
							C.vkDestroyDescriptorPool(r.device, p.pool, nil)
						}
						p.pool = pool
						p.surfaceSets = make([]C.VkDescriptorSet, view_count)
						if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, p.setLayout,
							C.uint32_t(view_count), &p.surfaceSets[0]); res == 0 {

							sv, ss := r.shadowDescriptorViews()
							for _, m := range mats {

								m.portalSets = make([]C.VkDescriptorSet, view_count)
								if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, r.descriptorLayout,
									C.uint32_t(view_count), &m.portalSets[0]); res == 0 {

									base_view, base_sampler := m.baseView, m.baseSampler
									lm_view, lm_sampler := m.lightmapView, m.lightmapSampler
									if base_view == nil {
										base_view, base_sampler = r.whiteTexture.view, r.whiteTexture.sampler
									}
									if lm_view == nil {
										lm_view, lm_sampler = r.whiteTexture.view, r.whiteTexture.sampler
									}
									for slot := 0; slot < view_count; slot++ {
										C.gk_vk_update_descriptors_shadow(r.device, m.portalSets[slot], p.targets[slot].ubo,
											base_view, base_sampler, lm_view, lm_sampler,
											sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
									}

								} else {
									return fmt.Errorf("vulkan.Renderer.PreparePortalResources: Portal material descriptors: %d", int(res))
								}

							}
							p.materials = mats
							p.materialsSet = true
							p.materialsOK = true

						} else {
							return fmt.Errorf("vulkan.Renderer.PreparePortalResources: Portal surface descriptors: %d", int(res))
						}

					} else {
						return fmt.Errorf("vulkan.Renderer.PreparePortalResources: Portal descriptor pool: %d", int(res))
					}

				}
				// Refresh target-bound descriptors for all active view targets.
				for i := 0; i < len(p.targets) && i < len(p.surfaceSets); i++ {

					t := &p.targets[i]
					C.gk_vk_update_ui_descriptor(r.device, p.surfaceSets[i], t.view, t.sampler)
					if r.fx != nil && i < len(r.fx.portalSets) {
						C.gk_vk_update_fx_descriptor(r.device, r.fx.portalSets[i], r.fx.texture.view, r.fx.texture.sampler, t.depthView, r.post.depthSampler)
					}
					if r.blood != nil && i < len(r.blood.portalSets) {

						sv, ss := r.shadowDescriptorViews()
						C.gk_vk_update_blood_descriptors(r.device, r.blood.portalSets[i], t.ubo,
							r.blood.texture.view, r.blood.texture.sampler,
							sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])

					}

				}
				r.writePortalUniforms()
				return r.uploadPortalViewFX()

			} else {
				return err
			}
		}

	} else {
		return nil
	}

}

func (r *Renderer) writePortalUniforms() {

	p := r.portal
	for slot := 0; slot < len(p.frame.Views) && slot < len(p.targets); slot++ {

		t := &p.targets[slot]
		if t.uboMapped == nil {
			continue
		}
		spec := p.frame.Views[slot]
		u := r.sceneUniformsFor(spec.ViewProjection, spec.CameraPosition, spec.ClipPlane)
		dst := unsafe.Slice((*byte)(t.uboMapped), int(unsafe.Sizeof(u)))
		src := unsafe.Slice((*byte)(unsafe.Pointer(&u)), int(unsafe.Sizeof(u)))
		copy(dst, src)

	}

}

func (r *Renderer) uploadPortalViewFX() error {

	p := r.portal
	for i := 0; i < len(p.frame.Views) && i < len(p.viewFX); i++ {

		for len(p.viewBuffers) <= i {
			p.viewBuffers = append(p.viewBuffers, portalViewBuffer{})
		}
		vb := &p.viewBuffers[i]
		vf := p.viewFX[i]
		fx_verts := len(vf.Alpha) + len(vf.Additive)
		if fx_verts > 0 {

			if vb.fxCapacity < fx_verts {

				new_cap := vb.fxCapacity
				if new_cap < 1024 {
					new_cap = 1024
				}
				for new_cap < fx_verts {
					new_cap *= 2
				}
				if vb.fxBuffer != nil || vb.fxMemory != nil {

					C.vkDeviceWaitIdle(r.device)
					C.gk_vk_destroy_buffer(r.device, vb.fxBuffer, vb.fxMemory)
					vb.fxBuffer, vb.fxMemory, vb.fxMapped = nil, nil, nil

				}
				size := C.VkDeviceSize(new_cap * int(unsafe.Sizeof(fxVertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&vb.fxBuffer, &vb.fxMemory, &vb.fxMapped); res == 0 {
					vb.fxCapacity = new_cap
				} else {
					return fmt.Errorf("vulkan.Renderer.UploadPortalViewFX: Portal fx vertex buffer: %d", int(res))
				}

			}
			dst := unsafe.Slice((*fxVertex)(vb.fxMapped), vb.fxCapacity)
			copy(dst, vf.Alpha)
			copy(dst[len(vf.Alpha):], vf.Additive)
			vb.alphaStart, vb.alphaCount = 0, len(vf.Alpha)
			vb.addStart, vb.addCount = len(vf.Alpha), len(vf.Additive)

		} else {
			vb.alphaCount, vb.addCount = 0, 0
		}
		if len(vf.Blood) > 0 {

			if vb.bloodCap < len(vf.Blood) {

				new_cap := vb.bloodCap
				if new_cap < 256 {
					new_cap = 256
				}
				for new_cap < len(vf.Blood) {
					new_cap *= 2
				}
				if vb.bloodBuf != nil || vb.bloodMem != nil {

					C.vkDeviceWaitIdle(r.device)
					C.gk_vk_destroy_buffer(r.device, vb.bloodBuf, vb.bloodMem)
					vb.bloodBuf, vb.bloodMem, vb.bloodMapped = nil, nil, nil

				}
				size := C.VkDeviceSize(new_cap * int(unsafe.Sizeof(fxBloodVertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&vb.bloodBuf, &vb.bloodMem, &vb.bloodMapped); res == 0 {
					vb.bloodCap = new_cap
				} else {
					return fmt.Errorf("vulkan.Renderer.UploadPortalViewFX: Portal blood vertex buffer: %d", int(res))
				}

			}
			dst := unsafe.Slice((*fxBloodVertex)(vb.bloodMapped), vb.bloodCap)
			copy(dst, vf.Blood)
			vb.bloodCount = len(vf.Blood)

		} else {
			vb.bloodCount = 0
		}

	}
	return nil

}

// sceneUniformsFor mirrors updateUniforms for an alternate camera. Portal
// views disable sun shadows because the cascades are fitted to the main view.
func (r *Renderer) sceneUniformsFor(view_projection mathsMat4, camera_position mathsVec3, clip_plane [4]float32) sceneUniforms {

	u := sceneUniforms{
		ViewProjection: view_projection,
		CameraPosition: [4]float32{camera_position.X, camera_position.Y, camera_position.Z, r.time},
		Bites:          r.bites,
		LightDirection: r.lightDirection,
		LightColor:     r.lightColor,
		AmbientColor:   r.ambientColor,
		FogColor:       r.fogColor,
		FogParams:      r.fogParams,
		SkyZenith:      r.skyZenith,
		SkyHorizon:     r.skyHorizon,
		SkyGround:      r.skyGround,
	}
	count := 0
	for _, l := range r.levelLights {

		if count >= maxSceneLights {
			break
		}
		u.Lights[count] = l
		count++

	}
	for _, dl := range r.dynamicLights {

		if count >= maxSceneLights {
			break
		}
		c := dl.Color
		i := dl.Intensity
		u.Lights[count] = gpuLight{
			PosRadius:      [4]float32{dl.Position.X, dl.Position.Y, dl.Position.Z, dl.Radius},
			ColorIntensity: [4]float32{c[0] * i, c[1] * i, c[2] * i, 1},
			DirType:        [4]float32{0, 0, 0, 0},
		}
		count++

	}
	u.LightParams = [4]float32{float32(count), 0, 0, 0}
	u.ShadowParams = [4]float32{0, 1 / float32(shadowMapSize), 0.0016, 0.9}
	u.ShadowSplits = r.shadowSplits
	u.ShadowBiases = r.shadowBiases
	u.ShadowTexels = r.shadowTexels
	u.CameraForward = [4]float32{r.cameraForward.X, r.cameraForward.Y, r.cameraForward.Z, 0}
	u.ClipPlane = clip_plane
	return u

}

func (r *Renderer) drawWithPortalSet(cmd C.VkCommandBuffer, draw drawItem, set C.VkDescriptorSet) {

	if draw.material == nil || set == nil || draw.mesh == nil {
		return
	}
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.pipelineLayout,
		0, 1, &set, 0, nil)
	offset := C.VkDeviceSize(0)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &draw.mesh.vertexBuffer, &offset)
	C.vkCmdBindIndexBuffer(cmd, draw.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
	params := draw.material.parameters
	params[2] = draw.flash
	push := pushConstants{
		Model: draw.model, BaseColor: draw.material.baseColor,
		Parameters: params, Emissive: draw.material.emissive,
	}
	C.vkCmdPushConstants(cmd, r.pipelineLayout,
		C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
		0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
	C.vkCmdDrawIndexed(cmd, C.uint32_t(draw.indexCount), 1, C.uint32_t(draw.indexStart), 0, 0)

}

func (r *Renderer) drawSkinnedPortal(cmd C.VkCommandBuffer, inst *SkinnedInstance, slot int) {
	for _, sub := range inst.submeshes {

		if sub.material == nil || slot >= len(sub.material.portalSets) {
			continue
		}
		sets := []C.VkDescriptorSet{sub.material.portalSets[slot], inst.boneSet}
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.skinnedPipelineLayout,
			0, 2, &sets[0], 0, nil)
		offset := C.VkDeviceSize(0)
		C.vkCmdBindVertexBuffers(cmd, 0, 1, &inst.mesh.vertexBuffer, &offset)
		C.vkCmdBindIndexBuffer(cmd, inst.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
		params := sub.material.parameters
		params[2] = inst.flash
		push := pushConstants{
			Model: inst.model, BaseColor: sub.material.baseColor,
			Parameters: params, Emissive: sub.material.emissive,
			Effects: inst.surfaceEffects(),
		}
		C.vkCmdPushConstants(cmd, r.skinnedPipelineLayout,
			C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
			0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDrawIndexed(cmd, C.uint32_t(sub.indexCount), 1, C.uint32_t(sub.indexStart), 0, 0)

	}
}

func (r *Renderer) drawPortalView(cmd C.VkCommandBuffer, slot int) {

	p := r.portal
	if p == nil || p.materialsOK == false || slot < 0 || slot >= len(p.frame.Views) || slot >= len(p.targets) {
		return
	}
	t := &p.targets[slot]
	spec := p.frame.Views[slot]
	ext := C.VkExtent2D{width: C.uint32_t(t.w), height: C.uint32_t(t.h)}
	C.gk_vk_cmd_begin_pass(cmd, r.scenePass, t.fb, ext,
		C.float(0.02), C.float(0.02), C.float(0.04), C.float(1), 1)
	r.drawSkyView(cmd, spec.ViewProjection, spec.CameraPosition)
	if r.pipeline != nil {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.pipeline)
		for _, draw := range r.draws {

			var set C.VkDescriptorSet
			if draw.material != nil && slot < len(draw.material.portalSets) {
				set = draw.material.portalSets[slot]
			}
			r.drawWithPortalSet(cmd, draw, set)

		}
		for _, inst := range r.instances {

			if inst == nil || inst.overlay {
				continue
			}
			for _, draw := range inst.draws {

				var set C.VkDescriptorSet
				if draw.material != nil && slot < len(draw.material.portalSets) {
					set = draw.material.portalSets[slot]
				}
				r.drawWithPortalSet(cmd, draw, set)

			}

		}

	}
	if r.skinnedPipeline != nil {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.skinnedPipeline)
		for _, inst := range r.skinnedInstances {

			if inst == nil {
				continue
			}
			r.drawSkinnedPortal(cmd, inst, slot)

		}

	}
	r.drawPortalSurfacesFor(cmd, spec.Surfaces, spec.ViewProjection, t.w, t.h, spec.ClipPlane)
	r.drawShimmerPreviewBoxes(cmd, spec.ViewProjection, t.w, t.h, spec.ClipPlane, r.iceBoxes)
	r.drawBloodPortal(cmd, slot, &p.viewBuffers[slot])
	C.gk_vk_cmd_end_pass(cmd)
	r.drawPortalFXView(cmd, t, slot, spec)
	C.gk_vk_cmd_portal_image_barrier(cmd, t.image)

}

func (r *Renderer) drawPortalFXView(cmd C.VkCommandBuffer, t *portalTarget, slot int, spec PortalViewSpec) {

	f := r.fx
	if f == nil || t.fxFB == nil || r.fxPass == nil || slot >= len(f.portalSets) || slot >= len(r.portal.viewBuffers) {
		return
	}
	vb := &r.portal.viewBuffers[slot]
	if vb.fxBuffer == nil || (vb.alphaCount == 0 && vb.addCount == 0) {
		return
	}
	ext := C.VkExtent2D{width: C.uint32_t(t.w), height: C.uint32_t(t.h)}
	C.gk_vk_cmd_begin_pass(cmd, r.fxPass, t.fxFB, ext, 0, 0, 0, 0, 0)
	offset := C.VkDeviceSize(0)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &vb.fxBuffer, &offset)
	near, far := spec.Near, spec.Far
	if near <= 0 {
		near = 0.05
	}
	if far <= near {
		far = 250
	}
	push := fxPushConstants{ViewProjection: spec.ViewProjection, DepthParams: [4]float32{near, far, r.time, 0}, ClipPlane: spec.ClipPlane}
	if vb.alphaCount > 0 {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.pipelineAlpha)
		set := f.portalSets[slot]
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.layoutAlpha, 0, 1, &set, 0, nil)
		C.vkCmdPushConstants(cmd, f.layoutAlpha, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDraw(cmd, C.uint32_t(vb.alphaCount), 1, C.uint32_t(vb.alphaStart), 0)

	}
	if vb.addCount > 0 {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.pipelineAdd)
		set := f.portalSets[slot]
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, f.layoutAdd, 0, 1, &set, 0, nil)
		C.vkCmdPushConstants(cmd, f.layoutAdd, C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDraw(cmd, C.uint32_t(vb.addCount), 1, C.uint32_t(vb.addStart), 0)

	}
	C.gk_vk_cmd_end_pass(cmd)

}

func (r *Renderer) drawPortalSurfaces(cmd C.VkCommandBuffer) {

	if r.portal == nil {
		return
	}
	r.drawPortalSurfacesFor(cmd, r.portal.frame.Main, r.viewProjection, r.width, r.height, [4]float32{0, 0, 0, 1})

}

func (r *Renderer) drawPortalSurfacesFor(cmd C.VkCommandBuffer, surfaces []PortalSurfaceSpec, view_projection mathsMat4, width, height int, clip_plane [4]float32) {

	p := r.portal
	if p == nil || len(surfaces) == 0 || width <= 0 || height <= 0 {
		return
	}
	for _, surf := range surfaces {
		if surf.ViewIndex >= 0 {

			if p.materialsOK == false || surf.ViewIndex >= len(p.targets) || surf.ViewIndex >= len(p.surfaceSets) {
				continue
			}
			set := p.surfaceSets[surf.ViewIndex]
			if set == nil {
				continue
			}
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.pipeline)
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, 1, &set, 0, nil)
			push := portalPush{
				ViewProjection: view_projection, Model: surf.Model, Tint: surf.Tint,
				Viewport:  [4]float32{float32(width), float32(height), 1 / float32(width), 1 / float32(height)},
				ClipPlane: clip_plane,
			}
			C.vkCmdPushConstants(cmd, p.layout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)

		} else {

			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.shimmerPipe)
			push := portalPush{
				ViewProjection: view_projection, Model: surf.Model, Tint: surf.Tint,
				Viewport:  [4]float32{float32(width), float32(height), 1 / float32(width), r.time},
				ClipPlane: clip_plane,
			}
			C.vkCmdPushConstants(cmd, p.shimmerLayout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)

		}
	}

}

func (r *Renderer) SetScreenFX(fx ScreenFX) {

	if r == nil {
		return
	}
	clamp01 := func(v float32) float32 {

		if v < 0 {
			return 0
		} else if v > 1 {
			return 1
		} else {
			return v
		}

	}
	fx.Damage = clamp01(fx.Damage)
	fx.LowHealth = clamp01(fx.LowHealth)
	fx.Fade = clamp01(fx.Fade)
	fx.Flash = clamp01(fx.Flash)
	fx.ShockStrength = clamp01(fx.ShockStrength)
	r.screenFX = fx

}

func (r *Renderer) createPost() error {

	p := &postState{width: r.width, height: r.height}
	for i := 0; i < 4; i++ {

		w := r.width >> (i + 1)
		h := r.height >> (i + 1)
		if w < 1 {
			w = 1
		}
		if h < 1 {
			h = 1
		}
		p.bloomDown[i].w, p.bloomDown[i].h = w, h

	}
	for i := 0; i < 3; i++ {

		level := 2 - i // eighth, quarter, half
		p.bloomUp[i].w = p.bloomDown[level].w
		p.bloomUp[i].h = p.bloomDown[level].h

	}
	bloom_w := p.bloomDown[0].w
	bloom_h := p.bloomDown[0].h
	hdr := C.VkFormat(C.VK_FORMAT_R16G16B16A16_SFLOAT)
	make_target := func(w, h int) (C.VkImage, C.VkDeviceMemory, C.VkImageView, C.VkSampler, error) {

		var img C.VkImage
		var mem C.VkDeviceMemory
		var view C.VkImageView
		var sampler C.VkSampler
		if res := C.gk_vk_create_target(r.device, r.physical, C.uint32_t(w), C.uint32_t(h), hdr, &img, &mem, &view, &sampler); res == 0 {
			return img, mem, view, sampler, nil
		} else {
			return nil, nil, nil, nil, fmt.Errorf("vulkan.Renderer.CreatePost: Offscreen target %dx%d: %d", w, h, int(res))
		}

	}
	var err error
	if p.sceneImage, p.sceneMemory, p.sceneView, p.sceneSample, err = make_target(r.width, r.height); err != nil {

		r.destroyPostState(p)
		return err

	}
	if res := C.gk_vk_create_framebuffer(r.device, r.scenePass, p.sceneView, r.depthView, C.uint32_t(r.width), C.uint32_t(r.height), &p.sceneFB); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Scene framebuffer: %d", int(res))

	}
	for i := range p.bloomDown {

		t := &p.bloomDown[i]
		if t.image, t.memory, t.view, t.sampler, err = make_target(t.w, t.h); err != nil {

			r.destroyPostState(p)
			return err

		}
		if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, t.view, C.uint32_t(t.w), C.uint32_t(t.h), &t.fb); res != 0 {

			r.destroyPostState(p)
			return fmt.Errorf("vulkan.Renderer.CreatePost: Bloom down framebuffer %d: %d", i, int(res))

		}

	}
	for i := range p.bloomUp {

		t := &p.bloomUp[i]
		if t.image, t.memory, t.view, t.sampler, err = make_target(t.w, t.h); err != nil {

			r.destroyPostState(p)
			return err

		}
		if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, t.view, C.uint32_t(t.w), C.uint32_t(t.h), &t.fb); res != 0 {

			r.destroyPostState(p)
			return fmt.Errorf("vulkan.Renderer.CreatePost: Bloom up framebuffer %d: %d", i, int(res))

		}

	}
	if p.ssaoImage, p.ssaoMemory, p.ssaoView, p.ssaoSample, err = make_target(bloom_w, bloom_h); err != nil {

		r.destroyPostState(p)
		return err

	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoView, C.uint32_t(bloom_w), C.uint32_t(bloom_h), &p.ssaoFB); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Ssao framebuffer: %d", int(res))

	}
	if p.ssaoBlurImage, p.ssaoBlurMemory, p.ssaoBlurView, p.ssaoBlurSample, err = make_target(bloom_w, bloom_h); err != nil {

		r.destroyPostState(p)
		return err

	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoBlurView, C.uint32_t(bloom_w), C.uint32_t(bloom_h), &p.ssaoBlurFB); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Ssao blur framebuffer: %d", int(res))

	}
	if res := C.gk_vk_create_depth_sampler(r.device, &p.depthSampler); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Depth sampler: %d", int(res))

	}

	if res := C.gk_vk_create_post_descriptor_layout(r.device, &p.descriptorLayout); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Post descriptor layout: %d", int(res))

	}
	const post_set_count = 12
	if res := C.gk_vk_create_descriptor_pool(r.device, post_set_count, &p.pool); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Post descriptor pool: %d", int(res))

	}
	sets := make([]C.VkDescriptorSet, post_set_count)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, p.descriptorLayout, post_set_count, &sets[0]); res != 0 {

		r.destroyPostState(p)
		return fmt.Errorf("vulkan.Renderer.CreatePost: Post descriptor sets: %d", int(res))

	}
	p.brightSet = sets[0]
	p.downSets = [3]C.VkDescriptorSet{sets[1], sets[2], sets[3]}
	p.upSets = [3]C.VkDescriptorSet{sets[4], sets[5], sets[6]}
	p.compositeSet = sets[7]
	p.ssaoSet = sets[8]
	p.ssaoBlurSet = sets[9]

	C.gk_vk_update_post_descriptor(r.device, p.brightSet, p.sceneView, p.sceneSample, p.sceneView, p.sceneSample, p.sceneView, p.sceneSample)
	for i := 0; i < 3; i++ {

		src := p.bloomDown[i]
		C.gk_vk_update_post_descriptor(r.device, p.downSets[i], src.view, src.sampler, src.view, src.sampler, src.view, src.sampler)

	}
	b3 := p.bloomDown[3]
	b2 := p.bloomDown[2]
	u0 := p.bloomUp[0]
	C.gk_vk_update_post_descriptor(r.device, p.upSets[0], b3.view, b3.sampler, b2.view, b2.sampler, b2.view, b2.sampler)
	b1 := p.bloomDown[1]
	C.gk_vk_update_post_descriptor(r.device, p.upSets[1], u0.view, u0.sampler, b1.view, b1.sampler, b1.view, b1.sampler)
	u1 := p.bloomUp[1]
	b0 := p.bloomDown[0]
	C.gk_vk_update_post_descriptor(r.device, p.upSets[2], u1.view, u1.sampler, b0.view, b0.sampler, b0.view, b0.sampler)

	u2 := p.bloomUp[2]
	C.gk_vk_update_post_descriptor(r.device, p.compositeSet, p.sceneView, p.sceneSample, u2.view, u2.sampler, p.ssaoBlurView, p.ssaoBlurSample)
	C.gk_vk_update_post_ssao_descriptor(r.device, p.ssaoSet, r.depthView, p.depthSampler)
	C.gk_vk_update_post_ssaoblur_descriptor(r.device, p.ssaoBlurSet, p.ssaoView, p.ssaoSample, r.depthView, p.depthSampler)

	vert := C.CBytes(shadersPostVertex)
	defer C.free(vert)
	make_pipe := func(pass C.VkRenderPass, frag []byte, push uint32) (C.VkPipelineLayout, C.VkPipeline, error) {

		frag_bytes := C.CBytes(frag)
		defer C.free(frag_bytes)
		var layout C.VkPipelineLayout
		var pipeline C.VkPipeline
		res := C.gk_vk_create_post_pipeline(r.device, pass, p.descriptorLayout,
			(*C.uint32_t)(vert), C.size_t(len(shadersPostVertex)),
			(*C.uint32_t)(frag_bytes), C.size_t(len(frag)),
			C.uint32_t(push), &layout, &pipeline)
		if res == 0 {
			return layout, pipeline, nil
		} else {
			return nil, nil, fmt.Errorf("vulkan.Renderer.CreatePost: Post pipeline: %d", int(res))
		}

	}
	if p.brightLayout, p.brightPipe, err = make_pipe(r.postPass, shadersBrightFragment, 0); err != nil {

		r.destroyPostState(p)
		return err

	}
	if p.downLayout, p.downPipe, err = make_pipe(r.postPass, shadersBloomDownFragment, 0); err != nil {

		r.destroyPostState(p)
		return err

	}
	if p.upLayout, p.upPipe, err = make_pipe(r.postPass, shadersBloomUpFragment, 0); err != nil {

		r.destroyPostState(p)
		return err

	}
	if p.compositeLayout, p.compositePipe, err = make_pipe(r.renderPass, shadersCompositeFragment, 64); err != nil {

		r.destroyPostState(p)
		return err

	}
	if p.ssaoLayout, p.ssaoPipe, err = make_pipe(r.postPass, shadersSSAOFragment, 128); err != nil {

		r.destroyPostState(p)
		return err

	}
	if p.ssaoBlurLayout, p.ssaoBlurPipe, err = make_pipe(r.postPass, shadersSSAOBlurFragment, 16); err != nil {

		r.destroyPostState(p)
		return err

	}
	r.post = p
	return nil

}

func (r *Renderer) destroyPost() {
	if r.post != nil {

		r.destroyPostState(r.post)
		r.post = nil

	}
}

func (r *Renderer) destroyPostState(p *postState) {

	if p == nil || r.device == nil {
		return
	}
	destroy_fb := func(fb *C.VkFramebuffer) {
		if *fb != nil {

			C.vkDestroyFramebuffer(r.device, *fb, nil)
			*fb = nil

		}
	}
	destroy_fb(&p.sceneFB)
	destroy_fb(&p.ssaoFB)
	destroy_fb(&p.ssaoBlurFB)
	type target struct {
		img  *C.VkImage
		mem  *C.VkDeviceMemory
		view *C.VkImageView
		samp *C.VkSampler
	}
	targets := []target{
		{&p.sceneImage, &p.sceneMemory, &p.sceneView, &p.sceneSample},
		{&p.ssaoImage, &p.ssaoMemory, &p.ssaoView, &p.ssaoSample},
		{&p.ssaoBlurImage, &p.ssaoBlurMemory, &p.ssaoBlurView, &p.ssaoBlurSample},
	}
	for i := range p.bloomDown {

		destroy_fb(&p.bloomDown[i].fb)
		targets = append(targets, target{&p.bloomDown[i].image, &p.bloomDown[i].memory, &p.bloomDown[i].view, &p.bloomDown[i].sampler})

	}
	for i := range p.bloomUp {

		destroy_fb(&p.bloomUp[i].fb)
		targets = append(targets, target{&p.bloomUp[i].image, &p.bloomUp[i].memory, &p.bloomUp[i].view, &p.bloomUp[i].sampler})

	}
	for _, t := range targets {
		if *t.img != nil || *t.mem != nil || *t.view != nil || *t.samp != nil {

			C.gk_vk_destroy_target(r.device, *t.img, *t.mem, *t.view, *t.samp)
			*t.img, *t.mem, *t.view, *t.samp = nil, nil, nil, nil

		}
	}
	if p.depthSampler != nil {

		C.vkDestroySampler(r.device, p.depthSampler, nil)
		p.depthSampler = nil

	}
	destroy_pipe := func(pipe *C.VkPipeline, layout *C.VkPipelineLayout) {

		if *pipe != nil {

			C.vkDestroyPipeline(r.device, *pipe, nil)
			*pipe = nil

		}
		if *layout != nil {

			C.vkDestroyPipelineLayout(r.device, *layout, nil)
			*layout = nil

		}

	}
	destroy_pipe(&p.brightPipe, &p.brightLayout)
	destroy_pipe(&p.downPipe, &p.downLayout)
	destroy_pipe(&p.upPipe, &p.upLayout)
	destroy_pipe(&p.compositePipe, &p.compositeLayout)
	destroy_pipe(&p.ssaoPipe, &p.ssaoLayout)
	destroy_pipe(&p.ssaoBlurPipe, &p.ssaoBlurLayout)
	if p.pool != nil {

		C.vkDestroyDescriptorPool(r.device, p.pool, nil)
		p.pool = nil

	}
	if p.descriptorLayout != nil {

		C.vkDestroyDescriptorSetLayout(r.device, p.descriptorLayout, nil)
		p.descriptorLayout = nil

	}

}

// SetPostSettings controls tone-mapping exposure and optional bloom/FXAA.
func (r *Renderer) SetPostSettings(exposure float32, is_bloom, is_fxaa bool) {

	if r == nil {
		return
	}
	if exposure < 0.3 {
		exposure = 0.3
	}
	if exposure > 3.0 {
		exposure = 3.0
	}
	r.exposure = exposure
	r.bloomEnabled = is_bloom
	r.fxaaEnabled = is_fxaa

}

// SetSSAOEnabled toggles the screen-space ambient occlusion pass.
func (r *Renderer) SetSSAOEnabled(is_enabled bool) {
	if r != nil {
		r.ssaoEnabled = is_enabled
	}
}

func (r *Renderer) drawScenePass(cmd C.VkCommandBuffer) {

	p := r.post
	if p == nil || p.sceneFB == nil {
		return
	}
	C.gk_vk_cmd_begin_frame(cmd, r.scenePass, p.sceneFB, r.swapExtent, C.float(0.02), C.float(0.02), C.float(0.04), C.float(0))
	r.drawSky(cmd)
	if r.pipeline != nil && (len(r.draws) > 0 || len(r.instances) > 0 || len(r.skinnedInstances) > 0) {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.pipeline)
		for _, draw := range r.draws {
			r.draw(cmd, draw)
		}
		for _, inst := range r.instances {

			if inst == nil || inst.overlay || inst.portalOnly {
				continue
			}
			for _, draw := range inst.draws {
				r.draw(cmd, draw)
			}

		}

	}
	if r.skinnedPipeline != nil {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.skinnedPipeline)
		for _, inst := range r.skinnedInstances {

			if inst == nil || inst.portalOnly {
				continue
			}
			r.drawSkinned(cmd, inst)

		}

	}
	r.drawPortalSurfaces(cmd)
	r.drawShimmerPreviewBoxes(cmd, r.viewProjection, r.width, r.height, [4]float32{0, 0, 0, 1}, r.shimmerBoxes)
	r.drawShimmerPreviewBoxes(cmd, r.viewProjection, r.width, r.height, [4]float32{0, 0, 0, 1}, r.iceBoxes)
	r.drawBlood(cmd)
	if r.overlayPipeline != nil {

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.overlayPipeline)
		for _, inst := range r.instances {

			if inst == nil || inst.overlay == false {
				continue
			}
			for _, draw := range inst.draws {
				r.drawWithLayout(cmd, draw, r.overlayLayout)
			}

		}

	}
	C.gk_vk_cmd_end_pass(cmd)

}

func (r *Renderer) drawPost(cmd C.VkCommandBuffer, image_index int) {

	p := r.post
	if p == nil || image_index < 0 || image_index >= len(r.framebuffers) {
		return
	}
	bloom_extent := func(w, h int) C.VkExtent2D {
		return C.VkExtent2D{width: C.uint32_t(w), height: C.uint32_t(h)}
	}
	// SSAO: reconstruct depth-based ambient occlusion at half resolution.
	if r.ssaoEnabled && p.ssaoPipe != nil {
		if inv_vp, ok := r.viewProjection.Inverse(); ok == true {

			ao_extent := bloom_extent(p.bloomDown[0].w, p.bloomDown[0].h)
			C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoFB, ao_extent, 1, 1, 1, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoPipe)
			ssao_set := p.ssaoSet
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoLayout, 0, 1, &ssao_set, 0, nil)
			matrices := [2]mathsMat4{inv_vp, r.viewProjection}
			C.vkCmdPushConstants(cmd, p.ssaoLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 128, unsafe.Pointer(&matrices[0]))
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)
			if p.ssaoBlurPipe != nil {

				C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoBlurFB, ao_extent, 1, 1, 1, 1, 0)
				C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurPipe)
				blur_set := p.ssaoBlurSet
				C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurLayout, 0, 1, &blur_set, 0, nil)
				near_far := [4]float32{0.05, 250, 0, 0}
				C.vkCmdPushConstants(cmd, p.ssaoBlurLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 16, unsafe.Pointer(&near_far[0]))
				C.vkCmdDraw(cmd, 3, 1, 0, 0)
				C.gk_vk_cmd_end_pass(cmd)

			}

		}
	}
	if r.bloomEnabled == true {

		draw_post_pass := func(fb C.VkFramebuffer, w, h int, pipe C.VkPipeline, layout C.VkPipelineLayout, set C.VkDescriptorSet, push unsafe.Pointer, push_size C.uint32_t) {

			C.gk_vk_cmd_begin_pass(cmd, r.postPass, fb, bloom_extent(w, h), 0, 0, 0, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, pipe)
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, layout, 0, 1, &set, 0, nil)
			if push_size > 0 {
				C.vkCmdPushConstants(cmd, layout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, push_size, push)
			}
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)

		}
		// Bright extraction into the half-resolution base mip.
		t0 := p.bloomDown[0]
		draw_post_pass(t0.fb, t0.w, t0.h, p.brightPipe, p.brightLayout, p.brightSet, nil, 0)
		// Progressive downsample chain.
		for i := 1; i < 4; i++ {

			t := p.bloomDown[i]
			draw_post_pass(t.fb, t.w, t.h, p.downPipe, p.downLayout, p.downSets[i-1], nil, 0)

		}
		// Progressive upsample accumulating every mip.
		for i := 0; i < 3; i++ {

			t := p.bloomUp[i]
			draw_post_pass(t.fb, t.w, t.h, p.upPipe, p.upLayout, p.upSets[i], nil, 0)

		}

	}

	// Final composite to the swapchain, followed by UI overlay.
	C.gk_vk_cmd_begin_pass(cmd, r.renderPass, r.framebuffers[image_index], r.swapExtent, 0, 0, 0, 1, 0)
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.compositePipe)
	set := p.compositeSet
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.compositeLayout, 0, 1, &set, 0, nil)
	bloom_strength := r.bloomStrength
	if r.bloomEnabled == false {
		bloom_strength = 0
	}
	fxaa := float32(0)
	if r.fxaaEnabled == true {
		fxaa = 1
	}
	ao_strength := float32(0)
	if r.ssaoEnabled == true {
		ao_strength = 0.9
	}
	sfx := r.screenFX
	params := [16]float32{
		r.exposure, bloom_strength, fxaa, r.vignette,
		ao_strength, 0.012, r.time, sfx.Damage,
		sfx.LowHealth, sfx.Fade, sfx.Flash, sfx.ShockStrength,
		sfx.ShockCenter[0], sfx.ShockCenter[1], sfx.ShockRadius, 0,
	}
	C.vkCmdPushConstants(cmd, p.compositeLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 64, unsafe.Pointer(&params[0]))
	C.vkCmdDraw(cmd, 3, 1, 0, 0)
	r.drawUI(cmd)
	C.gk_vk_cmd_end_pass(cmd)

}

func (r *Renderer) SetCamera(view_projection mathsMat4, position mathsVec3) {

	r.viewProjection = view_projection
	r.cameraPosition = position

}

// SetClipPlanes records the near/far distances used by the current projection
// so soft-particle depth reconstruction matches the scene depth buffer.
func (r *Renderer) SetClipPlanes(near, far float32) {

	if r == nil || near <= 0 || far <= near {
		return
	}
	r.nearPlane = near
	r.farPlane = far

}

func (r *Renderer) Frame() error {

	if r.is_headless == true {
		return r.headlessFrame()
	} else {
		return r.windowFrame()
	}

}

func (r *Renderer) windowFrame() error {

	if res := C.vkWaitForFences(r.device, 1, &r.inFlight, 1, ^C.uint64_t(0)); res != C.VK_SUCCESS {
		return fmt.Errorf("vulkan.Renderer.Frame: VkWaitForFences: %d", int(res))
	} else {
		if err := r.preparePortalResources(); err == nil {

			var image_index C.uint32_t
			res := C.gk_vk_acquire(r.device, r.swapchain, r.imageAvailable, &image_index)
			if res == -1000001004 {
				return ErrOutOfDate
			} else if res != 0 && res != 1000001003 {
				return fmt.Errorf("vulkan.Renderer.Frame: VkAcquireNextImageKHR: %d", int(res))
			} else {

				C.vkResetFences(r.device, 1, &r.inFlight)
				if err := r.uploadUI(); err == nil {
					if err := r.uploadFX(); err == nil {
						if err := r.uploadBlood(); err == nil {

							r.time += 0.016
							if r.time > 10000 {
								r.time -= 10000
							}
							r.computeShadowMatrix()
							r.updateUniforms()
							// Render recursive destination views children-first. Each view is submitted
							// and completed before the next one so parent portal surfaces can sample
							// their child targets in the same frame; the final wait also makes every
							// target visible to the main scene.
							if r.portal != nil && len(r.portal.frame.Views) > 0 && r.portalCmd != nil {

								pcmd := r.portalCmd
								for slot := range r.portal.frame.Views {

									C.vkResetCommandBuffer(pcmd, 0)
									if res := C.gk_vk_begin_command_buffer(pcmd); res == 0 {

										r.drawPortalView(pcmd, slot)
										if res := C.gk_vk_cmd_finish(pcmd); res != 0 {
											return fmt.Errorf("vulkan.Renderer.Frame: End portal command buffer: %d", int(res))
										} else if res := C.gk_vk_submit_and_wait(r.device, r.graphicsQueue, pcmd); res != 0 {
											return fmt.Errorf("vulkan.Renderer.Frame: Submit portal view %d: %d", slot, int(res))
										}

									} else {
										return fmt.Errorf("vulkan.Renderer.Frame: Begin portal command buffer: %d", int(res))
									}

								}

							}
							cmd := r.commandBuffers[image_index]
							C.vkResetCommandBuffer(cmd, 0)
							if res := C.gk_vk_begin_command_buffer(cmd); res == 0 {

								r.drawShadowPass(cmd)
								r.drawScenePass(cmd)
								r.drawFXPass(cmd)
								r.drawPost(cmd, int(image_index))
								if res := C.gk_vk_cmd_finish(cmd); res == 0 {

									res = C.gk_vk_submit(r.graphicsQueue, r.imageAvailable,
										C.VkPipelineStageFlags(C.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT),
										cmd, r.renderFinished, r.inFlight)
									if res == 0 {

										res = C.gk_vk_present(r.presentQueue, r.renderFinished, r.swapchain, image_index)
										if res == -1000001004 || res == 1000001003 {
											return ErrOutOfDate
										} else if res != 0 {
											return fmt.Errorf("vulkan.Renderer.Frame: VkQueuePresentKHR: %d", int(res))
										} else {
											return nil
										}

									} else {
										return fmt.Errorf("vulkan.Renderer.Frame: VkQueueSubmit: %d", int(res))
									}

								} else {
									return fmt.Errorf("vulkan.Renderer.Frame: End frame: %d", int(res))
								}

							} else {
								return fmt.Errorf("vulkan.Renderer.Frame: Begin command buffer: %d", int(res))
							}

						} else {
							return err
						}
					} else {
						return err
					}
				} else {
					return err
				}

			}

		} else {
			return err
		}
	}

}

// SetDynamicLights replaces the transient light list for the next frame.
// Static level lights and dynamic lights are merged up to maxSceneLights in
// updateUniforms.
func (r *Renderer) SetDynamicLights(lights []DynamicLight) {

	if r == nil {
		return
	}
	r.dynamicLights = append(r.dynamicLights[:0], lights...)

}

func (r *Renderer) updateUniforms() {

	if r.uniformMapped == nil {
		return
	}
	u := sceneUniforms{
		ViewProjection: r.viewProjection,
		CameraPosition: [4]float32{r.cameraPosition.X, r.cameraPosition.Y, r.cameraPosition.Z, r.time},
		Bites:          r.bites,
		LightDirection: r.lightDirection,
		LightColor:     r.lightColor,
		AmbientColor:   r.ambientColor,
		FogColor:       r.fogColor,
		FogParams:      r.fogParams,
		SkyZenith:      r.skyZenith,
		SkyHorizon:     r.skyHorizon,
		SkyGround:      r.skyGround,
	}
	count := 0
	for _, l := range r.levelLights {

		if count >= maxSceneLights {
			break
		}
		u.Lights[count] = l
		count++

	}
	for _, dl := range r.dynamicLights {

		if count >= maxSceneLights {
			break
		}
		c := dl.Color
		i := dl.Intensity
		u.Lights[count] = gpuLight{
			PosRadius:      [4]float32{dl.Position.X, dl.Position.Y, dl.Position.Z, dl.Radius},
			ColorIntensity: [4]float32{c[0] * i, c[1] * i, c[2] * i, 1},
			DirType:        [4]float32{0, 0, 0, 0},
		}
		count++

	}
	u.LightParams = [4]float32{float32(count), 0, 0, 0}
	shadow_on := float32(0)
	if r.shadowsEnabled && r.shadow != nil && r.shadowReady {
		shadow_on = 1
	}
	u.ShadowMatrices = r.shadowVPs
	u.ShadowParams = [4]float32{shadow_on, 1 / float32(shadowMapSize), 0.0016, 0.9}
	u.ShadowSplits = r.shadowSplits
	u.ShadowBiases = r.shadowBiases
	u.ShadowTexels = r.shadowTexels
	u.CameraForward = [4]float32{r.cameraForward.X, r.cameraForward.Y, r.cameraForward.Z, 0}
	u.ClipPlane = [4]float32{0, 0, 0, 1}
	dst := unsafe.Slice((*byte)(r.uniformMapped), int(unsafe.Sizeof(u)))
	src := unsafe.Slice((*byte)(unsafe.Pointer(&u)), int(unsafe.Sizeof(u)))
	copy(dst, src)

}

func (r *Renderer) draw(cmd C.VkCommandBuffer, draw drawItem) {
	r.drawWithLayout(cmd, draw, r.pipelineLayout)
}

func (r *Renderer) drawWithLayout(cmd C.VkCommandBuffer, draw drawItem, layout C.VkPipelineLayout) {

	if draw.material == nil || draw.material.descriptorSet == nil || draw.mesh == nil {
		return
	}
	set := draw.material.descriptorSet
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, layout,
		0, 1, &set, 0, nil)
	offset := C.VkDeviceSize(0)
	C.vkCmdBindVertexBuffers(cmd, 0, 1, &draw.mesh.vertexBuffer, &offset)
	C.vkCmdBindIndexBuffer(cmd, draw.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
	params := draw.material.parameters
	params[2] = draw.flash
	push := pushConstants{
		Model:      draw.model,
		BaseColor:  draw.material.baseColor,
		Parameters: params,
		Emissive:   draw.material.emissive,
	}
	C.vkCmdPushConstants(cmd, layout,
		C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
		0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
	C.vkCmdDrawIndexed(cmd, C.uint32_t(draw.indexCount), 1, C.uint32_t(draw.indexStart), 0, 0)

}

func (r *Renderer) drawSkinned(cmd C.VkCommandBuffer, inst *SkinnedInstance) {
	for _, sub := range inst.submeshes {

		sets := []C.VkDescriptorSet{sub.material.descriptorSet, inst.boneSet}
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.skinnedPipelineLayout,
			0, 2, &sets[0], 0, nil)
		offset := C.VkDeviceSize(0)
		C.vkCmdBindVertexBuffers(cmd, 0, 1, &inst.mesh.vertexBuffer, &offset)
		C.vkCmdBindIndexBuffer(cmd, inst.mesh.indexBuffer, 0, C.VK_INDEX_TYPE_UINT32)
		params := sub.material.parameters
		params[2] = inst.flash
		push := pushConstants{
			Model:      inst.model,
			BaseColor:  sub.material.baseColor,
			Parameters: params,
			Emissive:   sub.material.emissive,
			Effects:    inst.surfaceEffects(),
		}
		C.vkCmdPushConstants(cmd, r.skinnedPipelineLayout,
			C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
			0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDrawIndexed(cmd, C.uint32_t(sub.indexCount), 1, C.uint32_t(sub.indexStart), 0, 0)

	}
}

func (r *Renderer) createUniformBuffer() error {

	var buffer C.VkBuffer
	var memory C.VkDeviceMemory
	var mapped unsafe.Pointer
	if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(unsafe.Sizeof(sceneUniforms{})),
		C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &buffer, &memory, &mapped); res == 0 {

		r.uniformBuffer = buffer
		r.uniformMemory = memory
		r.uniformMapped = mapped
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateUniformBuffer: Uniform buffer: %d", int(res))
	}

}

func (r *Renderer) createPipeline() error {

	vert := C.CBytes(shadersMeshVertex)
	defer C.free(vert)
	frag := C.CBytes(shadersMeshFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, nil, 0, 0,
		(*C.uint32_t)(vert), C.size_t(len(shadersMeshVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shadersMeshFragment)),
		&layout, &pipeline)
	if res == 0 {

		r.pipelineLayout = layout
		r.pipeline = pipeline
		// Depth-disabled overlay pipeline for first-person viewmodels.
		var overlay_layout C.VkPipelineLayout
		var overlay_pipeline C.VkPipeline
		overlay_vert := C.CBytes(shadersMeshVertex)
		defer C.free(overlay_vert)
		overlay_frag := C.CBytes(shadersMeshFragment)
		defer C.free(overlay_frag)
		res = C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, nil, 0, 1,
			(*C.uint32_t)(overlay_vert), C.size_t(len(shadersMeshVertex)),
			(*C.uint32_t)(overlay_frag), C.size_t(len(shadersMeshFragment)),
			&overlay_layout, &overlay_pipeline)
		if res == 0 {

			r.overlayLayout = overlay_layout
			r.overlayPipeline = overlay_pipeline
			return r.createSkinnedPipeline()

		} else {
			return fmt.Errorf("vulkan.Renderer.CreatePipeline: Overlay pipeline: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreatePipeline: Mesh pipeline: %d", int(res))
	}

}

func (r *Renderer) createSkinnedPipeline() error {

	vert := C.CBytes(shadersSkinnedVertex)
	defer C.free(vert)
	frag := C.CBytes(shadersMeshFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_mesh_pipeline(r.device, r.scenePass, r.descriptorLayout, r.boneLayout, 1, 0,
		(*C.uint32_t)(vert), C.size_t(len(shadersSkinnedVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shadersMeshFragment)),
		&layout, &pipeline)
	if res == 0 {

		r.skinnedPipeline = pipeline
		// The skinned pipeline has its own layout because it uses set 1.
		// Store it separately by reusing pipelineLayout for static and a wrapper.
		r.skinnedPipelineLayout = layout
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateSkinnedPipeline: Skinned pipeline: %d", int(res))
	}

}

func (r *Renderer) createWhiteTexture() error {

	rgba := image.NewRGBA(image.Rect(0, 0, 1, 1))
	for i := range rgba.Pix {
		rgba.Pix[i] = 255
	}
	tex, err := r.uploadTexturePixels(1, 1, rgba.Pix)
	if err == nil {

		r.whiteTexture = tex
		return nil

	} else {
		return err
	}

}

func (r *Renderer) UploadScene(scene renderScene) error {

	if r.descriptorPool != nil {

		C.vkDeviceWaitIdle(r.device)
		r.destroyScene()
		C.vkDestroyDescriptorPool(r.device, r.descriptorPool, nil)
		r.descriptorPool = nil
		for _, pool := range r.extraDescriptorPools {

			C.vkDestroyDescriptorPool(r.device, pool, nil)

		}
		r.extraDescriptorPools = nil

	}
	r.meshes = make(map[renderMeshID]*gpuMesh)
	r.materials = make(map[renderMaterialID]*gpuMaterial)
	r.textures = make(map[renderTextureID]*gpuTexture)
	r.draws = nil
	r.instances = nil
	r.skinnedInstances = nil
	if r.portal != nil {

		r.portal.materialsSet = false
		r.portal.materialsOK = false

	}
	if err := r.createWhiteTexture(); err == nil {

		resources := scene.Resources
		if resources != nil {

			material_set := make(map[renderMaterialID]bool)
			type pendingMaterial struct {
				id  renderMaterialID
				mat renderMaterial
			}
			var pending []pendingMaterial
			uploaded_meshes := make(map[renderMeshID]bool)
			for _, draw := range scene.Draws {

				if draw.IndexCount == 0 {
					continue
				}
				if uploaded_meshes[draw.Mesh] == false {

					mesh, err := resources.Mesh(draw.Mesh)
					if err == nil {
						if _, err := r.uploadMesh(mesh); err == nil {
							uploaded_meshes[draw.Mesh] = true
						} else {
							return err
						}
					} else {
						return err
					}

				}
				gpu := r.meshes[draw.Mesh]
				matID := draw.Material
				if matID == "" {
					matID = scene.FallbackMaterial
				}
				if matID == "" {
					matID = "__default__"
				}
				if material_set[matID] == false {

					var mat renderMaterial
					var err error
					if matID == "__default__" {
						mat = renderMaterial{ID: matID, BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16}
					} else {

						mat, err = resources.Material(matID)
						if err != nil {
							return err
						}

					}
					pending = append(pending, pendingMaterial{id: matID, mat: mat})
					r.materials[matID] = &gpuMaterial{}
					material_set[matID] = true

				}
				r.draws = append(r.draws, drawItem{
					mesh: gpu, material: r.materials[matID], model: draw.Model,
					indexStart: draw.IndexStart, indexCount: draw.IndexCount,
				})

			}
			max_sets := len(pending) + 128
			if max_sets == 0 {
				max_sets = 1
			}
			var pool C.VkDescriptorPool
			if res := C.gk_vk_create_descriptor_pool(r.device, C.uint32_t(max_sets), &pool); res == 0 {

				r.descriptorPool = pool
				if len(pending) > 0 {

					sets := make([]C.VkDescriptorSet, len(pending))
					if res := C.gk_vk_allocate_descriptor_sets(r.device, pool, r.descriptorLayout, C.uint32_t(len(pending)), &sets[0]); res == 0 {
						for i, item := range pending {

							gm := r.materials[item.id]
							gm.descriptorSet = sets[i]
							gm.baseColor = item.mat.BaseColor
							gm.parameters = [4]float32{0, item.mat.Shininess, 0, 1}
							emissive_alpha := float32(1)
							if materialUnlit(item.mat) == true {

								emissive_alpha = 0

							}
							gm.emissive = [4]float32{item.mat.Emissive[0], item.mat.Emissive[1], item.mat.Emissive[2], emissive_alpha}
							base, lightmap, texture_mode, err := r.materialTextures(resources, item.mat)
							if err == nil {

								gm.baseView, gm.baseSampler = base.view, base.sampler
								gm.lightmapView, gm.lightmapSampler = lightmap.view, lightmap.sampler
								gm.parameters[0] = float32(texture_mode)
								if gm.parameters[1] < 1 {
									gm.parameters[1] = 16
								}
								sv, ss := r.shadowDescriptorViews()
								C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
									base.view, base.sampler, lightmap.view, lightmap.sampler,
									sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])

							} else {
								return err
							}

						}
					} else {
						return fmt.Errorf("vulkan.Renderer.UploadScene: Allocate descriptor sets: %d", int(res))
					}

				}
				if len(pending) == 0 {

					fallback := &gpuMaterial{baseColor: [4]float32{1, 1, 1, 1}, parameters: [4]float32{0, 16, 0, 1}}
					fallback.baseView, fallback.baseSampler = r.whiteTexture.view, r.whiteTexture.sampler
					fallback.lightmapView, fallback.lightmapSampler = r.whiteTexture.view, r.whiteTexture.sampler
					sets := make([]C.VkDescriptorSet, 1)
					if res := C.gk_vk_allocate_descriptor_sets(r.device, pool, r.descriptorLayout, 1, &sets[0]); res == 0 {

						fallback.descriptorSet = sets[0]
						sv, ss := r.shadowDescriptorViews()
						C.gk_vk_update_descriptors_shadow(r.device, fallback.descriptorSet, r.uniformBuffer,
							r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
							sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
						for i := range r.draws {
							r.draws[i].material = fallback
						}
						r.materials[""] = fallback

					} else {
						return fmt.Errorf("vulkan.Renderer.UploadScene: Allocate fallback descriptor set: %d", int(res))
					}

				}
				if scene.Environment.Sun != nil {

					d := scene.Environment.Sun.Direction
					if d.LengthSquared() < 1e-8 {
						d = mathsV3(0, -1, 0)
					}
					d = d.Normalize()
					c := scene.Environment.Sun.Color
					intensity := scene.Environment.Sun.Intensity
					r.lightDirection = [4]float32{d.X, d.Y, d.Z, 0}
					r.lightColor = [4]float32{c[0] * intensity, c[1] * intensity, c[2] * intensity, 1}

				} else {

					r.lightDirection = [4]float32{0, -1, 0, 0}
					r.lightColor = [4]float32{1, 1, 1, 1}

				}
				a := scene.Environment.Ambient
				r.ambientColor = [4]float32{a[0], a[1], a[2], 1}
				fog_col := [3]float32{0.10, 0.11, 0.22}
				r.fogParams = [4]float32{80, 400, 0, 0}
				if scene.Environment.Fog != nil {

					f := scene.Environment.Fog
					fog_col = [3]float32{f.Color[0], f.Color[1], f.Color[2]}
					r.fogParams = [4]float32{f.Start, f.End, 0, 1}

				}
				r.fogColor = [4]float32{fog_col[0], fog_col[1], fog_col[2], 1}
				r.skyHorizon = [4]float32{fog_col[0]*0.85 + 0.03, fog_col[1]*0.85 + 0.035, fog_col[2]*0.85 + 0.07, 1}
				r.skyGround = [4]float32{fog_col[0] * 0.35, fog_col[1] * 0.35, fog_col[2] * 0.4, 1}
				r.skyZenith = [4]float32{fog_col[0]*0.22 + 0.015, fog_col[1]*0.24 + 0.022, fog_col[2]*0.4 + 0.065, 1}
				if scene.Environment.Daylight == true {

					r.skyZenith = [4]float32{.045, .12, .95, 0}
					r.skyHorizon = [4]float32{.47, .66, 1, 1}

				}
				r.levelLights = r.levelLights[:0]
				for _, spec := range scene.Lights {

					if len(r.levelLights) >= maxSceneLights {
						break
					}
					radius := spec.Range
					if radius <= 0 {
						radius = 18
					}
					pos := spec.Position
					col := spec.Color
					intensity := spec.Intensity
					var l gpuLight
					switch spec.Type {

					case renderLightPoint:
						l = gpuLight{
							PosRadius:      [4]float32{pos.X, pos.Y, pos.Z, radius},
							ColorIntensity: [4]float32{col[0] * intensity, col[1] * intensity, col[2] * intensity, 1},
							DirType:        [4]float32{0, 0, 0, 0},
						}

					case renderLightSpot:
						dir := spec.Direction
						if dir.LengthSquared() < 1e-6 {
							dir = mathsV3(0, -1, 0)
						}
						dir = dir.Normalize()
						inner := float32(20) * mathsDegToRad
						outer := float32(35) * mathsDegToRad
						if spec.InnerCone > 0 {
							inner = spec.InnerCone * mathsDegToRad
						}
						if spec.OuterCone > 0 {
							outer = spec.OuterCone * mathsDegToRad
						}
						l = gpuLight{
							PosRadius:      [4]float32{pos.X, pos.Y, pos.Z, radius},
							ColorIntensity: [4]float32{col[0] * intensity, col[1] * intensity, col[2] * intensity, 1},
							DirType:        [4]float32{dir.X, dir.Y, dir.Z, 1},
							Cone:           [4]float32{float32(math.Cos(float64(inner))), float32(math.Cos(float64(outer))), 0, 0},
						}

					default:
						continue

					}
					if len(r.levelLights) < maxSceneLights {
						r.levelLights = append(r.levelLights, l)
					}

				}
				r.dynamicLights = nil
				return nil

			} else {
				return fmt.Errorf("vulkan.Renderer.UploadScene: Descriptor pool: %d", int(res))
			}

		} else {
			return fmt.Errorf("vulkan.Renderer.UploadScene: Scene has no resource provider")
		}

	} else {
		return err
	}

}

func (r *Renderer) AddMeshInstance(resources renderResources, meshID renderMeshID) (*MeshInstance, error) {

	if r.descriptorPool != nil {

		mesh, err := resources.Mesh(meshID)
		if err == nil {

			gpu, err := r.uploadMesh(mesh)
			if err == nil {

				inst := &MeshInstance{}
				for _, sub := range mesh.Submeshes {

					if sub.IndexCount == 0 {
						continue
					}
					var mat *gpuMaterial
					if sub.Material == "" {
						mat, err = r.ensureDefaultMaterial()
					} else {
						mat, err = r.ensureMaterial(resources, sub.Material)
					}
					if err == nil {
						inst.draws = append(inst.draws, drawItem{
							mesh: gpu, material: mat, model: mathsM4Identity(),
							indexStart: sub.IndexStart, indexCount: sub.IndexCount,
						})
					} else {
						return nil, err
					}

				}
				r.instances = append(r.instances, inst)
				return inst, nil

			} else {
				return nil, err
			}

		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("vulkan.Renderer.AddMeshInstance: Scene must be uploaded before adding mesh instances")
	}

}

// AddSolidBoxInstance creates a runtime unit-cube mesh instance with a flat
// colored PBR-ish material. Scale the returned instance to the desired block or
// door-frame dimensions. Used for dynamic elevators and portal doors that do
// not depend on a style-specific model asset.
func (r *Renderer) AddSolidBoxInstance(color [4]float32, emissive [3]float32) (*MeshInstance, error) {

	if r.descriptorPool != nil {

		const meshID renderMeshID = "runtime/solid_box"
		mesh, err := r.uploadMesh(unitBoxMesh(meshID))
		if err == nil {

			gm := &gpuMaterial{
				baseColor:  color,
				parameters: [4]float32{0, 24, 0, 1},
				emissive:   [4]float32{emissive[0], emissive[1], emissive[2], 1},
				baseView:   r.whiteTexture.view, baseSampler: r.whiteTexture.sampler,
				lightmapView: r.whiteTexture.view, lightmapSampler: r.whiteTexture.sampler,
			}
			set, alloc_err := r.allocateMaterialDescriptorSet()
			if alloc_err == nil {

				gm.descriptorSet = set
				sv, ss := r.shadowDescriptorViews()
				C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
					r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
					sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
				inst := &MeshInstance{draws: []drawItem{{
					mesh: mesh, material: gm, model: mathsM4Identity(),
					indexStart: 0, indexCount: mesh.indexCount,
				}}}
				r.instances = append(r.instances, inst)
				if r.portal != nil {

					r.portal.materialsSet = false
					r.portal.materialsOK = false

				}
				return inst, nil

			} else {
				return nil, fmt.Errorf("vulkan.Renderer.AddSolidBoxInstance: Solid box descriptor: %w", alloc_err)
			}

		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("vulkan.Renderer.AddSolidBoxInstance: Scene must be uploaded before adding solid instances")
	}

}

func (r *Renderer) ensureDefaultMaterial() (*gpuMaterial, error) {

	if mat, ok := r.materials[""]; (ok && mat.descriptorSet != nil) == false {

		fallback := &gpuMaterial{baseColor: [4]float32{1, 1, 1, 1}, parameters: [4]float32{0, 16, 0, 1}}
		fallback.baseView, fallback.baseSampler = r.whiteTexture.view, r.whiteTexture.sampler
		fallback.lightmapView, fallback.lightmapSampler = r.whiteTexture.view, r.whiteTexture.sampler
		set, alloc_err := r.allocateMaterialDescriptorSet()
		if alloc_err == nil {

			fallback.descriptorSet = set
			sv, ss := r.shadowDescriptorViews()
			C.gk_vk_update_descriptors_shadow(r.device, fallback.descriptorSet, r.uniformBuffer,
				r.whiteTexture.view, r.whiteTexture.sampler, r.whiteTexture.view, r.whiteTexture.sampler,
				sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
			r.materials[""] = fallback
			if r.portal != nil {

				r.portal.materialsSet = false
				r.portal.materialsOK = false

			}
			return fallback, nil

		} else {
			return nil, fmt.Errorf("vulkan.Renderer.EnsureDefaultMaterial: Allocate fallback descriptor set: %w", alloc_err)
		}

	} else {
		return mat, nil
	}

}

// allocateMaterialDescriptorSet returns a descriptor set for a new material.
// If the scene's initial descriptor pool is exhausted (for example a tiled
// level with no geometry followed by many dynamically added door/card meshes),
// grow the material pool instead of failing to render.
func (r *Renderer) allocateMaterialDescriptorSet() (C.VkDescriptorSet, error) {

	if r.descriptorPool != nil {

		var set C.VkDescriptorSet
		if res := C.gk_vk_allocate_descriptor_sets(r.device, r.descriptorPool, r.descriptorLayout, 1, &set); res == 0 {

			return set, nil

		}

	}
	const extra_sets = 512
	var pool C.VkDescriptorPool
	if res := C.gk_vk_create_descriptor_pool(r.device, extra_sets, &pool); res == 0 {

		var set C.VkDescriptorSet
		if alloc_res := C.gk_vk_allocate_descriptor_sets(r.device, pool, r.descriptorLayout, 1, &set); alloc_res == 0 {

			if r.descriptorPool != nil {

				r.extraDescriptorPools = append(r.extraDescriptorPools, r.descriptorPool)

			}
			r.descriptorPool = pool
			return set, nil

		} else {

			C.vkDestroyDescriptorPool(r.device, pool, nil)
			return nil, fmt.Errorf("vulkan.Renderer.EnsureMaterial: Allocate descriptor set: %d", int(alloc_res))

		}

	} else {
		return nil, fmt.Errorf("vulkan.Renderer.EnsureMaterial: Allocate descriptor pool: %d", int(res))
	}

}

func (r *Renderer) ensureMaterial(resources renderResources, id renderMaterialID) (*gpuMaterial, error) {

	if mat, ok := r.materials[id]; (ok && mat.descriptorSet != nil) == false {

		src, err := resources.Material(id)
		if err == nil {

			gm := &gpuMaterial{baseColor: src.BaseColor, parameters: [4]float32{0, src.Shininess, 0, 0}}
			gm.emissive = [4]float32{src.Emissive[0], src.Emissive[1], src.Emissive[2], 1}
			if materialUnlit(src) == true {

				gm.emissive[3] = 0

			}
			if gm.parameters[1] < 1 {
				gm.parameters[1] = 16
			}
			base, lightmap, texture_mode, err := r.materialTextures(resources, src)
			if err == nil {

				gm.baseView, gm.baseSampler = base.view, base.sampler
				gm.lightmapView, gm.lightmapSampler = lightmap.view, lightmap.sampler
				gm.parameters[0] = float32(texture_mode)
				set, alloc_err := r.allocateMaterialDescriptorSet()
				if alloc_err == nil {

					gm.descriptorSet = set
					sv, ss := r.shadowDescriptorViews()
					C.gk_vk_update_descriptors_shadow(r.device, gm.descriptorSet, r.uniformBuffer,
						base.view, base.sampler, lightmap.view, lightmap.sampler,
						sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
					r.materials[id] = gm
					return gm, nil

				} else {
					return nil, fmt.Errorf("vulkan.Renderer.EnsureMaterial: Allocate descriptor set for %q: %w", id, alloc_err)
				}

			} else {
				return nil, err
			}

		} else {
			return nil, err
		}

	} else {
		return mat, nil
	}

}

// materialTextures resolves the material's two texture slots. mode is 0 for
// no second texture, 1 for a legacy lightmap sampled at UV1, and 2 for a
// packed PBR surface map sampled at UV0.
func (r *Renderer) materialTextures(resources renderResources, mat renderMaterial) (*gpuTexture, *gpuTexture, int, error) {

	var base, second *gpuTexture
	mode := 0
	base_index := -1
	for i, layer := range mat.Layers {

		if layer.Texture == "" || layer.Flags&renderMaterialLayerFlagSurface != 0 {
			continue
		}
		if layer.UVSet == 0 && base_index < 0 {

			tex, err := r.getTexture(resources, layer.Texture)
			if err == nil {

				base = tex
				base_index = i

			} else {
				return nil, nil, 0, err
			}

		}

	}
	for i, layer := range mat.Layers {

		if layer.Texture == "" || i == base_index {
			continue
		}
		if layer.Flags&renderMaterialLayerFlagSurface != 0 {

			tex, err := r.getTexture(resources, layer.Texture)
			if err == nil {

				second = tex
				mode = 2
				break

			} else {
				return nil, nil, 0, err
			}

		}

	}
	if mode == 0 {
		for i, layer := range mat.Layers {

			if layer.Texture == "" || i == base_index {
				continue
			}
			if layer.UVSet == 1 || layer.Blend == renderBlendMultiply || layer.Blend == renderBlendMultiply2 {

				tex, err := r.getTexture(resources, layer.Texture)
				if err == nil {

					second = tex
					mode = 1
					break

				} else {
					return nil, nil, 0, err
				}

			}

		}
	}
	if base == nil {
		base = r.whiteTexture
	}
	if second == nil {
		second = r.whiteTexture
	}
	return base, second, mode, nil

}

func (r *Renderer) getTexture(resources renderResources, id renderTextureID) (*gpuTexture, error) {

	if id == "" {
		return r.whiteTexture, nil
	} else if tex, ok := r.textures[id]; ok == true {
		return tex, nil
	} else {

		tex, err := resources.Texture(id)
		if err == nil {

			var pixels []byte
			width, height := int(tex.Width), int(tex.Height)
			switch tex.Format {

			case renderTextureFormatRGBA8:
				pixels = tex.Data

			case renderTextureFormatPNG:
				img, err := png.Decode(bytes.NewReader(tex.Data))
				if err == nil {

					rgba := image.NewRGBA(image.Rect(0, 0, width, height))
					draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
					pixels = rgba.Pix

				} else {
					return nil, fmt.Errorf("vulkan.Renderer.GetTexture: Decode texture %q: %w", id, err)
				}

			default:
				return nil, fmt.Errorf("vulkan.Renderer.GetTexture: Texture %q has unsupported format", id)

			}
			if len(pixels) >= width*height*4 {

				gpu, err := r.uploadTexturePixels(width, height, pixels)
				if err == nil {

					r.textures[id] = gpu
					return gpu, nil

				} else {
					return nil, err
				}

			} else {
				return nil, fmt.Errorf("vulkan.Renderer.GetTexture: Texture %q has incomplete pixel data", id)
			}

		} else {
			return nil, err
		}

	}

}

func (r *Renderer) uploadTexturePixels(width, height int, pixels []byte) (*gpuTexture, error) {

	var image_handle C.VkImage
	var memory C.VkDeviceMemory
	var view C.VkImageView
	var sampler C.VkSampler
	res := C.gk_vk_create_texture(r.device, r.physical, r.graphicsQueue, r.commandPool,
		C.uint32_t(width), C.uint32_t(height), (*C.uint8_t)(unsafe.Pointer(&pixels[0])),
		&image_handle, &memory, &view, &sampler)
	if res == 0 {
		return &gpuTexture{image: image_handle, memory: memory, view: view, sampler: sampler}, nil
	} else {
		return nil, fmt.Errorf("vulkan.Renderer.UploadTexturePixels: Create texture: %d", int(res))
	}

}

func (r *Renderer) uploadMesh(mesh renderMesh) (*gpuMesh, error) {

	if existing, ok := r.meshes[mesh.ID]; ok == true {
		return existing, nil
	} else if len(mesh.Vertices) == 0 || len(mesh.Indices) == 0 {
		return nil, fmt.Errorf("vulkan.Renderer.UploadMesh: Mesh %q is empty", mesh.ID)
	} else if unsafe.Sizeof(renderVertex{}) != 64 {
		return nil, fmt.Errorf("vulkan.Renderer.UploadMesh: Unexpected vertex size %d", unsafe.Sizeof(renderVertex{}))
	} else {

		gpu := &gpuMesh{indexCount: uint32(len(mesh.Indices))}
		vertex_bytes := unsafe.Slice((*byte)(unsafe.Pointer(&mesh.Vertices[0])), len(mesh.Vertices)*int(unsafe.Sizeof(renderVertex{})))
		if err := r.uploadBuffer(vertex_bytes, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT, &gpu.vertexBuffer, &gpu.vertexMemory); err == nil {

			index_bytes := unsafe.Slice((*byte)(unsafe.Pointer(&mesh.Indices[0])), len(mesh.Indices)*4)
			if err := r.uploadBuffer(index_bytes, C.VK_BUFFER_USAGE_INDEX_BUFFER_BIT, &gpu.indexBuffer, &gpu.indexMemory); err != nil {

				C.gk_vk_destroy_buffer(r.device, gpu.vertexBuffer, gpu.vertexMemory)
				return nil, fmt.Errorf("vulkan.Renderer.UploadMesh: Mesh %q indices: %w", mesh.ID, err)

			}
			r.meshes[mesh.ID] = gpu
			return gpu, nil

		} else {
			return nil, fmt.Errorf("vulkan.Renderer.UploadMesh: Mesh %q vertices: %w", mesh.ID, err)
		}

	}

}

func (r *Renderer) uploadBuffer(data []byte, usage C.VkBufferUsageFlags, buffer *C.VkBuffer, memory *C.VkDeviceMemory) error {

	var mapped unsafe.Pointer
	if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(len(data)), usage, buffer, memory, &mapped); res == 0 {

		dst := unsafe.Slice((*byte)(mapped), len(data))
		copy(dst, data)
		C.gk_vk_unmap(r.device, *memory)
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.UploadBuffer: Create buffer: %d", int(res))
	}

}

func (r *Renderer) destroyScene() {

	if r.device == nil {
		return
	}
	for _, inst := range r.skinnedInstances {
		inst.destroy()
	}
	r.skinnedInstances = nil
	if r.bonePool != nil {
		C.vkResetDescriptorPool(r.device, r.bonePool, 0)
	}
	for _, mesh := range r.meshes {

		if mesh == nil {
			continue
		}
		C.gk_vk_destroy_buffer(r.device, mesh.vertexBuffer, mesh.vertexMemory)
		C.gk_vk_destroy_buffer(r.device, mesh.indexBuffer, mesh.indexMemory)

	}
	for _, tex := range r.textures {

		if tex == nil {
			continue
		}
		C.gk_vk_destroy_texture(r.device, tex.image, tex.memory, tex.view, tex.sampler)

	}
	if r.whiteTexture != nil {

		C.gk_vk_destroy_texture(r.device, r.whiteTexture.image, r.whiteTexture.memory, r.whiteTexture.view, r.whiteTexture.sampler)
		r.whiteTexture = nil

	}
	r.meshes = nil
	r.materials = nil
	r.textures = nil
	r.draws = nil

}

func (r *Renderer) createShadow() error {

	s := &shadowState{}
	if res := C.gk_vk_create_shadow_render_pass(r.device, r.depthFormat, &s.pass); res == 0 {

		for i := 0; i < shadowCascadeCount; i++ {

			c := &s.cascades[i]
			c.size = shadowCascadeSizes[i]
			if res := C.gk_vk_create_shadow_target(r.device, r.physical, C.uint32_t(c.size), r.depthFormat,
				&c.image, &c.memory, &c.view, &c.sampler); res != 0 {

				r.destroyShadowState(s)
				return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow target %d: %d", i, int(res))

			}
			if res := C.gk_vk_create_framebuffer_depth(r.device, s.pass, c.view, C.uint32_t(c.size), C.uint32_t(c.size), &c.fb); res != 0 {

				r.destroyShadowState(s)
				return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow framebuffer %d: %d", i, int(res))

			}
			if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(64), C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT,
				&c.ubo, &c.uboMemory, &c.uboMapped); res != 0 {

				r.destroyShadowState(s)
				return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow uniform buffer %d: %d", i, int(res))

			}

		}
		if res := C.gk_vk_create_shadow_descriptor_layout(r.device, &s.setLayout); res != 0 {

			r.destroyShadowState(s)
			return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow descriptor layout: %d", int(res))

		}
		if res := C.gk_vk_create_descriptor_pool(r.device, shadowCascadeCount, &s.pool); res != 0 {

			r.destroyShadowState(s)
			return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow descriptor pool: %d", int(res))

		}
		sets := make([]C.VkDescriptorSet, shadowCascadeCount)
		if res := C.gk_vk_allocate_descriptor_sets(r.device, s.pool, s.setLayout, shadowCascadeCount, &sets[0]); res != 0 {

			r.destroyShadowState(s)
			return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow descriptor sets: %d", int(res))

		}
		for i := range sets {

			s.cascades[i].set = sets[i]
			C.gk_vk_update_bone_descriptor(r.device, sets[i], s.cascades[i].ubo)

		}

		frag := C.CBytes(shadersShadowFragment)
		defer C.free(frag)
		make_pipe := func(skinned int32, vert []byte) (C.VkPipelineLayout, C.VkPipeline, error) {

			vert_bytes := C.CBytes(vert)
			defer C.free(vert_bytes)
			var layout C.VkPipelineLayout
			var pipeline C.VkPipeline
			res := C.gk_vk_create_shadow_pipeline(r.device, s.pass, s.setLayout, r.boneLayout, C.int32_t(skinned),
				(*C.uint32_t)(vert_bytes), C.size_t(len(vert)),
				(*C.uint32_t)(frag), C.size_t(len(shadersShadowFragment)),
				&layout, &pipeline)
			if res == 0 {
				return layout, pipeline, nil
			} else {
				return nil, nil, fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow pipeline (skinned=%d): %d", skinned, int(res))
			}

		}
		var err error
		if s.layoutStatic, s.pipeStatic, err = make_pipe(0, shadersShadowVertex); err != nil {

			r.destroyShadowState(s)
			return err

		}
		if s.layoutSkinned, s.pipeSkinned, err = make_pipe(1, shadersShadowSkinnedVertex); err != nil {

			r.destroyShadowState(s)
			return err

		}
		r.shadow = s
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateShadow: Shadow render pass: %d", int(res))
	}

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
	destroy_pipe := func(pipe *C.VkPipeline, layout *C.VkPipelineLayout) {

		if *pipe != nil {

			C.vkDestroyPipeline(r.device, *pipe, nil)
			*pipe = nil

		}
		if *layout != nil {

			C.vkDestroyPipelineLayout(r.device, *layout, nil)
			*layout = nil

		}

	}
	destroy_pipe(&s.pipeStatic, &s.layoutStatic)
	destroy_pipe(&s.pipeSkinned, &s.layoutSkinned)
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
func (r *Renderer) SetShadowsEnabled(is_enabled bool) {
	if r != nil {
		r.shadowsEnabled = is_enabled
	}
}

func (r *Renderer) shadowDescriptorViews() ([shadowCascadeCount]C.VkImageView, [shadowCascadeCount]C.VkSampler) {

	var views [shadowCascadeCount]C.VkImageView
	var samplers [shadowCascadeCount]C.VkSampler
	fallback_view, fallback_sampler := C.VkImageView(nil), C.VkSampler(nil)
	if r.whiteTexture != nil {
		fallback_view, fallback_sampler = r.whiteTexture.view, r.whiteTexture.sampler
	}
	for i := 0; i < shadowCascadeCount; i++ {

		views[i], samplers[i] = fallback_view, fallback_sampler
		if r.shadow != nil && r.shadow.cascades[i].view != nil {
			views[i], samplers[i] = r.shadow.cascades[i].view, r.shadow.cascades[i].sampler
		}

	}
	return views, samplers

}

func (r *Renderer) computeShadowMatrix() bool {

	r.shadowReady = false
	if (r.shadowsEnabled == false || r.shadow == nil) == false {

		inv, ok := r.viewProjection.Inverse()
		if ok == true {

			near_center := unproject(inv, 0, 0, 0)
			far_center := unproject(inv, 0, 0, 1)
			to_far := far_center.Sub(near_center)
			if to_far.LengthSquared() >= 1e-8 {

				forward := to_far.Normalize()
				near_dist := near_center.Sub(r.cameraPosition).Length()
				far_dist := far_center.Sub(r.cameraPosition).Length()
				if isFinite32(near_dist) == false || isFinite32(far_dist) == false || far_dist <= near_dist || near_dist <= 0 {
					return false
				} else if far_dist-near_dist < 0.01 {
					return false
				} else {

					shadow_far := far_dist
					if shadow_far > shadowMaxDistance {
						shadow_far = shadowMaxDistance
					}
					if shadow_far < near_dist+1 {
						shadow_far = near_dist + 1
					}
					near_clip := near_dist
					if near_clip < 0.01 {
						near_clip = 0.01
					}
					const cascade_count_f = float32(shadowCascadeCount)
					const lambda = float32(0.85)
					split := func(i int) float32 {

						p := float32(i) / cascade_count_f
						log_split := near_clip * float32(math.Pow(float64(shadow_far/near_clip), float64(p)))
						lin_split := near_clip + (shadow_far-near_clip)*p
						return lambda*log_split + (1-lambda)*lin_split

					}
					split0 := split(1)
					split1 := split(2)
					if (split0 <= near_clip || split1 <= split0 || shadow_far <= split1) == false {

						dir := mathsV3(r.lightDirection[0], r.lightDirection[1], r.lightDirection[2])
						if dir.LengthSquared() < 1e-8 {
							dir = mathsV3(0, -1, 0)
						}
						dir = dir.Normalize()
						up := mathsV3(0, 1, 0)
						if math.Abs(float64(dir.Dot(up))) > 0.95 {
							up = mathsV3(1, 0, 0)
						}

						var far_corners [4]mathsVec3
						far_corners[0] = unproject(inv, -1, -1, 1)
						far_corners[1] = unproject(inv, 1, -1, 1)
						far_corners[2] = unproject(inv, 1, 1, 1)
						far_corners[3] = unproject(inv, -1, 1, 1)
						for _, c := range far_corners {
							if c.IsFinite() == false {
								return false
							}
						}

						splits := [3][2]float32{
							{near_clip, split0},
							{split0, split1},
							{split1, shadow_far},
						}
						for cascade := 0; cascade < shadowCascadeCount; cascade++ {

							start, end := splits[cascade][0], splits[cascade][1]
							var corners [8]mathsVec3
							for i := 0; i < 4; i++ {

								ray := far_corners[i].Sub(r.cameraPosition)
								corners[i] = r.cameraPosition.Add(ray.Scale(start / far_dist))
								corners[4+i] = r.cameraPosition.Add(ray.Scale(end / far_dist))

							}
							center := mathsVec3{}
							for _, c := range corners {
								center = center.Add(c)
							}
							center = center.Scale(1.0 / 8.0)
							const light_pull = float32(200)
							light_view := mathsLookAtRH(center.Sub(dir.Scale(light_pull)), center, up)

							min_x, min_y, min_z := float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32)
							max_x, max_y, max_z := float32(-math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32)
							for _, c := range corners {

								p := light_view.TransformPoint(c)
								if p.X < min_x {
									min_x = p.X
								}
								if p.X > max_x {
									max_x = p.X
								}
								if p.Y < min_y {
									min_y = p.Y
								}
								if p.Y > max_y {
									max_y = p.Y
								}
								if p.Z < min_z {
									min_z = p.Z
								}
								if p.Z > max_z {
									max_z = p.Z
								}

							}
							depth_near := -max_z
							depth_far := -min_z
							near := depth_near - 90
							if near < 0.1 {
								near = 0.1
							}
							far := depth_far + 10
							if far <= near {
								far = near + 1
							}
							width := max_x - min_x
							height := max_y - min_y
							half := 0.5 * width
							if height*0.5 > half {
								half = 0.5 * height
							}
							if half < 1 {
								half = 1
							}
							half *= 1.08
							half += 0.25
							cascade_size := float32(shadowCascadeSizes[cascade])
							texel := 2 * half / cascade_size
							cx := float32(math.Round(float64((min_x+max_x)*0.5/texel))) * texel
							cy := float32(math.Round(float64((min_y+max_y)*0.5/texel))) * texel
							proj := mathsOrthographicRH(cx-half, cx+half, cy-half, cy+half, near, far)
							r.shadowVPs[cascade] = proj.Mul(light_view)
							r.shadowTexels[cascade] = 1 / cascade_size
							bias := float32(0.11) / (far - near)
							if bias < 0.00035 {
								bias = 0.00035
							}
							if bias > 0.006 {
								bias = 0.006
							}
							r.shadowBiases[cascade] = bias

						}
						r.shadowSplits = [4]float32{split0, split1, shadow_far, 0.14}
						r.cameraForward = forward
						r.shadowReady = true
						return true

					} else {
						return false
					}

				}

			} else {
				return false
			}

		} else {
			return false
		}

	} else {
		return false
	}

}

// ShadowCoversPoint reports whether a world point lies inside any active sun
// shadow cascade. Gameplay uses it to choose between a subtle grounding blob
// and a stronger fallback blob outside shadow coverage.
func (r *Renderer) ShadowCoversPoint(p mathsVec3) bool {

	if (r == nil || r.shadowsEnabled == false || r.shadow == nil || r.shadowReady == false) == false {

		for c := 0; c < shadowCascadeCount; c++ {

			clip := r.shadowVPs[c].TransformPoint(p)
			if clip.X >= -1 && clip.X <= 1 && clip.Y >= -1 && clip.Y <= 1 && clip.Z >= 0 && clip.Z <= 1 {
				return true
			}

		}
		return false

	} else {
		return false
	}

}

func (r *Renderer) drawShadowPass(cmd C.VkCommandBuffer) {

	s := r.shadow
	if s == nil || r.shadowsEnabled == false || r.shadowReady == false {
		return
	}
	for cascade := 0; cascade < shadowCascadeCount; cascade++ {

		c := &s.cascades[cascade]
		if c.uboMapped == nil || c.fb == nil || c.set == nil {
			continue
		}
		extent := C.VkExtent2D{width: C.uint32_t(c.size), height: C.uint32_t(c.size)}
		*(*mathsMat4)(c.uboMapped) = r.shadowVPs[cascade]
		C.gk_vk_cmd_begin_shadow_pass(cmd, s.pass, c.fb, extent, C.float(1.0))

		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.pipeStatic)
		set := c.set
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, s.layoutStatic, 0, 1, &set, 0, nil)
		draw_static := func(d drawItem) {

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
			draw_static(d)
		}
		for _, inst := range r.instances {

			if inst == nil || inst.overlay || inst.portalOnly {
				continue
			}
			for _, d := range inst.draws {
				draw_static(d)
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

func (r *Renderer) AddSkinnedInstance(resources renderResources, meshID renderMeshID, clip_i_ds map[string]animationsClipID) (*SkinnedInstance, error) {

	if (r.bonePool == nil || r.skinnedPipeline == nil) == false {

		mesh, err := resources.Mesh(meshID)
		if err == nil {
			if mesh.Skeleton == "" {
				return nil, fmt.Errorf("vulkan.Renderer.AddSkinnedInstance: Mesh %q has no skeleton", meshID)
			} else {

				skeleton, err := resources.Skeleton(mesh.Skeleton)
				if err == nil {
					if len(skeleton.Bones) > maxBones {
						return nil, fmt.Errorf("vulkan.Renderer.AddSkinnedInstance: Skeleton %q has %d bones (max %d)", skeleton.ID, len(skeleton.Bones), maxBones)
					} else {

						gpu, err := r.uploadMesh(mesh)
						if err == nil {

							inst := &SkinnedInstance{
								renderer: r, mesh: gpu, skeleton: skeleton,
								clips: make(map[string]animationsClip), speed: 1,
								headBone: -1, boneIndex: make(map[string]int),
								model: mathsM4Identity(),
							}
							for i, bone := range skeleton.Bones {

								inst.boneIndex[bone.Name] = i
								if bone.Name == "Head" {
									inst.headBone = i
								}

							}
							for name, id := range clip_i_ds {

								clip, err := resources.Clip(id)
								if err == nil {
									inst.clips[name] = clip
								} else {
									return nil, err
								}

							}
							var size = C.VkDeviceSize(maxBones * int(unsafe.Sizeof(mathsMat4{})))
							if res := C.gk_vk_create_buffer(r.device, r.physical, size,
								C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &inst.boneBuffer, &inst.boneMemory, &inst.boneMapped); res == 0 {

								sets := make([]C.VkDescriptorSet, 1)
								if res := C.gk_vk_allocate_descriptor_sets(r.device, r.bonePool, r.boneLayout, 1, &sets[0]); res != 0 {

									C.gk_vk_destroy_buffer(r.device, inst.boneBuffer, inst.boneMemory)
									return nil, fmt.Errorf("vulkan.Renderer.AddSkinnedInstance: Bone descriptor set: %d", int(res))

								}
								inst.boneSet = sets[0]
								C.gk_vk_update_bone_descriptor(r.device, inst.boneSet, inst.boneBuffer)
								for _, sub := range mesh.Submeshes {

									if sub.IndexCount == 0 {
										continue
									}
									var mat *gpuMaterial
									if sub.Material == "" {
										mat, err = r.ensureDefaultMaterial()
									} else {
										mat, err = r.ensureMaterial(resources, sub.Material)
									}
									if err == nil {
										inst.submeshes = append(inst.submeshes, skinnedSubmesh{
											material: mat, indexStart: sub.IndexStart, indexCount: sub.IndexCount,
										})
									} else {
										return nil, err
									}

								}
								r.skinnedInstances = append(r.skinnedInstances, inst)
								return inst, nil

							} else {
								return nil, fmt.Errorf("vulkan.Renderer.AddSkinnedInstance: Bone buffer: %d", int(res))
							}

						} else {
							return nil, err
						}

					}
				} else {
					return nil, err
				}

			}
		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("vulkan.Renderer.AddSkinnedInstance: Skinned renderer is not initialized")
	}

}

func (r *Renderer) createSky() error {

	vert := C.CBytes(shadersSkyVertex)
	defer C.free(vert)
	frag := C.CBytes(shadersSkyFragment)
	defer C.free(frag)
	var layout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_sky_pipeline(r.device, r.scenePass,
		(*C.uint32_t)(vert), C.size_t(len(shadersSkyVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shadersSkyFragment)),
		&layout, &pipeline)
	if res == 0 {

		r.sky = &skyState{pipeline: pipeline, layout: layout}
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateSky: Sky pipeline: %d", int(res))
	}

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

func (r *Renderer) drawSkyView(cmd C.VkCommandBuffer, view_projection mathsMat4, camera_position mathsVec3) {

	if r.sky == nil {
		return
	}
	inv, ok := view_projection.Inverse()
	if ok == false {
		return
	}
	sun := mathsV3(-r.lightDirection[0], -r.lightDirection[1], -r.lightDirection[2])
	if sun.LengthSquared() < 1e-6 {
		sun = mathsV3(0, 1, 0)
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
		CameraPos:         [4]float32{camera_position.X, camera_position.Y, camera_position.Z, 1},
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

func (r *Renderer) createUI() error {

	if unsafe.Sizeof(uiVertex{}) == 32 {

		u := &uiState{capacity: 65536}
		if res := C.gk_vk_create_ui_descriptor_layout(r.device, &u.descriptorLayout); res == 0 {

			if res := C.gk_vk_create_descriptor_pool(r.device, 1, &u.pool); res != 0 {

				r.destroyUIState(u)
				return fmt.Errorf("vulkan.Renderer.CreateUI: Ui descriptor pool: %d", int(res))

			}
			atlas := uiFontAtlas()
			tex, err := r.uploadTexturePixels(uiAtlasWidth, uiAtlasHeight, atlas)
			if err != nil {

				r.destroyUIState(u)
				return fmt.Errorf("vulkan.Renderer.CreateUI: Ui font atlas: %w", err)

			}
			u.texture = tex
			sets := make([]C.VkDescriptorSet, 1)
			if res := C.gk_vk_allocate_descriptor_sets(r.device, u.pool, u.descriptorLayout, 1, &sets[0]); res != 0 {

				r.destroyUIState(u)
				return fmt.Errorf("vulkan.Renderer.CreateUI: Ui descriptor set: %d", int(res))

			}
			u.set = sets[0]
			C.gk_vk_update_ui_descriptor(r.device, u.set, tex.view, tex.sampler)

			vert := C.CBytes(shadersUIVertex)
			defer C.free(vert)
			frag := C.CBytes(shadersUIFragment)
			defer C.free(frag)
			var layout C.VkPipelineLayout
			var pipeline C.VkPipeline
			res := C.gk_vk_create_ui_pipeline(r.device, r.renderPass, u.descriptorLayout,
				(*C.uint32_t)(vert), C.size_t(len(shadersUIVertex)),
				(*C.uint32_t)(frag), C.size_t(len(shadersUIFragment)),
				&layout, &pipeline)
			if res != 0 {

				r.destroyUIState(u)
				return fmt.Errorf("vulkan.Renderer.CreateUI: Ui pipeline: %d", int(res))

			}
			u.layout = layout
			u.pipeline = pipeline
			size := C.VkDeviceSize(u.capacity * int(unsafe.Sizeof(uiVertex{})))
			if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
				&u.buffer, &u.memory, &u.mapped); res != 0 {

				r.destroyUIState(u)
				return fmt.Errorf("vulkan.Renderer.CreateUI: Ui vertex buffer: %d", int(res))

			}
			r.ui = u
			return nil

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateUI: Ui descriptor layout: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateUI: Unexpected UI vertex size %d", unsafe.Sizeof(uiVertex{}))
	}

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
func (r *Renderer) SetUI(vertices []uiVertex) {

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
	if (u == nil || len(u.vertices) == 0 || r.width <= 0 || r.height <= 0) == false {

		if len(u.vertices) > u.capacity {

			new_cap := u.capacity
			for new_cap < len(u.vertices) {
				new_cap *= 2
			}
			C.vkDeviceWaitIdle(r.device)
			if u.mapped != nil {

				C.vkUnmapMemory(r.device, u.memory)
				u.mapped = nil

			}
			C.gk_vk_destroy_buffer(r.device, u.buffer, u.memory)
			u.buffer, u.memory = nil, nil
			size := C.VkDeviceSize(new_cap * int(unsafe.Sizeof(uiVertex{})))
			if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
				&u.buffer, &u.memory, &u.mapped); res == 0 {
				u.capacity = new_cap
			} else {
				return fmt.Errorf("vulkan.Renderer.UploadUI: Grow ui vertex buffer: %d", int(res))
			}

		}
		if u.mapped != nil {

			dst := unsafe.Slice((*uiVertex)(u.mapped), u.capacity)[:len(u.vertices)]
			inv_w := 2 / float32(r.width)
			inv_h := 2 / float32(r.height)
			for i, v := range u.vertices {

				v.Pos[0] = v.Pos[0]*inv_w - 1
				// Vulkan's framebuffer origin is top-left: y=0 maps to NDC -1.
				v.Pos[1] = v.Pos[1]*inv_h - 1
				dst[i] = v

			}
			u.vertexCount = len(u.vertices)
			return nil

		} else {
			return nil
		}

	} else {
		return nil
	}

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

type Renderer struct {
	is_headless           bool
	offscreenImage        C.VkImage
	offscreenMemory       C.VkDeviceMemory
	offscreenView         C.VkImageView
	readbackBuffer        C.VkBuffer
	readbackMemory        C.VkDeviceMemory
	readbackMapped        unsafe.Pointer
	instance              C.VkInstance
	surface               C.VkSurfaceKHR
	physical              C.VkPhysicalDevice
	device                C.VkDevice
	graphicsQueue         C.VkQueue
	presentQueue          C.VkQueue
	queueFamily           uint32
	swapchain             C.VkSwapchainKHR
	swapFormat            C.VkFormat
	swapExtent            C.VkExtent2D
	images                []C.VkImage
	imageViews            []C.VkImageView
	renderPass            C.VkRenderPass
	scenePass             C.VkRenderPass
	fxPass                C.VkRenderPass
	postPass              C.VkRenderPass
	framebuffers          []C.VkFramebuffer
	commandPool           C.VkCommandPool
	commandBuffers        []C.VkCommandBuffer
	portalCmd             C.VkCommandBuffer
	imageAvailable        C.VkSemaphore
	renderFinished        C.VkSemaphore
	inFlight              C.VkFence
	window                *sdl2Window
	width                 int
	height                int
	depthFormat           C.VkFormat
	depthImage            C.VkImage
	depthMemory           C.VkDeviceMemory
	depthView             C.VkImageView
	descriptorLayout      C.VkDescriptorSetLayout
	pipelineLayout        C.VkPipelineLayout
	overlayLayout         C.VkPipelineLayout
	pipeline              C.VkPipeline
	overlayPipeline       C.VkPipeline
	skinnedPipeline       C.VkPipeline
	skinnedPipelineLayout C.VkPipelineLayout
	boneLayout            C.VkDescriptorSetLayout
	bonePool              C.VkDescriptorPool
	descriptorPool        C.VkDescriptorPool
	extraDescriptorPools  []C.VkDescriptorPool
	uniformBuffer         C.VkBuffer
	uniformMemory         C.VkDeviceMemory
	uniformMapped         unsafe.Pointer
	whiteTexture          *gpuTexture
	meshes                map[renderMeshID]*gpuMesh
	materials             map[renderMaterialID]*gpuMaterial
	textures              map[renderTextureID]*gpuTexture
	draws                 []drawItem
	instances             []*MeshInstance
	skinnedInstances      []*SkinnedInstance
	viewProjection        mathsMat4
	cameraPosition        mathsVec3
	lightDirection        [4]float32
	lightColor            [4]float32
	ambientColor          [4]float32
	fogColor              [4]float32
	fogParams             [4]float32
	skyZenith             [4]float32
	skyHorizon            [4]float32
	skyGround             [4]float32
	levelLights           []gpuLight
	dynamicLights         []DynamicLight
	ui                    *uiState
	fx                    *fxState
	blood                 *bloodState
	sky                   *skyState
	post                  *postState
	portal                *portalState
	shimmerBoxes          []ShimmerPreviewBox
	iceBoxes              []ShimmerPreviewBox
	bites                 [8][4]float32
	shadow                *shadowState
	shadowVPs             [shadowCascadeCount]mathsMat4
	shadowSplits          [4]float32
	shadowBiases          [4]float32
	shadowTexels          [4]float32
	shadowReady           bool
	cameraForward         mathsVec3
	shadowsEnabled        bool
	ssaoEnabled           bool
	bloomEnabled          bool
	fxaaEnabled           bool
	exposure              float32
	bloomStrength         float32
	vignette              float32
	time                  float32
	screenFX              ScreenFX
	nearPlane             float32
	farPlane              float32
}

func New(window *sdl2Window, width, height int) (*Renderer, error) {
	return newRenderer(window, width, height, false)
}

func NewHeadless(width, height int) (*Renderer, error) {
	return newRenderer(nil, width, height, true)
}

func newRenderer(window *sdl2Window, width, height int, is_headless bool) (*Renderer, error) {

	r := &Renderer{
		window: window, width: width, height: height, is_headless: is_headless,
		shadowsEnabled: true, ssaoEnabled: true,
		bloomEnabled: true, fxaaEnabled: true, exposure: 0.9, bloomStrength: 0.5, vignette: 0.5,
		nearPlane: 0.05, farPlane: 250,
	}
	if err := r.createInstance(); err != nil {

		r.Destroy()
		return nil, err

	}
	if is_headless == false {
		if err := r.createSurface(); err != nil {

			r.Destroy()
			return nil, err

		}
	}
	if err := r.pickDevice(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createDevice(); err != nil {

		r.Destroy()
		return nil, err

	}
	r.meshes = make(map[renderMeshID]*gpuMesh)
	r.materials = make(map[renderMaterialID]*gpuMaterial)
	r.textures = make(map[renderTextureID]*gpuTexture)
	if is_headless == true {
		if err := r.createOffscreenTargets(); err != nil {

			r.Destroy()
			return nil, err

		}
	} else {
		if err := r.createSwapchain(); err != nil {

			r.Destroy()
			return nil, err

		}
	}
	if res := C.gk_vk_find_depth_format(r.physical, &r.depthFormat); res != 0 {

		r.Destroy()
		return nil, fmt.Errorf("vulkan.New: Depth format: %d", int(res))

	}
	if err := r.createRenderPass(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createDepth(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createFramebuffers(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createPost(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createCommands(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createSync(); err != nil {

		r.Destroy()
		return nil, err

	}
	if res := C.gk_vk_create_descriptor_layout(r.device, &r.descriptorLayout); res != 0 {

		r.Destroy()
		return nil, fmt.Errorf("vulkan.New: Descriptor layout: %d", int(res))

	}
	if res := C.gk_vk_create_descriptor_layout_bones(r.device, &r.boneLayout); res != 0 {

		r.Destroy()
		return nil, fmt.Errorf("vulkan.New: Bone descriptor layout: %d", int(res))

	}
	if res := C.gk_vk_create_descriptor_pool(r.device, 512, &r.bonePool); res != 0 {

		r.Destroy()
		return nil, fmt.Errorf("vulkan.New: Bone descriptor pool: %d", int(res))

	}
	if err := r.createShadow(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createUniformBuffer(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createWhiteTexture(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createPipeline(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createUI(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createFX(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createBlood(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createSky(); err != nil {

		r.Destroy()
		return nil, err

	}
	if err := r.createPortalPipeline(); err != nil {

		r.Destroy()
		return nil, err

	}
	return r, nil

}

func (r *Renderer) createInstance() error {

	if r.is_headless == true {

		var instance C.VkInstance
		res := C.gk_vk_create_instance(nil, 0, &instance)
		if res == 0 {

			r.instance = instance
			return nil

		} else {

			return fmt.Errorf("vulkan.Renderer.CreateInstance: VkCreateInstance: %d", int(res))

		}

	}
	exts, err := r.window.VulkanExtensions()
	if err == nil {

		c_exts := make([]*C.char, 0, len(exts))
		for _, ext := range exts {
			c_exts = append(c_exts, C.CString(ext))
		}
		defer func() {
			for _, ext := range c_exts {
				C.free(unsafe.Pointer(ext))
			}
		}()
		var ext_array **C.char
		if len(c_exts) > 0 {

			mem := C.malloc(C.size_t(len(c_exts)) * C.size_t(unsafe.Sizeof(uintptr(0))))
			if mem != nil {

				defer C.free(mem)
				ext_array = (**C.char)(mem)
				view := unsafe.Slice(ext_array, len(c_exts))
				copy(view, c_exts)

			} else {
				return fmt.Errorf("vulkan.Renderer.CreateInstance: Allocate extension array")
			}

		}
		var instance C.VkInstance
		res := C.gk_vk_create_instance(ext_array, C.uint32_t(len(c_exts)), &instance)
		if res == 0 {

			r.instance = instance
			return nil

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateInstance: VkCreateInstance: %d", int(res))
		}

	} else {
		return err
	}

}

func (r *Renderer) createSurface() error {

	surface, err := r.window.CreateVulkanSurface(uint64(uintptr(unsafe.Pointer(r.instance))))
	if err == nil {

		r.surface = C.VkSurfaceKHR(surface)
		return nil

	} else {
		return err
	}

}

func (r *Renderer) pickDevice() error {

	var count C.uint32_t
	if res := C.vkEnumeratePhysicalDevices(r.instance, &count, nil); (res != C.VK_SUCCESS || count == 0) == false {

		devices := make([]C.VkPhysicalDevice, int(count))
		if res := C.vkEnumeratePhysicalDevices(r.instance, &count, &devices[0]); res == C.VK_SUCCESS {

			for _, dev := range devices {

				family, ok := r.findQueueFamily(dev)
				if ok == false {
					continue
				}
				r.physical = dev
				r.queueFamily = family
				return nil

			}
			return fmt.Errorf("vulkan.Renderer.PickDevice: No Vulkan device with graphics+present queue")

		} else {
			return fmt.Errorf("vulkan.Renderer.PickDevice: VkEnumeratePhysicalDevices: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.PickDevice: No Vulkan physical devices (result %d)", int(res))
	}

}

func (r *Renderer) findQueueFamily(dev C.VkPhysicalDevice) (uint32, bool) {

	var count C.uint32_t
	C.vkGetPhysicalDeviceQueueFamilyProperties(dev, &count, nil)
	if count != 0 {

		props := make([]C.VkQueueFamilyProperties, int(count))
		C.vkGetPhysicalDeviceQueueFamilyProperties(dev, &count, &props[0])
		for i, prop := range props {

			if prop.queueFlags&C.VK_QUEUE_GRAPHICS_BIT != 0 {

				if r.is_headless == true {
					return uint32(i), true
				} else {

					var supported C.VkBool32
					res := C.vkGetPhysicalDeviceSurfaceSupportKHR(dev, C.uint32_t(i), r.surface, &supported)
					if res == C.VK_SUCCESS && supported != 0 {
						return uint32(i), true
					}

				}

			}

		}
		return 0, false

	} else {
		return 0, false
	}

}

func (r *Renderer) createDevice() error {

	var device C.VkDevice
	var res C.int32_t
	if r.is_headless == true {
		res = C.gk_vk_create_device_headless(r.physical, C.uint32_t(r.queueFamily), &device)
	} else {
		res = C.gk_vk_create_device(r.physical, C.uint32_t(r.queueFamily), &device)
	}
	if res == 0 {

		r.device = device
		C.vkGetDeviceQueue(device, C.uint32_t(r.queueFamily), 0, &r.graphicsQueue)
		r.presentQueue = r.graphicsQueue
		return nil

	} else {

		return fmt.Errorf("vulkan.Renderer.CreateDevice: VkCreateDevice: %d", int(res))

	}

}

func (r *Renderer) createSwapchain() error {

	var swapchain C.VkSwapchainKHR
	var format C.VkFormat
	var extent C.VkExtent2D
	res := C.gk_vk_create_swapchain(r.device, r.physical, r.surface,
		C.uint32_t(r.width), C.uint32_t(r.height), r.swapchain,
		&swapchain, &format, &extent)
	if res == 0 {

		if r.swapchain != nil {
			C.vkDestroySwapchainKHR(r.device, r.swapchain, nil)
		}
		r.swapchain = swapchain
		r.swapFormat = format
		r.swapExtent = extent
		r.width = int(extent.width)
		r.height = int(extent.height)
		var image_count C.uint32_t
		if res := C.vkGetSwapchainImagesKHR(r.device, swapchain, &image_count, nil); res == C.VK_SUCCESS {

			r.images = make([]C.VkImage, int(image_count))
			if res := C.vkGetSwapchainImagesKHR(r.device, swapchain, &image_count, &r.images[0]); res == C.VK_SUCCESS {
				return nil
			} else {
				return fmt.Errorf("vulkan.Renderer.CreateSwapchain: Swapchain images: %d", int(res))
			}

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateSwapchain: Swapchain image count: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateSwapchain: VkCreateSwapchainKHR: %d", int(res))
	}

}

func (r *Renderer) createRenderPass() error {

	hdr_format := C.VkFormat(C.VK_FORMAT_R16G16B16A16_SFLOAT)
	var scene_pass C.VkRenderPass
	if res := C.gk_vk_create_hdr_render_pass(r.device, hdr_format, r.depthFormat, &scene_pass); res == 0 {

		var final_pass C.VkRenderPass
		var final_res C.int32_t
		if r.is_headless == true {
			final_res = C.gk_vk_create_final_render_pass_offscreen(r.device, r.swapFormat, &final_pass)
		} else {
			final_res = C.gk_vk_create_final_render_pass(r.device, r.swapFormat, &final_pass)
		}
		if final_res == 0 {

			var post_pass C.VkRenderPass
			if res := C.gk_vk_create_post_render_pass(r.device, hdr_format, &post_pass); res == 0 {

				var fx_pass C.VkRenderPass
				if res := C.gk_vk_create_scene_fx_render_pass(r.device, hdr_format, &fx_pass); res == 0 {

					r.scenePass = scene_pass
					r.fxPass = fx_pass
					r.renderPass = final_pass
					r.postPass = post_pass
					return nil

				} else {
					return fmt.Errorf("vulkan.Renderer.CreateRenderPass: VkCreateRenderPass(fx): %d", int(res))
				}

			} else {
				return fmt.Errorf("vulkan.Renderer.CreateRenderPass: VkCreateRenderPass(post): %d", int(res))
			}

		} else {
			return fmt.Errorf("vulkan.Renderer.CreateRenderPass: VkCreateRenderPass(final): %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateRenderPass: VkCreateRenderPass(scene): %d", int(res))
	}

}

func (r *Renderer) createDepth() error {

	var image C.VkImage
	var memory C.VkDeviceMemory
	var view C.VkImageView
	if res := C.gk_vk_create_depth(r.device, r.physical, C.uint32_t(r.width), C.uint32_t(r.height), r.depthFormat, &image, &memory, &view); res == 0 {

		r.depthImage = image
		r.depthMemory = memory
		r.depthView = view
		return nil

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateDepth: VkCreateDepth: %d", int(res))
	}

}

func (r *Renderer) createFramebuffers() error {

	if r.is_headless == true {

		r.imageViews = []C.VkImageView{r.offscreenView}
		r.framebuffers = make([]C.VkFramebuffer, 1)
		var fb C.VkFramebuffer
		if res := C.gk_vk_create_framebuffer_color(r.device, r.renderPass, r.offscreenView,
			C.uint32_t(r.width), C.uint32_t(r.height), &fb); res == 0 {

			r.framebuffers[0] = fb
			return nil

		} else {

			return fmt.Errorf("vulkan.Renderer.CreateFramebuffers: Headless framebuffer: %d", int(res))

		}

	}
	views := make([]C.VkImageView, len(r.images))
	for i, image := range r.images {

		var view C.VkImageView
		if res := C.gk_vk_create_image_view(r.device, image, r.swapFormat, &view); res == 0 {
			views[i] = view
		} else {
			return fmt.Errorf("vulkan.Renderer.CreateFramebuffers: VkCreateImageView: %d", int(res))
		}

	}
	r.imageViews = views
	r.framebuffers = make([]C.VkFramebuffer, len(views))
	for i, view := range views {

		var fb C.VkFramebuffer
		if res := C.gk_vk_create_framebuffer_color(r.device, r.renderPass, view, C.uint32_t(r.width), C.uint32_t(r.height), &fb); res == 0 {
			r.framebuffers[i] = fb
		} else {
			return fmt.Errorf("vulkan.Renderer.CreateFramebuffers: VkCreateFramebuffer: %d", int(res))
		}

	}
	return nil

}

func (r *Renderer) createCommands() error {

	pool_info := C.VkCommandPoolCreateInfo{
		sType:            C.VK_STRUCTURE_TYPE_COMMAND_POOL_CREATE_INFO,
		flags:            C.VK_COMMAND_POOL_CREATE_RESET_COMMAND_BUFFER_BIT,
		queueFamilyIndex: C.uint32_t(r.queueFamily),
	}
	var pool C.VkCommandPool
	if res := C.vkCreateCommandPool(r.device, &pool_info, nil, &pool); res == C.VK_SUCCESS {

		r.commandPool = pool
		r.commandBuffers = make([]C.VkCommandBuffer, len(r.framebuffers))
		if res := C.gk_vk_allocate_command_buffers(r.device, pool, C.uint32_t(len(r.commandBuffers)), &r.commandBuffers[0]); res == 0 {
			return nil
		} else {
			return fmt.Errorf("vulkan.Renderer.CreateCommands: VkAllocateCommandBuffers: %d", int(res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateCommands: VkCreateCommandPool: %d", int(res))
	}

}

func (r *Renderer) createSync() error {

	semaphore_info := C.VkSemaphoreCreateInfo{sType: C.VK_STRUCTURE_TYPE_SEMAPHORE_CREATE_INFO}
	if res := C.vkCreateSemaphore(r.device, &semaphore_info, nil, &r.imageAvailable); res != C.VK_SUCCESS {
		return fmt.Errorf("vulkan.Renderer.CreateSync: ImageAvailable semaphore: %d", int(res))
	} else if res := C.vkCreateSemaphore(r.device, &semaphore_info, nil, &r.renderFinished); res != C.VK_SUCCESS {
		return fmt.Errorf("vulkan.Renderer.CreateSync: RenderFinished semaphore: %d", int(res))
	} else {

		fence_info := C.VkFenceCreateInfo{sType: C.VK_STRUCTURE_TYPE_FENCE_CREATE_INFO, flags: C.VK_FENCE_CREATE_SIGNALED_BIT}
		if res := C.vkCreateFence(r.device, &fence_info, nil, &r.inFlight); res == C.VK_SUCCESS {
			return nil
		} else {
			return fmt.Errorf("vulkan.Renderer.CreateSync: in-flight fence: %d", int(res))
		}

	}

}

func (r *Renderer) Resize(width, height int) error {

	if r.is_headless == false && (width <= 0 || height <= 0) == false {

		C.vkDeviceWaitIdle(r.device)
		r.destroyPortalTargets()
		r.destroyFX()
		r.destroyPost()
		r.destroyFramebuffers()
		r.destroyImageView()
		r.destroyHeadless()
		r.destroyDepth()
		if r.swapchain != nil {

			C.vkDestroySwapchainKHR(r.device, r.swapchain, nil)
			r.swapchain = nil

		}
		r.width = width
		r.height = height
		if err := r.createSwapchain(); err == nil {
			if err := r.createDepth(); err == nil {
				if err := r.createFramebuffers(); err == nil {
					if err := r.createPost(); err == nil {
						if err := r.createFX(); err == nil {

							C.vkResetCommandPool(r.device, r.commandPool, 0)
							r.commandBuffers = make([]C.VkCommandBuffer, len(r.framebuffers))
							if res := C.gk_vk_allocate_command_buffers(r.device, r.commandPool, C.uint32_t(len(r.commandBuffers)), &r.commandBuffers[0]); res == 0 {

								if r.portal != nil {
									if res := C.gk_vk_allocate_command_buffers(r.device, r.commandPool, 1, &r.portalCmd); res != 0 {
										return fmt.Errorf("vulkan.Renderer.Resize: Reallocate portal command buffer: %d", int(res))
									}
								}
								return nil

							} else {
								return fmt.Errorf("vulkan.Renderer.Resize: Reallocate command buffers: %d", int(res))
							}

						} else {
							return err
						}
					} else {
						return err
					}
				} else {
					return err
				}
			} else {
				return err
			}
		} else {
			return err
		}

	} else {
		return nil
	}

}

func (r *Renderer) Extent() (int, int) {
	return r.width, r.height
}

func (r *Renderer) Destroy() {

	if r.device != nil {
		C.vkDeviceWaitIdle(r.device)
	}
	if r.device != nil {

		r.destroyScene()
		r.destroyUI()
		r.destroyFX()
		r.destroyBlood()
		r.destroySky()
		r.destroyPortal()
		r.destroyPost()
		r.destroyShadow()
		if r.pipeline != nil {
			C.vkDestroyPipeline(r.device, r.pipeline, nil)
		}
		if r.skinnedPipeline != nil {
			C.vkDestroyPipeline(r.device, r.skinnedPipeline, nil)
		}
		if r.overlayPipeline != nil {
			C.vkDestroyPipeline(r.device, r.overlayPipeline, nil)
		}
		if r.overlayLayout != nil {
			C.vkDestroyPipelineLayout(r.device, r.overlayLayout, nil)
		}
		if r.pipelineLayout != nil {
			C.vkDestroyPipelineLayout(r.device, r.pipelineLayout, nil)
		}
		if r.skinnedPipelineLayout != nil {
			C.vkDestroyPipelineLayout(r.device, r.skinnedPipelineLayout, nil)
		}
		if r.descriptorPool != nil {
			C.vkDestroyDescriptorPool(r.device, r.descriptorPool, nil)
		}
		for _, pool := range r.extraDescriptorPools {

			C.vkDestroyDescriptorPool(r.device, pool, nil)

		}
		r.extraDescriptorPools = nil
		if r.descriptorLayout != nil {
			C.vkDestroyDescriptorSetLayout(r.device, r.descriptorLayout, nil)
		}
		if r.bonePool != nil {
			C.vkDestroyDescriptorPool(r.device, r.bonePool, nil)
		}
		if r.boneLayout != nil {
			C.vkDestroyDescriptorSetLayout(r.device, r.boneLayout, nil)
		}
		if r.uniformBuffer != nil || r.uniformMemory != nil {
			C.gk_vk_destroy_buffer(r.device, r.uniformBuffer, r.uniformMemory)
		}
		if r.inFlight != nil {
			C.vkDestroyFence(r.device, r.inFlight, nil)
		}
		if r.renderFinished != nil {
			C.vkDestroySemaphore(r.device, r.renderFinished, nil)
		}
		if r.imageAvailable != nil {
			C.vkDestroySemaphore(r.device, r.imageAvailable, nil)
		}
		if r.commandPool != nil {
			C.vkDestroyCommandPool(r.device, r.commandPool, nil)
		}
		r.destroyFramebuffers()
		r.destroyImageView()
		r.destroyHeadless()
		r.destroyDepth()
		if r.renderPass != nil {
			C.vkDestroyRenderPass(r.device, r.renderPass, nil)
		}
		if r.scenePass != nil {
			C.vkDestroyRenderPass(r.device, r.scenePass, nil)
		}
		if r.postPass != nil {
			C.vkDestroyRenderPass(r.device, r.postPass, nil)
		}
		if r.fxPass != nil {
			C.vkDestroyRenderPass(r.device, r.fxPass, nil)
		}
		if r.swapchain != nil {
			C.vkDestroySwapchainKHR(r.device, r.swapchain, nil)
		}
		C.vkDestroyDevice(r.device, nil)

	}
	if r.surface != nil {
		C.vkDestroySurfaceKHR(r.instance, r.surface, nil)
	}
	if r.instance != nil {
		C.vkDestroyInstance(r.instance, nil)
	}
	*r = Renderer{}

}

func (r *Renderer) destroyFramebuffers() {

	for _, fb := range r.framebuffers {
		if fb != nil {
			C.vkDestroyFramebuffer(r.device, fb, nil)
		}
	}
	r.framebuffers = nil

}

func (r *Renderer) destroyImageView() {

	for _, view := range r.imageViews {
		if view != nil {
			C.vkDestroyImageView(r.device, view, nil)
		}
	}
	r.imageViews = nil

}

func (r *Renderer) destroyDepth() {

	if r.depthView != nil {

		C.vkDestroyImageView(r.device, r.depthView, nil)
		r.depthView = nil

	}
	if r.depthImage != nil {

		C.vkDestroyImage(r.device, r.depthImage, nil)
		r.depthImage = nil

	}
	if r.depthMemory != nil {

		C.vkFreeMemory(r.device, r.depthMemory, nil)
		r.depthMemory = nil

	}

}

func (r *Renderer) createOffscreenTargets() error {

	format := C.VkFormat(C.VK_FORMAT_B8G8R8A8_SRGB)
	r.swapFormat = format
	r.swapExtent = C.VkExtent2D{width: C.uint32_t(r.width), height: C.uint32_t(r.height)}
	var image C.VkImage
	var memory C.VkDeviceMemory
	var view C.VkImageView
	res := C.gk_vk_create_offscreen_image(r.device, r.physical, C.uint32_t(r.width), C.uint32_t(r.height),
		format, &image, &memory, &view)
	if res == 0 {

		r.offscreenImage = image
		r.offscreenMemory = memory
		r.offscreenView = view
		r.images = []C.VkImage{image}
		size := C.VkDeviceSize(r.width * r.height * 4)
		if buf_res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_TRANSFER_DST_BIT,
			&r.readbackBuffer, &r.readbackMemory, &r.readbackMapped); buf_res == 0 {
			return nil
		} else {
			return fmt.Errorf("vulkan.Renderer.CreateOffscreen: Readback buffer: %d", int(buf_res))
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.CreateOffscreen: %d", int(res))
	}

}

func (r *Renderer) destroyHeadless() {

	if r.readbackMapped != nil && r.device != nil && r.readbackMemory != nil {

		C.gk_vk_unmap(r.device, r.readbackMemory)
		r.readbackMapped = nil

	}
	if r.device != nil && (r.readbackBuffer != nil || r.readbackMemory != nil) {

		C.gk_vk_destroy_buffer(r.device, r.readbackBuffer, r.readbackMemory)
		r.readbackBuffer, r.readbackMemory = nil, nil

	}
	if r.device != nil && r.offscreenImage != nil {

		C.vkDestroyImage(r.device, r.offscreenImage, nil)
		r.offscreenImage = nil

	}
	if r.device != nil && r.offscreenMemory != nil {

		C.vkFreeMemory(r.device, r.offscreenMemory, nil)
		r.offscreenMemory = nil

	}

}

func (r *Renderer) headlessFrame() error {

	if err := r.preparePortalResources(); err == nil {

		if err := r.uploadUI(); err == nil {

			if err := r.uploadFX(); err == nil {

				if err := r.uploadBlood(); err == nil {

					r.time += 0.016
					if r.time > 10000 {
						r.time -= 10000
					}
					r.computeShadowMatrix()
					r.updateUniforms()
					portal_err := error(nil)
					if r.portal != nil && len(r.portal.frame.Views) > 0 && r.portalCmd != nil {

						pcmd := r.portalCmd
						for slot := range r.portal.frame.Views {

							C.vkResetCommandBuffer(pcmd, 0)
							if res := C.gk_vk_begin_command_buffer(pcmd); res != 0 {

								portal_err = fmt.Errorf("vulkan.Renderer.HeadlessFrame: Begin portal command buffer: %d", int(res))
								break

							}
							r.drawPortalView(pcmd, slot)
							if res := C.gk_vk_cmd_finish(pcmd); res != 0 {

								portal_err = fmt.Errorf("vulkan.Renderer.HeadlessFrame: End portal command buffer: %d", int(res))
								break

							}
							if res := C.gk_vk_submit_and_wait(r.device, r.graphicsQueue, pcmd); res != 0 {

								portal_err = fmt.Errorf("vulkan.Renderer.HeadlessFrame: Submit portal view %d: %d", slot, int(res))
								break

							}

						}

					}
					if portal_err == nil {

						cmd := r.commandBuffers[0]
						C.vkResetCommandBuffer(cmd, 0)
						if res := C.gk_vk_begin_command_buffer(cmd); res == 0 {

							r.drawShadowPass(cmd)
							r.drawScenePass(cmd)
							r.drawFXPass(cmd)
							r.drawPost(cmd, 0)
							C.gk_vk_cmd_copy_image_to_buffer(cmd, r.offscreenImage, r.readbackBuffer, C.uint32_t(r.width), C.uint32_t(r.height))
							if finish_res := C.gk_vk_cmd_finish(cmd); finish_res == 0 {

								if submit_res := C.gk_vk_submit_and_wait(r.device, r.graphicsQueue, cmd); submit_res == 0 {
									return nil
								} else {
									return fmt.Errorf("vulkan.Renderer.HeadlessFrame: Submit frame: %d", int(submit_res))
								}

							} else {
								return fmt.Errorf("vulkan.Renderer.HeadlessFrame: End frame: %d", int(finish_res))
							}

						} else {
							return fmt.Errorf("vulkan.Renderer.HeadlessFrame: Begin command buffer: %d", int(res))
						}

					} else {
						return portal_err
					}

				} else {
					return err
				}

			} else {
				return err
			}

		} else {
			return err
		}

	} else {
		return err
	}

}

// SavePNG writes the last headless frame to path as an RGBA PNG.
func (r *Renderer) SavePNG(path string) error {

	if r != nil && r.is_headless == true && r.readbackMapped != nil {

		raw := unsafe.Slice((*byte)(r.readbackMapped), r.width*r.height*4)
		img := image.NewNRGBA(image.Rect(0, 0, r.width, r.height))
		for y := 0; y < r.height; y++ {

			src_row := y * r.width * 4
			dst_row := y * img.Stride
			for x := 0; x < r.width; x++ {

				si := src_row + x*4
				di := dst_row + x*4
				img.Pix[di+0] = raw[si+2]
				img.Pix[di+1] = raw[si+1]
				img.Pix[di+2] = raw[si+0]
				img.Pix[di+3] = 255

			}

		}
		dir := filepath.Dir(path)
		if dir != "." {

			if err := os.MkdirAll(dir, 0o755); err != nil {

				return err

			}

		}
		f, err := os.Create(path)
		if err == nil {

			defer f.Close()
			return png.Encode(f, img)

		} else {
			return err
		}

	} else {
		return fmt.Errorf("vulkan.Renderer.SavePNG: Headless frame not available")
	}

}

// SetShimmerPreviewBoxes replaces the world-space boxes drawn with the portal
// shimmer pipeline. The slice is copied.
func (r *Renderer) SetShimmerPreviewBoxes(boxes []ShimmerPreviewBox) {

	if r == nil {
		return
	}
	r.shimmerBoxes = append(r.shimmerBoxes[:0], boxes...)

}

func (r *Renderer) SetHazardEffects(ice []ShimmerPreviewBox, bites [8][4]float32) {

	r.iceBoxes = append(r.iceBoxes[:0], ice...)
	r.bites = bites

}

func (r *Renderer) drawShimmerPreviewBoxes(cmd C.VkCommandBuffer, view_projection mathsMat4, width, height int, clip_plane [4]float32, boxes []ShimmerPreviewBox) {

	p := r.portal
	if p == nil || p.previewPipe == nil || len(boxes) == 0 || width <= 0 || height <= 0 {
		return
	}
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.previewPipe)
	for _, box := range boxes {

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
				ClipPlane:      clip_plane,
			}
			if box.Ice == true {
				push.Viewport[2] = -1 - box.Cracks
			}
			C.vkCmdPushConstants(cmd, p.previewLayout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)

		}

	}

}
