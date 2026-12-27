package levels

type Environment struct {
	Ambient RGBColor `json:"ambient"`
	Sun     *Sun     `json:"sun,omitempty"`
	Fog     *Fog     `json:"fog,omitempty"`
	Skybox  string   `json:"skybox,omitempty"`
}
