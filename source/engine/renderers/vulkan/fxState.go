package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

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
	additive         []fxVertex
	alpha            []fxVertex
	framebuffer      C.VkFramebuffer
	portalSets       []C.VkDescriptorSet
}
