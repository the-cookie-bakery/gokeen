package vulkan

type skyPush struct {
	InvViewProjection mathsMat4
	CameraPos         [4]float32
	Zenith            [4]float32
	Horizon           [4]float32
	SunDirIntensity   [4]float32
}
