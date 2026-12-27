package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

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
	vertices         []fxBloodVertex
}
