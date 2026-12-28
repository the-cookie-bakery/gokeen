package levels

import "gokeen/assets"
import "bytes"
import "encoding/json"
import "errors"
import "fmt"
import "math"

type Level struct {
	FormatVersion int                `json:"format_version"`
	ID            LevelID            `json:"id"`
	Name          string             `json:"name"`
	Style         string             `json:"style"`
	Mode          Mode               `json:"mode,omitempty"`
	View          *ViewSpec          `json:"view,omitempty"`
	Metadata      Metadata           `json:"metadata,omitempty"`
	Environment   Environment        `json:"environment"`
	Rules         *Rules             `json:"rules"`
	Geometry      []GeometryInstance `json:"geometry"`
	Tiles         []TileSpec         `json:"tiles,omitempty"`
	Spawn         Spawn              `json:"spawn"`
	Entities      []EntitySpec       `json:"entities"`
	Objectives    []ObjectiveSpec    `json:"objectives,omitempty"`
	Scripts       []ScriptSpec       `json:"scripts,omitempty"`
	Lights        []LightSpec        `json:"lights"`
	Triggers      []TriggerSpec      `json:"triggers"`
}

func (l *Level) UnmarshalJSON(data []byte) error {

	type alias Level
	var a alias
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&a); err == nil {

		*l = Level(a)
		return nil

	} else {
		return err
	}

}

// PogoAllowed reports the level's explicit pogo rule. Levels are validated to
// contain a rules block, so a missing block is treated as disallowed.
func (l *Level) PogoAllowed() bool {
	return l != nil && l.Rules != nil && l.Rules.PogoAllowed
}

func (l *Level) Validate(resolver AssetResolver, registry *Registry) error {

	if l == nil {
		return errors.New("nil level")
	}
	var errs []error
	if l.FormatVersion != FormatVersion {
		errs = append(errs, fmt.Errorf("levels.Level.Validate: Unsupported level format version %d (want %d)", l.FormatVersion, FormatVersion))
	}
	if l.ID == "" {
		errs = append(errs, errors.New("level id is empty"))
	}
	if l.Name == "" {
		errs = append(errs, errors.New("level name is empty"))
	}
	if l.Style == "" {
		errs = append(errs, errors.New("level style is empty"))
	} else if resolver != nil && resolver.HasStyle(l.Style) == false {
		errs = append(errs, fmt.Errorf("levels.Level.Validate: Level references missing style %q", l.Style))
	}
	if l.Spawn.Position.IsFinite() == false || l.Spawn.Rotation.IsFinite() == false {
		errs = append(errs, errors.New("spawn transform is not finite"))
	} else if GridVec3World(l.Spawn.Position) == false {
		errs = append(errs, fmt.Errorf("levels.Level.Validate: Spawn position %v is not on the %.2fm grid", l.Spawn.Position, GridSize))
	}
	if l.Environment.Ambient.IsFinite() == false {
		errs = append(errs, errors.New("ambient color is not finite"))
	}
	if l.Environment.Sun != nil {

		if l.Environment.Sun.Direction.IsFinite() == false || l.Environment.Sun.Direction.Vector().LengthSquared() < 1e-8 {
			errs = append(errs, errors.New("sun direction is invalid"))
		}
		if l.Environment.Sun.Color.IsFinite() == false || l.Environment.Sun.Intensity < 0 {
			errs = append(errs, errors.New("sun color/intensity is invalid"))
		}

	}
	if l.Environment.Fog != nil {
		if l.Environment.Fog.Color.IsFinite() == false || l.Environment.Fog.Start < 0 || l.Environment.Fog.End <= l.Environment.Fog.Start {
			errs = append(errs, errors.New("fog range is invalid"))
		}
	}
	if l.Mode != "" && ValidMode(l.Mode) == false {
		errs = append(errs, fmt.Errorf("levels.Level.Validate: Level mode %q is invalid (want %q, %q, or %q)", l.Mode, ModeArena, ModeCoop, ModeCampaign))
	}
	if l.View != nil {

		if l.View.Default != "" && ValidViewMode(l.View.Default) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: View.default %q is invalid", l.View.Default))
		}
		for _, allowed := range l.View.Allowed {
			if ValidViewMode(allowed) == false {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: View.allowed contains invalid mode %q", allowed))
			}
		}
		if l.View.Default != "" && len(l.View.Allowed) > 0 {

			found := false
			for _, allowed := range l.View.Allowed {
				if allowed == l.View.Default {

					found = true
					break

				}
			}
			if found == false {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: View.default %q is not listed in view.allowed", l.View.Default))
			}

		}

	}
	if l.Rules == nil {
		errs = append(errs, errors.New("rules block is required"))
	} else {

		switch l.Rules.Runtime {

		case RuntimeSession:

		default:
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Rules.runtime %q is invalid (want %q)", l.Rules.Runtime, RuntimeSession))

		}
		if l.Rules.SpawnProtection != nil && (finite32(*l.Rules.SpawnProtection) == false || *l.Rules.SpawnProtection < 0) {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: rules.spawn_protection must be a finite non-negative number"))
		}

	}

	seen := make(map[string]string)
	addID := func(kind, id string) {

		if id == "" {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: %s has empty id", kind))
			return

		}
		if prev, ok := seen[id]; ok == true {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: Duplicate id %q used by %s and %s", id, prev, kind))
			return

		}
		seen[id] = kind

	}

	for i, g := range l.Geometry {

		addID("geometry", g.ID)
		if g.Transform.IsFinite() == false {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q transform is not finite", g.ID))
			continue

		}
		if GridVec3World(g.Transform.Position) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q position %v is not on the %.2fm grid", g.ID, g.Transform.Position, GridSize))
		}
		if g.Transform.Scale != nil {
			for _, sc := range *g.Transform.Scale {
				if GridWorld(sc) == false || sc == 0 {

					errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q scale %v is not an integer grid scale", g.ID, *g.Transform.Scale))
					break

				}
			}
		}
		if g.Mesh == "" {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q has no mesh", g.ID))
		} else if resolver != nil && resolver.HasMesh(g.Mesh) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q references missing mesh %q", g.ID, g.Mesh))
		}
		if g.Collision != "" && resolver != nil && resolver.HasMesh(g.Collision) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Geometry %q references missing collision mesh %q", g.ID, g.Collision))
		}
		_ = i

	}

	entity_types := make(map[string]string, len(l.Entities))
	for _, e := range l.Entities {
		entity_types[e.ID] = e.Type
	}
	transport_props := make(map[string]TransportDoorProps)
	if l.Rules != nil {

		if l.Rules.AmmoMode != "" && l.Rules.AmmoMode != "disabled" || l.Rules.PatrolDistance < 0 {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Invalid ammunition mode or patrol distance"))
		}
		if l.Rules.Encounter != nil {
			if err := l.Rules.Encounter.Validate(entity_types); err != nil {
				errs = append(errs, err)
			}
		}

	}
	for _, e := range l.Entities {

		addID("entity", e.ID)
		if e.Type == "" {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q has no type", e.ID))
		} else if registry != nil {
			if registry.Has(e.Type) == false {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q has unknown type %q", e.ID, e.Type))
			} else if props, err := registry.Decode(e.Type, e.Properties); err != nil {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q properties: %w", e.ID, err))
			} else {

				if td, ok := props.(TransportDoorProps); ok == true {
					transport_props[e.ID] = td
				}
				if err := validateEntity(e, props, entity_types); err != nil {
					errs = append(errs, err)
				}

			}
		}
		if e.Transform.IsFinite() == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q transform is not finite", e.ID))
		} else if GridVec3World(e.Transform.Position) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q position %v is not on the %.2fm grid", e.ID, e.Transform.Position, GridSize))
		}

	}
	script_i_ds := make(map[string]bool, len(l.Scripts))
	for _, spec := range l.Scripts {

		if spec.ID == "" {

			errs = append(errs, errors.New("script has empty id"))
			continue

		}
		if script_i_ds[spec.ID] == true {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: Duplicate script id %q", spec.ID))
			continue

		}
		script_i_ds[spec.ID] = true
		var parsed struct {
			ID string `json:"id"`
		}
		if len(spec.Module) == 0 || json.Unmarshal(spec.Module, &parsed) != nil {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Script %q module is not valid JSON", spec.ID))
		} else if parsed.ID != spec.ID {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Script %q module id is %q", spec.ID, parsed.ID))
		}

	}
	for _, e := range l.Entities {
		if e.Script != "" && script_i_ds[e.Script] == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Entity %q references missing script %q", e.ID, e.Script))
		}
	}
	objective_i_ds := make(map[string]bool, len(l.Objectives))
	for _, objective := range l.Objectives {

		if objective.ID == "" {

			errs = append(errs, errors.New("objective has empty id"))
			continue

		}
		if objective_i_ds[objective.ID] == true {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: Duplicate objective id %q", objective.ID))
			continue

		}
		objective_i_ds[objective.ID] = true

	}
	if l.EffectiveMode() == ModeCampaign {

		keen_spawns := 0
		for _, e := range l.Entities {
			if e.Type == "keen_spawn" {
				keen_spawns++
			}
		}
		if keen_spawns > 1 {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Campaign mode supports one keen_spawn, got %d", keen_spawns))
		}

	}
	for id, props := range transport_props {

		if props.Link == "" || props.Link == id {
			continue
		}
		target, ok := transport_props[props.Link]
		if ok && target.ExitPosition == nil {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Transport door %q links to %q, which has no exit_position", id, props.Link))
		}

	}

	for _, tile := range l.Tiles {

		addID("tile", tile.ID)
		if ValidTileKind(tile.Kind) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Tile %q has unknown kind %q", tile.ID, tile.Kind))
		}
		if tile.Variant != "" && resolver != nil {

			styles, ok := resolver.(interface{ TileStyle(string) assets.Style })
			if ok == false {

				errs = append(errs, fmt.Errorf("levels.Level.Validate: Cannot resolve tile variants for %q", l.Style))
				continue

			}
			id, err := TileVariantMesh(styles.TileStyle(l.Style), tile)
			if err != nil {
				errs = append(errs, err)
			} else if resolver.HasMesh(string(id)) == false {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: Tile %q references missing mesh %q", tile.ID, id))
			}

		}
		if tile.Position.IsFinite() == false || GridVec3World(tile.Position) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Tile %q position %v is not on the %.2fm grid", tile.ID, tile.Position, GridSize))
		}
		if tile.Rotation.IsFinite() == false || GridRotationY(tile.Rotation[1]) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Tile %q rotation %v must use 90 degree steps", tile.ID, tile.Rotation))
		}
		if tile.Kind == TileLight {
			if tile.Light == nil {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: Light tile %q is missing light config", tile.ID))
			} else {

				l := tile.Light
				if ValidLightType(l.Type) == false {
					errs = append(errs, fmt.Errorf("levels.Level.Validate: Light tile %q has unknown light type %q", tile.ID, l.Type))
				}
				if l.Color.IsFinite() == false || l.Color[0] < 0 || l.Color[1] < 0 || l.Color[2] < 0 {
					errs = append(errs, fmt.Errorf("levels.Level.Validate: Light tile %q has invalid color %v", tile.ID, l.Color))
				}
				if math.IsNaN(float64(l.Intensity)) || math.IsInf(float64(l.Intensity), 0) || l.Intensity < 0 {
					errs = append(errs, fmt.Errorf("levels.Level.Validate: Light tile %q has invalid intensity %v", tile.ID, l.Intensity))
				}
				if l.Range <= 0 || GridWorld(l.Range) == false {
					errs = append(errs, fmt.Errorf("levels.Level.Validate: Light tile %q range %v must be a positive %.2fm grid multiple", tile.ID, l.Range, GridSize))
				}

			}
		} else if tile.Light != nil {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Tile %q has light config but kind %q is not a light tile", tile.ID, tile.Kind))
		}

	}

	for _, light := range l.Lights {

		addID("light", light.ID)
		if light.Transform.IsFinite() == false || light.Color.IsFinite() == false {

			errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q has non-finite values", light.ID))
			continue

		}
		if GridVec3World(light.Transform.Position) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q position %v is not on the %.2fm grid", light.ID, light.Transform.Position, GridSize))
		}
		switch light.Type {

		case LightDirectional:
			// Direction is derived from the transform rotation.

		case LightPoint, LightSpot:
			if light.Range <= 0 || math.IsNaN(float64(light.Range)) || math.IsInf(float64(light.Range), 0) {
				errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q has invalid range", light.ID))
			}
			if light.Type == LightSpot {
				if light.InnerCone < 0 || light.OuterCone <= light.InnerCone || light.OuterCone > 180 {
					errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q has invalid cone angles", light.ID))
				}
			}

		default:
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q has unknown type %q", light.ID, light.Type))

		}
		if light.Intensity < 0 {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Light %q has negative intensity", light.ID))
		}

	}

	for _, t := range l.Triggers {

		addID("trigger", t.ID)
		if t.Type == "" {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Trigger %q has no type", t.ID))
		}
		if t.Transform.IsFinite() == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Trigger %q transform is not finite", t.ID))
		} else if GridVec3World(t.Transform.Position) == false {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Trigger %q position %v is not on the %.2fm grid", t.ID, t.Transform.Position, GridSize))
		}
		if t.Size == nil && t.Radius <= 0 {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Trigger %q has neither size nor positive radius", t.ID))
		}
		if t.Size != nil && (t.Size.IsFinite() == false || t.Size.Vector().X < 0 || t.Size.Vector().Y < 0 || t.Size.Vector().Z < 0) {
			errs = append(errs, fmt.Errorf("levels.Level.Validate: Trigger %q size is invalid", t.ID))
		}

	}
	return errors.Join(errs...)

}

// EffectiveMode returns the declared level mode, inferring arena when omitted.
func (l *Level) EffectiveMode() Mode {

	if l == nil {

		return ModeArena
	}

	if l.Mode == "" {
		return ModeArena
	} else {
		return l.Mode
	}

}
