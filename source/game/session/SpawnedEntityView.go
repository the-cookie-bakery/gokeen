package session

import maths "gokeen/engine/mathematics"

type SpawnedEntityView struct {
	SourceID   string
	Prefab     string
	Transform  maths.Transform
	Properties []byte
}
