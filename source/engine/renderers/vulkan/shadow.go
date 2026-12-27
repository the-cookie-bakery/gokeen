package vulkan

const (
	shadowMapSize      = 2048
	shadowCascadeCount = 3
	shadowMaxDistance  = float32(140)
)

// Near cascade gets full resolution; farther cascades use progressively
// smaller maps because their world-space texel footprint is already larger.
var shadowCascadeSizes = [shadowCascadeCount]int{2048, 1024, 512}

/*
#include "bridge.h"
#include <stdlib.h>
*/
