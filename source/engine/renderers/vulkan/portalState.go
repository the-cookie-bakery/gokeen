package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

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
