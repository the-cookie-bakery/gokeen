package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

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
	vertices         []uiVertex
}
