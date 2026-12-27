package render

// Environment describes ambient, sun, and fog settings for a scene.
type Environment struct {
	Ambient [3]float32
	Sun     *Sun
	Fog     *Fog
}
