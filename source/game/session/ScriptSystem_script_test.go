package session

import engcamera "gokeen/engine/camera"
import "gokeen/engine/physics"
import "gokeen/levels"
import "encoding/json"
import "testing"

func TestSession_ScriptCameraRequest(t *testing.T) {

	level := &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            "script_test",
		Name:          "Script Test",
		Style:         "arena",
		Mode:          levels.ModeCampaign,
		Rules:         &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Entities: []levels.EntitySpec{
			{ID: "spawn", Type: "keen_spawn", Transform: levels.TransformSpec{Position: levels.Vec3{0, 0, 0}}},
			{ID: "director", Type: "checkpoint", Transform: levels.TransformSpec{Position: levels.Vec3{2, 0, 0}}, Script: "boss_cam"},
		},
		Scripts: []levels.ScriptSpec{
			{ID: "boss_cam", Module: json.RawMessage(`{"id":"boss_cam","rules":[{"event":"tick","actions":[{"action":"camera_set_mode","args":{"mode":"third_person","duration":0.5}},{"action":"camera_project","args":{"projection":"orthographic","ortho_height":8}}]}]}`)},
		},
	}
	sim, err := NewFromLevel(level, physics.NewMesh(nil), Config{Players: []PlayerConfig{{Name: "Tester", Team: TeamKeen}}})
	if err != nil {
		t.Fatal(err)
	}
	sim.Step(1.0 / 120.0)
	requests := sim.TakeCameraRequests()
	if len(requests) < 2 {
		t.Fatalf("camera requests = %d, want at least 2", len(requests))
	}
	if requests[0].Mode != engcamera.ModeThirdPerson || requests[0].Kind != engcamera.RequestBlend {
		t.Fatalf("unexpected camera mode request: %+v", requests[0])
	}
	if requests[1].Projection != engcamera.ProjectionOrthographic {
		t.Fatalf("unexpected projection request: %+v", requests[1])
	}

}
