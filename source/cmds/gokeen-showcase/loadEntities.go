package main

import "gokeen/levels"

func loadEntities(level *levels.Level) map[string]shotEntity {

	out := make(map[string]shotEntity)
	for _, entity := range level.Entities {

		if entity.Type == "pickup" {
			out[entity.ID] = shotEntity{id: entity.ID, kind: entity.Type, position: entity.Transform.Position.Vector()}
		}
		if entity.Type == "showcase_sign" {

			_, err := levels.DecodeEntityProps[levels.ShowcaseSignProps](entity)
			if err == nil {
				out[entity.ID] = shotEntity{id: entity.ID, kind: "showcase_sign", position: entity.Transform.Position.Vector()}
			}

		}
		if entity.Type != "showcase" {
			continue
		}
		props, err := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
		if err == nil {

			out[entity.ID] = shotEntity{id: entity.ID, kind: props.Kind, position: entity.Transform.Position.Vector()}

		}

	}
	return out

}
