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

type bloomTarget struct {
	image   C.VkImage
	memory  C.VkDeviceMemory
	view    C.VkImageView
	sampler C.VkSampler
	fb      C.VkFramebuffer
	w, h    int
}

type postState struct {
	width, height int

	sceneImage  C.VkImage
	sceneMemory C.VkDeviceMemory
	sceneView   C.VkImageView
	sceneSample C.VkSampler
	sceneFB     C.VkFramebuffer

	// bloomDown holds half, quarter, eighth and sixteenth resolution bright
	// mips; bloomUp holds the accumulated upsample chain (eighth, quarter, half).
	bloomDown [4]bloomTarget
	bloomUp   [3]bloomTarget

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
	downSets         [3]C.VkDescriptorSet
	upSets           [3]C.VkDescriptorSet
	compositeSet     C.VkDescriptorSet
	ssaoSet          C.VkDescriptorSet
	ssaoBlurSet      C.VkDescriptorSet

	brightPipe      C.VkPipeline
	brightLayout    C.VkPipelineLayout
	downPipe        C.VkPipeline
	downLayout      C.VkPipelineLayout
	upPipe          C.VkPipeline
	upLayout        C.VkPipelineLayout
	compositePipe   C.VkPipeline
	compositeLayout C.VkPipelineLayout
	ssaoPipe        C.VkPipeline
	ssaoLayout      C.VkPipelineLayout
	ssaoBlurPipe    C.VkPipeline
	ssaoBlurLayout  C.VkPipelineLayout
}

// ScreenFX carries gameplay-driven post effects: damage vignette, low-health
// desaturation, death fade, respawn flash, and the Garg impact shockwave.
type ScreenFX struct {
	Damage        float32
	LowHealth     float32
	Fade          float32
	Flash         float32
	ShockStrength float32
	ShockCenter   [2]float32
	ShockRadius   float32
}

func (r *Renderer) SetScreenFX(fx ScreenFX) {
	if r == nil {
		return
	}
	clamp01 := func(v float32) float32 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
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
	bloomW := p.bloomDown[0].w
	bloomH := p.bloomDown[0].h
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
	for i := range p.bloomDown {
		t := &p.bloomDown[i]
		if t.image, t.memory, t.view, t.sampler, err = makeTarget(t.w, t.h); err != nil {
			r.destroyPostState(p)
			return err
		}
		if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, t.view, C.uint32_t(t.w), C.uint32_t(t.h), &t.fb); res != 0 {
			r.destroyPostState(p)
			return fmt.Errorf("bloom down framebuffer %d: %d", i, int(res))
		}
	}
	for i := range p.bloomUp {
		t := &p.bloomUp[i]
		if t.image, t.memory, t.view, t.sampler, err = makeTarget(t.w, t.h); err != nil {
			r.destroyPostState(p)
			return err
		}
		if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, t.view, C.uint32_t(t.w), C.uint32_t(t.h), &t.fb); res != 0 {
			r.destroyPostState(p)
			return fmt.Errorf("bloom up framebuffer %d: %d", i, int(res))
		}
	}
	if p.ssaoImage, p.ssaoMemory, p.ssaoView, p.ssaoSample, err = makeTarget(bloomW, bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoView, C.uint32_t(bloomW), C.uint32_t(bloomH), &p.ssaoFB); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("ssao framebuffer: %d", int(res))
	}
	if p.ssaoBlurImage, p.ssaoBlurMemory, p.ssaoBlurView, p.ssaoBlurSample, err = makeTarget(bloomW, bloomH); err != nil {
		r.destroyPostState(p)
		return err
	}
	if res := C.gk_vk_create_framebuffer_color(r.device, r.postPass, p.ssaoBlurView, C.uint32_t(bloomW), C.uint32_t(bloomH), &p.ssaoBlurFB); res != 0 {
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
	const postSetCount = 12
	if res := C.gk_vk_create_descriptor_pool(r.device, postSetCount, &p.pool); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("post descriptor pool: %d", int(res))
	}
	sets := make([]C.VkDescriptorSet, postSetCount)
	if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, p.descriptorLayout, postSetCount, &sets[0]); res != 0 {
		r.destroyPostState(p)
		return fmt.Errorf("post descriptor sets: %d", int(res))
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
	if p.downLayout, p.downPipe, err = makePipe(r.postPass, shaders.BloomDownFragment, 0); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.upLayout, p.upPipe, err = makePipe(r.postPass, shaders.BloomUpFragment, 0); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.compositeLayout, p.compositePipe, err = makePipe(r.renderPass, shaders.CompositeFragment, 64); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.ssaoLayout, p.ssaoPipe, err = makePipe(r.postPass, shaders.SSAOFragment, 128); err != nil {
		r.destroyPostState(p)
		return err
	}
	if p.ssaoBlurLayout, p.ssaoBlurPipe, err = makePipe(r.postPass, shaders.SSAOBlurFragment, 16); err != nil {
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
	destroyFB := func(fb *C.VkFramebuffer) {
		if *fb != nil {
			C.vkDestroyFramebuffer(r.device, *fb, nil)
			*fb = nil
		}
	}
	destroyFB(&p.sceneFB)
	destroyFB(&p.ssaoFB)
	destroyFB(&p.ssaoBlurFB)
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
		destroyFB(&p.bloomDown[i].fb)
		targets = append(targets, target{&p.bloomDown[i].image, &p.bloomDown[i].memory, &p.bloomDown[i].view, &p.bloomDown[i].sampler})
	}
	for i := range p.bloomUp {
		destroyFB(&p.bloomUp[i].fb)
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
	destroyPipe(&p.downPipe, &p.downLayout)
	destroyPipe(&p.upPipe, &p.upLayout)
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
	r.drawBlood(cmd)
	if r.overlayPipeline != nil {
		C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, r.overlayPipeline)
		for _, inst := range r.instances {
			if inst == nil || !inst.overlay {
				continue
			}
			for _, draw := range inst.draws {
				r.drawWithLayout(cmd, draw, r.overlayLayout)
			}
		}
	}
	C.gk_vk_cmd_end_pass(cmd)
}

func (r *Renderer) drawPost(cmd C.VkCommandBuffer, imageIndex int) {
	p := r.post
	if p == nil || imageIndex < 0 || imageIndex >= len(r.framebuffers) {
		return
	}
	bloomExtent := func(w, h int) C.VkExtent2D {
		return C.VkExtent2D{width: C.uint32_t(w), height: C.uint32_t(h)}
	}
	// SSAO: reconstruct depth-based ambient occlusion at half resolution.
	if r.ssaoEnabled && p.ssaoPipe != nil {
		if invVP, ok := r.viewProjection.Inverse(); ok {
			aoExtent := bloomExtent(p.bloomDown[0].w, p.bloomDown[0].h)
			C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoFB, aoExtent, 1, 1, 1, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoPipe)
			ssaoSet := p.ssaoSet
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoLayout, 0, 1, &ssaoSet, 0, nil)
			matrices := [2]maths.Mat4{invVP, r.viewProjection}
			C.vkCmdPushConstants(cmd, p.ssaoLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 128, unsafe.Pointer(&matrices[0]))
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)
			if p.ssaoBlurPipe != nil {
				C.gk_vk_cmd_begin_pass(cmd, r.postPass, p.ssaoBlurFB, aoExtent, 1, 1, 1, 1, 0)
				C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurPipe)
				blurSet := p.ssaoBlurSet
				C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.ssaoBlurLayout, 0, 1, &blurSet, 0, nil)
				nearFar := [4]float32{0.05, 250, 0, 0}
				C.vkCmdPushConstants(cmd, p.ssaoBlurLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 16, unsafe.Pointer(&nearFar[0]))
				C.vkCmdDraw(cmd, 3, 1, 0, 0)
				C.gk_vk_cmd_end_pass(cmd)
			}
		}
	}
	if r.bloomEnabled {
		drawPostPass := func(fb C.VkFramebuffer, w, h int, pipe C.VkPipeline, layout C.VkPipelineLayout, set C.VkDescriptorSet, push unsafe.Pointer, pushSize C.uint32_t) {
			C.gk_vk_cmd_begin_pass(cmd, r.postPass, fb, bloomExtent(w, h), 0, 0, 0, 1, 0)
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, pipe)
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, layout, 0, 1, &set, 0, nil)
			if pushSize > 0 {
				C.vkCmdPushConstants(cmd, layout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, pushSize, push)
			}
			C.vkCmdDraw(cmd, 3, 1, 0, 0)
			C.gk_vk_cmd_end_pass(cmd)
		}
		// Bright extraction into the half-resolution base mip.
		t0 := p.bloomDown[0]
		drawPostPass(t0.fb, t0.w, t0.h, p.brightPipe, p.brightLayout, p.brightSet, nil, 0)
		// Progressive downsample chain.
		for i := 1; i < 4; i++ {
			t := p.bloomDown[i]
			drawPostPass(t.fb, t.w, t.h, p.downPipe, p.downLayout, p.downSets[i-1], nil, 0)
		}
		// Progressive upsample accumulating every mip.
		for i := 0; i < 3; i++ {
			t := p.bloomUp[i]
			drawPostPass(t.fb, t.w, t.h, p.upPipe, p.upLayout, p.upSets[i], nil, 0)
		}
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
		aoStrength = 0.9
	}
	sfx := r.screenFX
	params := [16]float32{
		r.exposure, bloomStrength, fxaa, r.vignette,
		aoStrength, 0.012, r.time, sfx.Damage,
		sfx.LowHealth, sfx.Fade, sfx.Flash, sfx.ShockStrength,
		sfx.ShockCenter[0], sfx.ShockCenter[1], sfx.ShockRadius, 0,
	}
	C.vkCmdPushConstants(cmd, p.compositeLayout, C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT), 0, 64, unsafe.Pointer(&params[0]))
	C.vkCmdDraw(cmd, 3, 1, 0, 0)
	r.drawUI(cmd)
	C.gk_vk_cmd_end_pass(cmd)
}
