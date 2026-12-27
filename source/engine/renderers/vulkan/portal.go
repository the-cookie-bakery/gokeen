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
	"gokeen/engine/mathematics"
	"gokeen/shaders"
)

const maxPortalViews = 12

// PortalSurfaceSpec is one portal opening drawn in a view. ViewIndex >= 0
// samples that rendered destination view; -1 draws the shimmer fallback.
type PortalSurfaceSpec struct {
	Model     maths.Mat4
	Tint      [4]float32
	ViewIndex int
}

// PortalViewSpec is one virtual destination camera and the portal surfaces
// visible from it. Views are supplied children-first so nested views can be
// sampled in the same frame.
type PortalViewSpec struct {
	ViewProjection maths.Mat4
	CameraPosition maths.Vec3
	Near, Far      float32
	// ClipPlane keeps geometry in front of the destination gateway.
	ClipPlane [4]float32
	Surfaces  []PortalSurfaceSpec
}

// PortalFrame describes the main view's portal surfaces and all recursive
// destination views for the current frame.
type PortalFrame struct {
	Main  []PortalSurfaceSpec
	Views []PortalViewSpec
}

// PortalViewFX carries view-dependent FX geometry for a destination view.
type PortalViewFX struct {
	Additive []fx.Vertex
	Alpha    []fx.Vertex
	Blood    []fx.BloodVertex
}

type portalTarget struct {
	w, h      int
	image     C.VkImage
	memory    C.VkDeviceMemory
	view      C.VkImageView
	sampler   C.VkSampler
	depthImg  C.VkImage
	depthMem  C.VkDeviceMemory
	depthView C.VkImageView
	fb        C.VkFramebuffer
	fxFB      C.VkFramebuffer
	ubo       C.VkBuffer
	uboMem    C.VkDeviceMemory
	uboMapped unsafe.Pointer
}

type portalViewBuffer struct {
	fxBuffer    C.VkBuffer
	fxMemory    C.VkDeviceMemory
	fxMapped    unsafe.Pointer
	fxCapacity  int
	alphaStart  int
	alphaCount  int
	addStart    int
	addCount    int
	bloodBuf    C.VkBuffer
	bloodMem    C.VkDeviceMemory
	bloodMapped unsafe.Pointer
	bloodCap    int
	bloodCount  int
}

type portalState struct {
	pipeline      C.VkPipeline
	layout        C.VkPipelineLayout
	setLayout     C.VkDescriptorSetLayout
	shimmerPipe   C.VkPipeline
	shimmerLayout C.VkPipelineLayout
	pool          C.VkDescriptorPool
	targets       []portalTarget
	surfaceSets   []C.VkDescriptorSet
	frame         PortalFrame
	viewFX        []PortalViewFX
	viewBuffers   []portalViewBuffer
	materials     []*gpuMaterial
	materialsSet  bool
	materialsOK   bool
}

type portalPush struct {
	ViewProjection maths.Mat4
	Model          maths.Mat4
	Tint           [4]float32
	Viewport       [4]float32
	ClipPlane      [4]float32
}

// SetPortalFrame submits the recursive portal rendering graph and its per-view
// FX streams for the next frame.
func (r *Renderer) SetPortalFrame(frame PortalFrame, viewFX []PortalViewFX) {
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
		if i < len(viewFX) {
			vf = viewFX[i]
		}
		r.portal.viewFX = append(r.portal.viewFX, PortalViewFX{
			Additive: append([]fx.Vertex(nil), vf.Additive...),
			Alpha:    append([]fx.Vertex(nil), vf.Alpha...),
			Blood:    append([]fx.BloodVertex(nil), vf.Blood...),
		})
	}
}

func (r *Renderer) createPortalPipeline() error {
	var surfaceLayout C.VkDescriptorSetLayout
	if res := C.gk_vk_create_ui_descriptor_layout(r.device, &surfaceLayout); res != 0 {
		return fmt.Errorf("portal descriptor layout: %d", int(res))
	}
	vert := C.CBytes(shaders.PortalVertex)
	defer C.free(vert)
	frag := C.CBytes(shaders.PortalFragment)
	defer C.free(frag)
	var pipeLayout C.VkPipelineLayout
	var pipeline C.VkPipeline
	res := C.gk_vk_create_portal_pipeline(r.device, r.scenePass, surfaceLayout,
		(*C.uint32_t)(vert), C.size_t(len(shaders.PortalVertex)),
		(*C.uint32_t)(frag), C.size_t(len(shaders.PortalFragment)),
		&pipeLayout, &pipeline)
	if res != 0 {
		C.vkDestroyDescriptorSetLayout(r.device, surfaceLayout, nil)
		return fmt.Errorf("portal pipeline: %d", int(res))
	}
	svert := C.CBytes(shaders.ShimmerVertex)
	defer C.free(svert)
	sfrag := C.CBytes(shaders.ShimmerFragment)
	defer C.free(sfrag)
	var shimmerLayout C.VkPipelineLayout
	var shimmerPipe C.VkPipeline
	res = C.gk_vk_create_shimmer_pipeline(r.device, r.scenePass,
		(*C.uint32_t)(svert), C.size_t(len(shaders.ShimmerVertex)),
		(*C.uint32_t)(sfrag), C.size_t(len(shaders.ShimmerFragment)),
		&shimmerLayout, &shimmerPipe)
	if res != 0 {
		C.vkDestroyPipeline(r.device, pipeline, nil)
		C.vkDestroyPipelineLayout(r.device, pipeLayout, nil)
		C.vkDestroyDescriptorSetLayout(r.device, surfaceLayout, nil)
		return fmt.Errorf("shimmer pipeline: %d", int(res))
	}
	var portalCmd C.VkCommandBuffer
	if res := C.gk_vk_allocate_command_buffers(r.device, r.commandPool, 1, &portalCmd); res != 0 {
		C.vkDestroyPipeline(r.device, pipeline, nil)
		C.vkDestroyPipelineLayout(r.device, pipeLayout, nil)
		C.vkDestroyDescriptorSetLayout(r.device, surfaceLayout, nil)
		C.vkDestroyPipeline(r.device, shimmerPipe, nil)
		C.vkDestroyPipelineLayout(r.device, shimmerLayout, nil)
		return fmt.Errorf("portal command buffer: %d", int(res))
	}
	r.portalCmd = portalCmd
	r.portal = &portalState{
		pipeline: pipeline, layout: pipeLayout, setLayout: surfaceLayout,
		shimmerPipe: shimmerPipe, shimmerLayout: shimmerLayout,
	}
	return nil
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
		return t, fmt.Errorf("portal target: %d", int(res))
	}
	if res := C.gk_vk_create_depth(r.device, r.physical, C.uint32_t(w), C.uint32_t(h), r.depthFormat,
		&t.depthImg, &t.depthMem, &t.depthView); res != 0 {
		return t, fmt.Errorf("portal depth: %d", int(res))
	}
	if res := C.gk_vk_create_framebuffer(r.device, r.scenePass, t.view, t.depthView,
		C.uint32_t(w), C.uint32_t(h), &t.fb); res != 0 {
		return t, fmt.Errorf("portal framebuffer: %d", int(res))
	}
	if r.fxPass != nil {
		if res := C.gk_vk_create_framebuffer_color(r.device, r.fxPass, t.view,
			C.uint32_t(w), C.uint32_t(h), &t.fxFB); res != 0 {
			return t, fmt.Errorf("portal fx framebuffer: %d", int(res))
		}
	}
	if res := C.gk_vk_create_buffer(r.device, r.physical, C.VkDeviceSize(unsafe.Sizeof(sceneUniforms{})),
		C.VK_BUFFER_USAGE_UNIFORM_BUFFER_BIT, &t.ubo, &t.uboMem, &t.uboMapped); res != 0 {
		return t, fmt.Errorf("portal uniform buffer: %d", int(res))
	}
	return t, nil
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
		if err != nil {
			return err
		}
		p.targets = append(p.targets, t)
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
	if p == nil {
		return nil
	}
	count := len(p.frame.Views)
	if count == 0 {
		return nil
	}
	if err := r.ensurePortalTargets(count); err != nil {
		return err
	}
	if !p.materialsSet {
		mats := make([]*gpuMaterial, 0, len(r.materials))
		seen := make(map[*gpuMaterial]bool)
		add := func(m *gpuMaterial) {
			if m != nil && !seen[m] {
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
		viewCount := len(p.targets)
		maxSets := len(mats)*viewCount + viewCount
		if maxSets < 4 {
			maxSets = 4
		}
		var pool C.VkDescriptorPool
		if res := C.gk_vk_create_descriptor_pool(r.device, C.uint32_t(maxSets), &pool); res != 0 {
			return fmt.Errorf("portal descriptor pool: %d", int(res))
		}
		if p.pool != nil {
			C.vkDestroyDescriptorPool(r.device, p.pool, nil)
		}
		p.pool = pool
		p.surfaceSets = make([]C.VkDescriptorSet, viewCount)
		if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, p.setLayout,
			C.uint32_t(viewCount), &p.surfaceSets[0]); res != 0 {
			return fmt.Errorf("portal surface descriptors: %d", int(res))
		}
		sv, ss := r.shadowDescriptorViews()
		for _, m := range mats {
			m.portalSets = make([]C.VkDescriptorSet, viewCount)
			if res := C.gk_vk_allocate_descriptor_sets(r.device, p.pool, r.descriptorLayout,
				C.uint32_t(viewCount), &m.portalSets[0]); res != 0 {
				return fmt.Errorf("portal material descriptors: %d", int(res))
			}
			baseView, baseSampler := m.baseView, m.baseSampler
			lmView, lmSampler := m.lightmapView, m.lightmapSampler
			if baseView == nil {
				baseView, baseSampler = r.whiteTexture.view, r.whiteTexture.sampler
			}
			if lmView == nil {
				lmView, lmSampler = r.whiteTexture.view, r.whiteTexture.sampler
			}
			for slot := 0; slot < viewCount; slot++ {
				C.gk_vk_update_descriptors_shadow(r.device, m.portalSets[slot], p.targets[slot].ubo,
					baseView, baseSampler, lmView, lmSampler,
					sv[0], ss[0], sv[1], ss[1], sv[2], ss[2])
			}
		}
		p.materials = mats
		p.materialsSet = true
		p.materialsOK = true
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
		fxVerts := len(vf.Alpha) + len(vf.Additive)
		if fxVerts > 0 {
			if vb.fxCapacity < fxVerts {
				newCap := vb.fxCapacity
				if newCap < 1024 {
					newCap = 1024
				}
				for newCap < fxVerts {
					newCap *= 2
				}
				if vb.fxBuffer != nil || vb.fxMemory != nil {
					C.vkDeviceWaitIdle(r.device)
					C.gk_vk_destroy_buffer(r.device, vb.fxBuffer, vb.fxMemory)
					vb.fxBuffer, vb.fxMemory, vb.fxMapped = nil, nil, nil
				}
				size := C.VkDeviceSize(newCap * int(unsafe.Sizeof(fx.Vertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&vb.fxBuffer, &vb.fxMemory, &vb.fxMapped); res != 0 {
					return fmt.Errorf("portal fx vertex buffer: %d", int(res))
				}
				vb.fxCapacity = newCap
			}
			dst := unsafe.Slice((*fx.Vertex)(vb.fxMapped), vb.fxCapacity)
			copy(dst, vf.Alpha)
			copy(dst[len(vf.Alpha):], vf.Additive)
			vb.alphaStart, vb.alphaCount = 0, len(vf.Alpha)
			vb.addStart, vb.addCount = len(vf.Alpha), len(vf.Additive)
		} else {
			vb.alphaCount, vb.addCount = 0, 0
		}
		if len(vf.Blood) > 0 {
			if vb.bloodCap < len(vf.Blood) {
				newCap := vb.bloodCap
				if newCap < 256 {
					newCap = 256
				}
				for newCap < len(vf.Blood) {
					newCap *= 2
				}
				if vb.bloodBuf != nil || vb.bloodMem != nil {
					C.vkDeviceWaitIdle(r.device)
					C.gk_vk_destroy_buffer(r.device, vb.bloodBuf, vb.bloodMem)
					vb.bloodBuf, vb.bloodMem, vb.bloodMapped = nil, nil, nil
				}
				size := C.VkDeviceSize(newCap * int(unsafe.Sizeof(fx.BloodVertex{})))
				if res := C.gk_vk_create_buffer(r.device, r.physical, size, C.VK_BUFFER_USAGE_VERTEX_BUFFER_BIT,
					&vb.bloodBuf, &vb.bloodMem, &vb.bloodMapped); res != 0 {
					return fmt.Errorf("portal blood vertex buffer: %d", int(res))
				}
				vb.bloodCap = newCap
			}
			dst := unsafe.Slice((*fx.BloodVertex)(vb.bloodMapped), vb.bloodCap)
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
func (r *Renderer) sceneUniformsFor(viewProjection maths.Mat4, cameraPosition maths.Vec3, clipPlane [4]float32) sceneUniforms {
	u := sceneUniforms{
		ViewProjection: viewProjection,
		CameraPosition: [4]float32{cameraPosition.X, cameraPosition.Y, cameraPosition.Z, 1},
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
	u.ClipPlane = clipPlane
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
			Effects: [4]float32{inst.zap, inst.zapPhase, inst.dissolve, inst.zapSeed},
		}
		C.vkCmdPushConstants(cmd, r.skinnedPipelineLayout,
			C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
			0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDrawIndexed(cmd, C.uint32_t(sub.indexCount), 1, C.uint32_t(sub.indexStart), 0, 0)
	}
}

func (r *Renderer) drawPortalView(cmd C.VkCommandBuffer, slot int) {
	p := r.portal
	if p == nil || !p.materialsOK || slot < 0 || slot >= len(p.frame.Views) || slot >= len(p.targets) {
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

func (r *Renderer) drawPortalSurfacesFor(cmd C.VkCommandBuffer, surfaces []PortalSurfaceSpec, viewProjection maths.Mat4, width, height int, clipPlane [4]float32) {
	p := r.portal
	if p == nil || len(surfaces) == 0 || width <= 0 || height <= 0 {
		return
	}
	for _, surf := range surfaces {
		if surf.ViewIndex >= 0 {
			if !p.materialsOK || surf.ViewIndex >= len(p.targets) || surf.ViewIndex >= len(p.surfaceSets) {
				continue
			}
			set := p.surfaceSets[surf.ViewIndex]
			if set == nil {
				continue
			}
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.pipeline)
			C.vkCmdBindDescriptorSets(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.layout, 0, 1, &set, 0, nil)
			push := portalPush{
				ViewProjection: viewProjection, Model: surf.Model, Tint: surf.Tint,
				Viewport:  [4]float32{float32(width), float32(height), 1 / float32(width), 1 / float32(height)},
				ClipPlane: clipPlane,
			}
			C.vkCmdPushConstants(cmd, p.layout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)
		} else {
			C.vkCmdBindPipeline(cmd, C.VK_PIPELINE_BIND_POINT_GRAPHICS, p.shimmerPipe)
			push := portalPush{
				ViewProjection: viewProjection, Model: surf.Model, Tint: surf.Tint,
				Viewport:  [4]float32{float32(width), float32(height), 1 / float32(width), r.time},
				ClipPlane: clipPlane,
			}
			C.vkCmdPushConstants(cmd, p.shimmerLayout,
				C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
				0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
			C.vkCmdDraw(cmd, 6, 1, 0, 0)
		}
	}
}
