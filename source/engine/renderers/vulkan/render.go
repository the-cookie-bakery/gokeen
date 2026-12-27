package vulkan

/*
#include "bridge.h"
*/
import "C"

import (
	"fmt"
	"unsafe"

	"gokeen/engine/mathematics"
)

func (r *Renderer) SetCamera(viewProjection maths.Mat4, position maths.Vec3) {
	r.viewProjection = viewProjection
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
	if res := C.vkWaitForFences(r.device, 1, &r.inFlight, 1, ^C.uint64_t(0)); res != C.VK_SUCCESS {
		return fmt.Errorf("vkWaitForFences: %d", int(res))
	}
	if err := r.preparePortalResources(); err != nil {
		return err
	}
	var imageIndex C.uint32_t
	res := C.gk_vk_acquire(r.device, r.swapchain, r.imageAvailable, &imageIndex)
	if res == -1000001004 {
		return ErrOutOfDate
	}
	if res != 0 && res != 1000001003 {
		return fmt.Errorf("vkAcquireNextImageKHR: %d", int(res))
	}
	C.vkResetFences(r.device, 1, &r.inFlight)
	if err := r.uploadUI(); err != nil {
		return err
	}
	if err := r.uploadFX(); err != nil {
		return err
	}
	if err := r.uploadBlood(); err != nil {
		return err
	}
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
			if res := C.gk_vk_begin_command_buffer(pcmd); res != 0 {
				return fmt.Errorf("begin portal command buffer: %d", int(res))
			}
			r.drawPortalView(pcmd, slot)
			if res := C.gk_vk_cmd_finish(pcmd); res != 0 {
				return fmt.Errorf("end portal command buffer: %d", int(res))
			}
			if res := C.gk_vk_submit_and_wait(r.device, r.graphicsQueue, pcmd); res != 0 {
				return fmt.Errorf("submit portal view %d: %d", slot, int(res))
			}
		}
	}
	cmd := r.commandBuffers[imageIndex]
	C.vkResetCommandBuffer(cmd, 0)
	if res := C.gk_vk_begin_command_buffer(cmd); res != 0 {
		return fmt.Errorf("begin command buffer: %d", int(res))
	}
	r.drawShadowPass(cmd)
	r.drawScenePass(cmd)
	r.drawFXPass(cmd)
	r.drawPost(cmd, int(imageIndex))
	if res := C.gk_vk_cmd_finish(cmd); res != 0 {
		return fmt.Errorf("end frame: %d", int(res))
	}
	res = C.gk_vk_submit(r.graphicsQueue, r.imageAvailable,
		C.VkPipelineStageFlags(C.VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT),
		cmd, r.renderFinished, r.inFlight)
	if res != 0 {
		return fmt.Errorf("vkQueueSubmit: %d", int(res))
	}
	res = C.gk_vk_present(r.presentQueue, r.renderFinished, r.swapchain, imageIndex)
	if res == -1000001004 || res == 1000001003 {
		return ErrOutOfDate
	}
	if res != 0 {
		return fmt.Errorf("vkQueuePresentKHR: %d", int(res))
	}
	return nil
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
		CameraPosition: [4]float32{r.cameraPosition.X, r.cameraPosition.Y, r.cameraPosition.Z, 1},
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
	shadowOn := float32(0)
	if r.shadowsEnabled && r.shadow != nil && r.shadowReady {
		shadowOn = 1
	}
	u.ShadowMatrices = r.shadowVPs
	u.ShadowParams = [4]float32{shadowOn, 1 / float32(shadowMapSize), 0.0016, 0.9}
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
			Effects:    [4]float32{inst.zap, inst.zapPhase, inst.dissolve, inst.zapSeed},
		}
		C.vkCmdPushConstants(cmd, r.skinnedPipelineLayout,
			C.VkShaderStageFlags(C.VK_SHADER_STAGE_VERTEX_BIT)|C.VkShaderStageFlags(C.VK_SHADER_STAGE_FRAGMENT_BIT),
			0, C.uint32_t(unsafe.Sizeof(push)), unsafe.Pointer(&push))
		C.vkCmdDrawIndexed(cmd, C.uint32_t(sub.indexCount), 1, C.uint32_t(sub.indexStart), 0, 0)
	}
}
