package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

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
