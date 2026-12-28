package editor

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "testing"

func TestSpaceshipPalette(t *testing.T) {

	for _, entry := range editorPaletteForMode(nil, "arena", levels.ModeCampaign) {

		if entry.Type != "spaceship" {
			continue
		}
		props, err := defaultPropsForType(entry.Type, &levels.Level{}, maths.Vec3{})
		if err != nil {
			t.Fatal(err)
		}
		entity := levels.EntitySpec{Type: entry.Type, Properties: props}
		fields, err := entityPropFields(entity)
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range fields {
			if field.Key == "wrecked" && field.Kind == edFieldBool && field.Value == "NO" {
				return
			}
		}
		t.Fatal("expected an intact ship with a wrecked toggle")

	}
	t.Fatal("spaceship missing from campaign palette")

}
