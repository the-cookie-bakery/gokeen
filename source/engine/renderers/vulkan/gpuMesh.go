package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type gpuMesh struct {
	vertexBuffer C.VkBuffer
	vertexMemory C.VkDeviceMemory
	indexBuffer  C.VkBuffer
	indexMemory  C.VkDeviceMemory
	indexCount   uint32
}
