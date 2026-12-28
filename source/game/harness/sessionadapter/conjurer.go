package sessionadapter

import (
	"encoding/json"
	"fmt"

	maths "gokeen/engine/mathematics"
	gameharness "gokeen/game/harness"
	"gokeen/game/session"
	"gokeen/harness"
)

// ConjureElderItem implements session.ElderConjurer by submitting an ordinary
// spawn_item transaction through the adapter's policy and ownership boundary.
// It holds no privileged path to the session or overlay.
func (a *Adapter) ConjureElderItem(owner session.ActorID, item string, position maths.Vec3) bool {
	if a.principal == "" {
		return false
	}
	revision := a.service.Revision()
	positionValue := levelsVec(position)
	args, err := json.Marshal(map[string]any{
		"expected_revision": revision,
		"operations": []map[string]any{{
			"id": fmt.Sprintf("conjure-%d-%d-%s", owner, revision, item), "kind": gameharness.OpSpawnItem,
			"payload": map[string]any{"item": item, "position": positionValue},
		}},
	})
	if err != nil {
		return false
	}
	result := a.service.Invoke(harness.Principal{ID: a.principal, Active: true}, harness.Call{
		Tool: gameharness.ToolSpawnItems, Args: args,
		IdempotencyKey: fmt.Sprintf("conjure-%d-%d", owner, revision),
	})
	return result.OK
}

func levelsVec(value maths.Vec3) [3]float32 {
	return [3]float32{float32(value.X), float32(value.Y), float32(value.Z)}
}
