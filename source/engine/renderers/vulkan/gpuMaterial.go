package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

type gpuMaterial struct {
	descriptorSet C.VkDescriptorSet
	baseColor     [4]float32
	parameters    [4]float32
	emissive      [4]float32
	// Texture handles are retained so portal view passes can build descriptor
	// variants that differ only in the scene uniform buffer.
	baseView        C.VkImageView
	baseSampler     C.VkSampler
	lightmapView    C.VkImageView
	lightmapSampler C.VkSampler
	portalSets      []C.VkDescriptorSet
}
