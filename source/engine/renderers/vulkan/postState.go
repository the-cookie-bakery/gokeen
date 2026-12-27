package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type postState struct {
	width, height int

	sceneImage  C.VkImage
	sceneMemory C.VkDeviceMemory
	sceneView   C.VkImageView
	sceneSample C.VkSampler
	sceneFB     C.VkFramebuffer

	// bloomDown holds half, quarter, eighth and sixteenth resolution bright
	// mips; bloomUp holds the accumulated upsample chain (eighth, quarter, half).
	bloomDown [4]bloomTarget
	bloomUp   [3]bloomTarget

	depthSampler   C.VkSampler
	ssaoImage      C.VkImage
	ssaoMemory     C.VkDeviceMemory
	ssaoView       C.VkImageView
	ssaoSample     C.VkSampler
	ssaoFB         C.VkFramebuffer
	ssaoBlurImage  C.VkImage
	ssaoBlurMemory C.VkDeviceMemory
	ssaoBlurView   C.VkImageView
	ssaoBlurSample C.VkSampler
	ssaoBlurFB     C.VkFramebuffer

	descriptorLayout C.VkDescriptorSetLayout
	pool             C.VkDescriptorPool
	brightSet        C.VkDescriptorSet
	downSets         [3]C.VkDescriptorSet
	upSets           [3]C.VkDescriptorSet
	compositeSet     C.VkDescriptorSet
	ssaoSet          C.VkDescriptorSet
	ssaoBlurSet      C.VkDescriptorSet

	brightPipe      C.VkPipeline
	brightLayout    C.VkPipelineLayout
	downPipe        C.VkPipeline
	downLayout      C.VkPipelineLayout
	upPipe          C.VkPipeline
	upLayout        C.VkPipelineLayout
	compositePipe   C.VkPipeline
	compositeLayout C.VkPipelineLayout
	ssaoPipe        C.VkPipeline
	ssaoLayout      C.VkPipelineLayout
	ssaoBlurPipe    C.VkPipeline
	ssaoBlurLayout  C.VkPipelineLayout
}
