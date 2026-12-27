package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type gpuTexture struct {
	image   C.VkImage
	memory  C.VkDeviceMemory
	view    C.VkImageView
	sampler C.VkSampler
}
