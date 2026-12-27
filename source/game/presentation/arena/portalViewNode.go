package arena

type portalViewNode struct {
	cam      portalCameraPose
	depth    int
	target   int
	surfaces []portalSurfaceNode
}
