package vulkan

type sceneUniforms struct {
	ViewProjection mathsMat4
	CameraPosition [4]float32
	LightDirection [4]float32
	LightColor     [4]float32
	AmbientColor   [4]float32
	FogColor       [4]float32
	FogParams      [4]float32 // x=start, y=end, w=enabled
	SkyZenith      [4]float32
	SkyHorizon     [4]float32
	SkyGround      [4]float32
	LightParams    [4]float32 // x=count
	ShadowMatrices [shadowCascadeCount]mathsMat4
	ShadowParams   [4]float32 // x=enabled, y=texel size, z=bias, w=strength
	ShadowSplits   [4]float32 // x=split0, y=split1, z=far, w=blend fraction
	ShadowBiases   [4]float32
	ShadowTexels   [4]float32 // per-cascade 1/size
	CameraForward  [4]float32
	Lights         [maxSceneLights]gpuLight
	// ClipPlane keeps world-space fragments in front of a portal's destination
	// gateway: dot(plane.xyz, pos) + plane.w >= 0. Main view uses (0,0,0,1).
	ClipPlane [4]float32
	Bites     [8][4]float32 // xyz = jaw centre, w = closure
}
