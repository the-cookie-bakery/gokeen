package arena

import "encoding/json"
import "gokeen/levels"

func spawnEntity(id, typ string, pos [3]float32) levels.EntitySpec {
	return levels.EntitySpec{
		ID: id, Type: typ,
		Transform:  levels.TransformSpec{Position: vec3(pos)},
		Properties: json.RawMessage(`{}`),
	}
}
