package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type bloomTarget struct {
	image   C.VkImage
	memory  C.VkDeviceMemory
	view    C.VkImageView
	sampler C.VkSampler
	fb      C.VkFramebuffer
	w, h    int
}
