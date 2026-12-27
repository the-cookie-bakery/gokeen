package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type skyState struct {
	pipeline C.VkPipeline
	layout   C.VkPipelineLayout
}
