package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

type shadowCascade struct {
	size      int
	image     C.VkImage
	memory    C.VkDeviceMemory
	view      C.VkImageView
	sampler   C.VkSampler
	fb        C.VkFramebuffer
	set       C.VkDescriptorSet
	ubo       C.VkBuffer
	uboMemory C.VkDeviceMemory
	uboMapped unsafe.Pointer
}
