package levels

import "encoding/json"
import "os"
import "path/filepath"
import "testing"

func TestLibrarySaveListLoadRenameDelete(t *testing.T) {

	dir := t.TempDir()
	lib := NewLibrary(dir, fakeResolver{})
	level := &Level{
		FormatVersion: FormatVersion,
		ID:            "level1",
		Name:          "Level 1",
		Style:         "keen1",
		Environment:   Environment{Ambient: RGBColor{0.1, 0.2, 0.3}},
		Rules:         &Rules{PogoAllowed: true, Runtime: RuntimeSession},
		Geometry:      []GeometryInstance{},
		Spawn:         Spawn{Position: Vec3{0, 1, 2}, Rotation: Euler{0, 90, 0}},
		Entities: []EntitySpec{
			{ID: "keen_spawn_01", Type: "keen_spawn", Transform: TransformSpec{Position: Vec3{0, 1, 2}, Rotation: Euler{}}, Properties: json.RawMessage(`{"slot":1}`)},
			{ID: "cp_01", Type: "checkpoint", Transform: TransformSpec{Position: Vec3{3, 1, 2}, Rotation: Euler{}}, Properties: json.RawMessage(`{"size":[2,3,2]}`)},
		},
		Lights:   []LightSpec{},
		Triggers: []TriggerSpec{},
	}
	if err := lib.Save(level); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "level1.json")); err != nil {
		t.Fatal(err)
	}
	list, err := lib.List()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, s := range list {
		if s.ID == "level1" && s.Name == "Level 1" && s.Error == "" {
			found = true
		}
	}
	if found == false {
		t.Fatalf("level1 missing from list: %+v", list)
	}
	loaded, data, err := lib.Load("level1")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != "level1" || len(data) == 0 || len(loaded.Entities) != 2 {
		t.Fatalf("loaded level mismatch: %+v", loaded)
	}
	if err := lib.Save(&Level{FormatVersion: FormatVersion, ID: "Bad Name", Name: "Bad", Style: "arena", Environment: Environment{Ambient: RGBColor{}}, Rules: &Rules{Runtime: RuntimeSession}, Spawn: Spawn{}}); err == nil {
		t.Fatal("expected invalid level id error")
	}
	if err := lib.Rename("level1", "level2"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "level1.json")); os.IsNotExist(err) == false {
		t.Fatal("old level file still exists after rename")
	}
	renamed, _, err := lib.Load("level2")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.ID != "level2" {
		t.Fatalf("renamed id = %q", renamed.ID)
	}
	if err := lib.Delete("level2"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lib.Load("level2"); err == nil {
		t.Fatal("deleted level still loads from disk or embedded")
	}

}

func TestTransportDoorValidation(t *testing.T) {

	resolver := fakeResolver{}
	base := func(entities []EntitySpec) *Level {
		return &Level{
			FormatVersion: FormatVersion,
			ID:            "x",
			Name:          "X",
			Style:         "arena",
			Environment:   Environment{Ambient: RGBColor{}},
			Rules:         &Rules{PogoAllowed: false, Runtime: RuntimeSession},
			Spawn:         Spawn{},
			Entities:      entities,
		}
	}
	door := func(id, props string) EntitySpec {
		return EntitySpec{ID: id, Type: "transport_door", Transform: TransformSpec{}, Properties: json.RawMessage(props)}
	}
	if err := base([]EntitySpec{door("a", `{}`)}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("expected door without link/target to fail validation")
	}
	if err := base([]EntitySpec{door("a", `{"link":"a"}`)}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("expected self-linked door to fail validation")
	}
	if err := base([]EntitySpec{door("a", `{"link":"missing"}`)}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("expected missing linked door to fail validation")
	}
	valid := base([]EntitySpec{
		door("a", `{"link":"b","exit_position":[0,0,2]}`),
		door("b", `{"link":"a","exit_position":[0,0,-2]}`),
	})
	if err := valid.Validate(resolver, BuiltinRegistry()); err != nil {
		t.Fatalf("valid linked doors rejected: %v", err)
	}
	one_way := base([]EntitySpec{
		door("a", `{"link":"b"}`),
		door("b", `{"exit_position":[0,0,-2]}`),
	})
	if err := one_way.Validate(resolver, BuiltinRegistry()); err != nil {
		t.Fatalf("valid one-way exit gateway rejected: %v", err)
	}

}

func TestElevatorPathAndPortalExitValidation(t *testing.T) {

	resolver := fakeResolver{}
	base := func(entities []EntitySpec) *Level {
		return &Level{
			FormatVersion: FormatVersion, ID: "x", Name: "X", Style: "arena",
			Environment: Environment{Ambient: RGBColor{}},
			Rules:       &Rules{PogoAllowed: false, Runtime: RuntimeSession},
			Entities:    entities,
		}
	}
	elev := func(props string) EntitySpec {
		return EntitySpec{ID: "lift", Type: "elevator", Transform: TransformSpec{}, Properties: json.RawMessage(props)}
	}
	if err := base([]EntitySpec{elev(`{"path":[{"position":[2,2,0],"wait":1}],"activation":"rider","mode":"ping_pong"}`)}).Validate(resolver, BuiltinRegistry()); err != nil {
		t.Fatalf("valid path elevator rejected: %v", err)
	}
	if err := base([]EntitySpec{elev(`{"path":[{"position":[2.5,2,0]}],"activation":"rider"}`)}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("off-grid elevator waypoint accepted")
	}
	if err := base([]EntitySpec{elev(`{"path":[{"position":[2,2,0]}],"activation":"magic"}`)}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("unknown elevator activation accepted")
	}
	door := func(id, props string) EntitySpec {
		return EntitySpec{ID: id, Type: "transport_door", Transform: TransformSpec{}, Properties: json.RawMessage(props)}
	}
	if err := base([]EntitySpec{
		door("a", `{"link":"b","target_position":[1,0,0],"exit_position":[0,0,2]}`),
		door("b", `{"link":"a","exit_position":[0,0,-2]}`),
	}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("door with both link and one-way target accepted")
	}
	if err := base([]EntitySpec{
		door("a", `{"link":"b","exit_position":[0,0,2]}`),
		door("b", `{"link":"a"}`),
	}).Validate(resolver, BuiltinRegistry()); err == nil {
		t.Fatal("linked target without exit_position accepted")
	}

}

func TestRulesRuntimeRequired(t *testing.T) {

	data := []byte(`{"format_version":3,"rules":{"pogo_allowed":true},"id":"x","name":"x","environment":{"ambient":[0,0,0]},"spawn":{"position":[0,0,0],"rotation":[0,0,0]}}`)
	if _, err := Load(data, fakeResolver{}, BuiltinRegistry()); err == nil {
		t.Fatal("expected missing rules.runtime error")
	}

}
