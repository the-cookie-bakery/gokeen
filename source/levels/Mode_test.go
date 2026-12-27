package levels

import "encoding/json"
import "testing"

func TestLevel_ValidateModesAndViews(t *testing.T) {

	base := `{
		"format_version": 3,
		"id": "mode_test",
		"name": "Mode Test",
		"style": "arena",
		"mode": "coop",
		"view": {"default": "third_person", "allowed": ["first_person", "third_person"], "toggle": true},
		"environment": {"ambient": [0, 0, 0]},
		"rules": {"pogo_allowed": true, "runtime": "session"},
		"spawn": {"position": [0, 0, 0], "rotation": [0, 0, 0]},
		"geometry": [],
		"entities": [],
		"lights": [],
		"triggers": []
	}`
	level, err := Load([]byte(base), nil, BuiltinRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if level.EffectiveMode() != ModeCoop {
		t.Fatalf("mode = %q", level.EffectiveMode())
	}
	if level.View == nil || level.View.Default != ViewThirdPerson {
		t.Fatalf("view = %+v", level.View)
	}
	bad_mode := map[string]any{}
	_ = json.Unmarshal([]byte(base), &bad_mode)
	bad_mode["mode"] = "invalid"
	bad_data, _ := json.Marshal(bad_mode)
	if _, err := Load(bad_data, nil, BuiltinRegistry()); err == nil {
		t.Fatal("invalid mode should fail validation")
	}

}
