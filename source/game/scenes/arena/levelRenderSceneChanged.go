package arena

import "gokeen/levels"
import "encoding/json"

// levelRenderSceneChanged reports whether changes require rebuilding the
// uploaded static render scene rather than patching gameplay only.
func levelRenderSceneChanged(current *levels.Level, next *levels.Level) bool {

	if (current == nil || next == nil) == false {

		type renderKey struct {
			Style       string
			Environment levels.Environment
			Geometry    []levels.GeometryInstance
			Tiles       []levels.TileSpec
			Lights      []levels.LightSpec
		}
		current_data, _ := json.Marshal(renderKey{
			Style: current.Style, Environment: current.Environment,
			Geometry: current.Geometry, Tiles: current.Tiles, Lights: current.Lights,
		})
		next_data, _ := json.Marshal(renderKey{
			Style: next.Style, Environment: next.Environment,
			Geometry: next.Geometry, Tiles: next.Tiles, Lights: next.Lights,
		})
		return string(current_data) != string(next_data)

	} else {
		return true
	}

}
