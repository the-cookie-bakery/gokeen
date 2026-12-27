package vulkan

/*
#include "bridge.h"
#include <stdlib.h>
*/
import "C"
import "unsafe"

type portalViewBuffer struct {
	fxBuffer    C.VkBuffer
	fxMemory    C.VkDeviceMemory
	fxMapped    unsafe.Pointer
	fxCapacity  int
	alphaStart  int
	alphaCount  int
	addStart    int
	addCount    int
	bloodBuf    C.VkBuffer
	bloodMem    C.VkDeviceMemory
	bloodMapped unsafe.Pointer
	bloodCap    int
	bloodCount  int
}
