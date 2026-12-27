package render

// Scene is the engine-neutral description uploaded to a renderer.
type Scene struct {
	Resources        Resources
	Draws            []Draw
	FallbackMaterial MaterialID
	Environment      Environment
	Lights           []Light
}
