package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"

	maths "gokeen/engine/mathematics"
	"gokeen/shaders"
)

type postState struct {
	width, height  int
	bloomW, bloomH int

	sceneImage  C.VkImage
	sceneMemory C.VkDeviceMemory
	sceneView   C.VkImageView
	sceneSample C.VkSampler
	sceneFB     C.VkFramebuffer

	bloomAImage  C.VkImage
	bloomAMemory C.VkDeviceMemory
	bloomAView   C.VkImageView
	bloomASample C.VkSampler
	bloomAFB     C.VkFramebuffer

	bloomBImage  C.VkImage
	bloomBMemory C.VkDeviceMemory
	bloomBView   C.VkImageView
	bloomBSample C.VkSampler
	bloomBFB     C.VkFramebuffer

	depthSampler   C.VkSampler
	ssaoImage      C.VkImage
	ssaoMemory     C.VkDeviceMemory
	ssaoView       C.VkImageView
	ssaoSample     C.VkSampler
	ssaoFB         C.VkFramebuffer
	ssaoBlurImage  C.VkImage
	ssaoBlurMemory C.VkDeviceMemory
	ssaoBlurView   C.VkImageView
	ssaoBlurSample C.VkSampler
	ssaoBlurFB     C.VkFramebuffer

	descriptorLayout C.VkDescriptorSetLayout
	pool             C.VkDescriptorPool
	brightSet        C.VkDescriptorSet
	blurHSet         C.VkDescriptorSet
	blurVSet         C.VkDescriptorSet
	compositeSet     C.VkDescriptorSet
	ssaoSet          C.VkDescriptorSet
	ssaoBlurSet      C.VkDescriptorSet

	brightPipe      C.VkPipeline
	brightLayout    C.VkPipelineLayout
	blurPipe        C.VkPipeline
	blurLayout      C.VkPipelineLayout
	compositePipe   C.VkPipeline
	compositeLayout C.VkPipelineLayout
	ssaoPipe        C.VkPipeline
	ssaoLayout      C.VkPipelineLayout
	ssaoBlurPipe    C.VkPipeline
	ssaoBlurLayout  C.VkPipelineLayout
}

func (r *Renderer) createPost() error {
	p := &postState{width: r.width, height: r.height}
	p.bloomW = r.width / 2
	p.bloomH = r.height / 2
	if p.bloomW < 1 {
		p.bloomW = 1
	}
	if p.bloomH < 1 {
		p.bloomH = 1
	}
	hdr := C.VkFormat(C.VK_FORMAT_R16G16B16A16_SFLOAT)
	makeTarget := func(w, h int) (C.VkImage, C.VkDeviceMemory, C.VkImageView, C.VkSampler, error) {
		var img C.VkImage
		var mem C.VkDeviceMemory
		var view C.VkImageView
		var sampler C.VkSampler
		if res := C.gk_vk_create_target(r.device, r.physical, C.uint32_t(w), C.uint32_t(h), hdr, &img, &mem, &view, &sampler); res != 0 {
			return nil, nil, nil, nil, fmt.Errorf("offscreen target %dx%d: %d", w, h, int(res))
		}
		return img, mem, view, sampler, nil
	}
	var err error
	if p.sceneImage, p.sceneMemory, p.sceneView, p.sceneSample, err = makeTarget(r.width, r.height); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer(r.device, r.scenePass, p.sceneView, r.depthView, C.uint32_t(r.width), C.uint32_t(r.height), &p.sceneFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("scene framebuffer: %d", int(res))
	}
	if p.bloomAImage, p.bloomAMemory, p.bloomAView, p.bloomASample, err = makeTarget(p.bloomW, p.bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.bloomBImage, p.bloomBMemory, p.bloomBView, p.bloomBSample, err = makeTarget(p.bloomW, p.bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.bloomAView, C.uint32_t(p.bloomW), C.uint32_t(p.bloomH), &p.bloomAFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("bloom A framebuffer: %d", int(res))
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.bloomBView, C.uint32_t(p.bloomW), C.uint32_t(p.bloomH), &p.bloomBFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("bloom B framebuffer: %d", int(res))
	}
	if p.ssaoImage, p.ssaoMemory, p.ssaoView, p.ssaoSample, err = makeTarget(p.bloomW, p.bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoView, C.uint32_t(p.bloomW), C.uint32_t(p.bloomH), &p.ssaoFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("ssao framebuffer: %d", int(res))
	}
	if p.ssaoBlurImage, p.ssaoBlurMemory, p.ssaoBlurView, p.ssaoBlurSample, err = makeTarget(p.bloomW, p.bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoBlurView, C.uint32_t(p.bloomW), C.uint32_t(p.bloomH), &p.ssaoBlurFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("ssao blur framebuffer: %d", int(res))
	}
	if res := C.gk_vk_create_depth_sampler(r.device, &p.depthSampler); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("depth sampler: %d", int(res))
	}

	if res := C.gk_vk_create_post_descriptor_layout(r.device, &p.descriptorLayout); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("post descriptor layout: %d", int(res))
	}
	if res := C.gk_vk_create_descriptor_pool(r.device, 6, &p.pool); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("post descriptor pool: %d", int(res))
	}
	sets := make([]C.VkDescriptorSet, 6)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, p.descriptorLayout, 6, &sets[0]); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("post descriptor sets: %d", int(res))
	}
	p.brightSet, p.blurHSet, p.blurVSet, p.compositeSet, p.ssaoSet, p.ssaoBlurSet = sets[0], sets[1], sets[2], sets[3], sets[4], sets[5]
	C.gk_vk_update_post_descriptor(r.device, p.brightSet, p.sceneView, p.sceneSample, p.sceneView, p.sceneSample, p.sceneView, p.sceneSample)
	C.gk_vk_update_post_descriptor(r.device, p.blurHSet, p.bloomAView, p.bloomASample, p.bloomAView, p.bloomASample, p.bloomAView, p.bloomASample)
	C.gk_vk_update_post_descriptor(r.device, p.blurVSet, p.bloomBView, p.bloomBSample, p.bloomBView, p.bloomBSample, p.bloomBView, p.bloomBSample)
	C.gk_vk_update_post_descriptor(r.device, p.compositeSet, p.sceneView, p.sceneSample, p.bloomAView, p.bloomASample, p.ssaoBlurView, p.ssaoBlurSample)
	C.gk_vk_update_post_descriptor(r.device, p.ssaoSet, r.depthView, p.depthSampler, r.depthView, p.depthSampler, r.depthView, p.depthSampler)
	C.gk_vk_update_post_descriptor(r.device, p.ssaoBlurSet, p.ssaoView, p.ssaoSample, p.ssaoView, p.ssaoSample, p.ssaoView, p.ssaoSample)

	vert := C.CBytes(shaders.PostVertex)
	defer C.free(vert)
	makePipe := func(pass C.VkRenderPass, frag []byte, push uint32) (C.VkPipelineLayout, C.VkPipeline, error) {
		fragBytes := C.CBytes(frag)
		defer C.free(fragBytes)
		var layout C.VkPipelineLayout
		var pipeline C.VkPipeline
		res := C.gk_vk_create_post_pipeline(r.device, pass, p.descriptorLayout,
			(*C.uint32_t)(vert), C.size_t(len(shaders.PostVertex)),
			(*C.uint32_t)(fragBytes), C.size_t(len(frag)),
			C.uint32_t(push), &layout, &pipeline)
		if res != 0 {
			return nil, nil, fmt.Errorf("post pipeline: %d", int(res))
		}
		return layout, pipeline, nil
	}
	if p.brightLayout, p.brightPipe, err = makePipe(r.postPass, shaders.BrightFragment, 0); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.blurLayout, p.blurPipe, err = makePipe(r.postPass, shaders.BlurFragment, 16); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.compositeLayout, p.compositePipe, err = makePipe(r.renderPass, shaders.CompositeFragment, 32); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.ssaoLayout, p.ssaoPipe, err = makePipe(r.postPass, shaders.SSAOFragment, 128); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.ssaoBlurLayout, p.ssaoBlurPipe, err = makePipe(r.postPass, shaders.SSAOBlurFragment, 0); err != nil {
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
	for _, fb := range []*C.VkFramebuffer{&p.sceneFB, &p.bloomAFB, &p.bloomBFB, &p.ssaoFB, &p.ssaoBlurFB} {
		if *fb != nil {
			C.vkDestroyFramebuffer(r.device, *fb, nil)
			*fb = nil
		}
	}
	type target struct {
		img  *C.VkImage
		mem  *C.VkDeviceMemory
		view *C.VkImageView
		samp *C.VkSampler
	}
	for _, t := range []target{
		{&p.sceneImage, &p.sceneMemory, &p.sceneView, &p.sceneSample},
		{&p.bloomAImage, &p.bloomAMemory, &p.bloomAView, &p.bloomASample},
		{&p.bloomBImage, &p.bloomBMemory, &p.bloomBView, &p.bloomBSample},
		{&p.ssaoImage, &p.ssaoMemory, &p.ssaoView, &p.ssaoSample},
		{&p.ssaoBlurImage, &p.ssaoBlurMemory, &p.ssaoBlurView, &p.ssaoBlurSample},
	} {
		if *t.img != nil || *t.mem != nil || *t.view != nil || *t.samp != nil {
			C.gk_vk_destroy_target(r.device, *t.img, *t.mem, *t.view, *t.samp)
			*t.img, *t.mem, *t.view, *t.samp = nil, nil, nil, nil
		}
	}
	if p.depthSampler != nil {
		C.vkDestroySampler(r.device, p.depthSampler, nil)
		p.depthSampler = nil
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
	destroyPipe(&p.brightPipe, &p.brightLayout)
	destroyPipe(&p.blurPipe, &p.blurLayout)
	destroyPipe(&p.compositePipe, &p.compositeLayout)
	destroyPipe(&p.ssaoPipe, &p.ssaoLayout)
	destroyPipe(&p.ssaoBlurPipe, &p.ssaoBlurLayout)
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
func (r *Renderer) SetPostSettings(exposure float32, bloom, fxaa bool) {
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
	r.bloomEnabled = bloom
	r.fxaaEnabled = fxaa
}

// SetSSAOEnabled toggles the screen-space ambient occlusion pass.
func (r *Renderer) SetSSAOEnabled(enabled bool) {
	if r != nil {
		r.ssaoEnabled = enabled
	}
}

func (r *Renderer) drawScenePass(cmd C.VkCommandBuffer) {
	p := r.post
	if p == nil || p.sceneFB == nil {
		return
	}
	C.gk_vk_cmd_begin_frame(cmd, r.scenePass, p.sceneFB, r.swapExtent, C.float(0.02), C.float(0.02), C.float(0.04), C.float(1))
	r.drawSky(cmd)
	if r.pipeline != nil && (len(r.draws) > 0 || len(r.instances) > 0 || len(r.skinnedInstances) > 0) {
		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.pipeline)
		for _, draw := range r.draws {
			r.draw(cmd, draw)
		}
		for _, inst := range r.instances {
			if inst == nil {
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
			if inst == nil {
				continue
			}
			r.drawSkinned(cmd, inst)
		}
	}
	r.drawFX(cmd)
	r.drawBlood(cmd)
	C.gk_vk_cmd_end_pass(cmd)
}

func (r *Renderer) drawPost(cmd C.VkCommandBuffer, imageIndex int) {
	p := r.post
	if p == nil || imageIndex < 0 || imageIndex >= len(r.framebuffers) {
		return
	}
	bloomExtent := C.VkExtent2D{width: C.uint32_t(p.bloomW), height: C.uint32_t(p.bloomH)}
	// SSAO: reconstruct depth-based ambient occlusion at half resolution.
	if r.ssaoEnabled && p.ssaoPipe != nil {
		if invVP, ok := r.viewProjection.Inverse(); ok {
			C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoFB, bloomExtent, 1, 1, 1, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoPipe)
			ssaoSet := p.ssaoSet
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoLayout, 0, 1, &ssaoSet, 0, nil)
			matrices := [2]maths.Mat4{invVP, r.viewProjection}
			C.vkCmdPushConstants(cmd, p.ssaoLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 128, unsafe.Pointer(&matrices[0]))
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)
			// Small 3x3 Gaussian blur to remove sample rotation noise.
			if p.ssaoBlurPipe != nil {
				C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoBlurFB, bloomExtent, 1, 1, 1, 1, 0)
				C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurPipe)
				blurSet := p.ssaoBlurSet
				C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurLayout, 0, 1, &blurSet, 0, nil)
				C.vkCmdDraw(cmd, 3, 1, 0, 0)
				C.gk_vk_cmd_end_pass(cmd)
			}
		}
	}
	if r.bloomEnabled {
		// Bright extraction: scene -> bloom A.
		C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.bloomAFB, bloomExtent, 0, 0, 0, 1, 0)
		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.brightPipe)
		set := p.brightSet
		C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.brightLayout, 0, 1, &set, 0, nil)
		C.vkCmdDraw(cmd, 3, 1, 0, 0)
		C.gk_vk_cmd_end_pass(cmd)

		blurPass := func(fb C.VkFramebuffer, layout C.VkPipelineLayout, set C.VkDescriptorSet, dir [4]float32) {
			C.gk_vk_cmd_begin_pass(cmd, r.postPass, fb, bloomExtent, 0, 0, 0, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.blurPipe)
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, layout, 0, 1, &set, 0, nil)
			C.vkCmdPushConstants(cmd, layout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 16, unsafe.Pointer(&dir[0]))
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)
		}
		blurPass(p.bloomBFB, p.blurLayout, p.blurHSet, [4]float32{1 / float32(p.bloomW), 0, 0, 0})
		blurPass(p.bloomAFB, p.blurLayout, p.blurVSet, [4]float32{0, 1 / float32(p.bloomH), 0, 0})
	}

	// Final composite to the swapchain, followed by UI overlay.
	C.gk_vk_cmd_begin_pass(cmd, r.renderPass, r.framebuffers[imageIndex], r.swapExtent, 0, 0, 0, 1, 0)
	C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.compositePipe)
	set := p.compositeSet
	C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.compositeLayout, 0, 1, &set, 0, nil)
	bloomStrength := r.bloomStrength
	if !r.bloomEnabled {
		bloomStrength = 0
	}
	fxaa := float32(0)
	if r.fxaaEnabled {
		fxaa = 1
	}
	aoStrength := float32(0)
	if r.ssaoEnabled {
		aoStrength = 0.85
	}
	params := [8]float32{r.exposure, bloomStrength, fxaa, r.vignette, aoStrength, 0, 0, 0}
	C.vkCmdPushConstants(cmd, p.compositeLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 32, unsafe.Pointer(&params[0]))
	C.vkCmdDraw(cmd, 3, 1, 0, 0)
	r.drawUI(cmd)
	C.gk_vk_cmd_end_pass(cmd)
}
