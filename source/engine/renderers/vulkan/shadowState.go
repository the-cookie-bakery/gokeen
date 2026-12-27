package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type shadowState struct {
	pass          C.VkRenderPass
	cascades      [shadowCascadeCount]shadowCascade
	setLayout     C.VkDescriptorSetLayout
	pool          C.VkDescriptorPool
	pipeStatic    C.VkPipeline
	layoutStatic  C.VkPipelineLayout
	pipeSkinned   C.VkPipeline
	layoutSkinned C.VkPipelineLayout
}
