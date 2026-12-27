package levels

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

func Load(data []byte, resolver AssetResolver, registry *Registry) (*Level, error) {
	var level Level
	if err := json.Unmarshal(data, &level); err != nil {
		return nil, fmt.Errorf("decode level: %w", err)
	}
	if err := level.Validate(resolver, registry); err != nil {
		return nil, err
	}
	return &level, nil
}

func (l *Level) Validate(resolver AssetResolver, registry *Registry) error {
	if l == nil {
		return errors.New("nil level")
	}
	var errs []error
	if l.FormatVersion != FormatVersion {
		errs = append(errs, fmt.Errorf("unsupported level format version %d (want %d)", l.FormatVersion, FormatVersion))
	}
	if l.ID == "" {
		errs = append(errs, errors.New("level id is empty"))
	}
	if l.Name == "" {
		errs = append(errs, errors.New("level name is empty"))
	}
	if l.Style == "" {
		errs = append(errs, errors.New("level style is empty"))
	} else if resolver != nil && !resolver.HasStyle(l.Style) {
		errs = append(errs, fmt.Errorf("level references missing style %q", l.Style))
	}
	if !l.Spawn.Position.IsFinite() || !l.Spawn.Rotation.IsFinite() {
		errs = append(errs, errors.New("spawn transform is not finite"))
	} else if !GridVec3World(l.Spawn.Position) {
		errs = append(errs, fmt.Errorf("spawn position %v is not on the %.2fm grid", l.Spawn.Position, GridSize))
	}
	if !l.Environment.Ambient.IsFinite() {
		errs = append(errs, errors.New("ambient color is not finite"))
	}
	if l.Environment.Sun != nil {
		if !l.Environment.Sun.Direction.IsFinite() || l.Environment.Sun.Direction.Vector().LengthSquared() < 1e-8 {
			errs = append(errs, errors.New("sun direction is invalid"))
		}
		if !l.Environment.Sun.Color.IsFinite() || l.Environment.Sun.Intensity < 0 {
			errs = append(errs, errors.New("sun color/intensity is invalid"))
		}
	}
	if l.Environment.Fog != nil {
		if !l.Environment.Fog.Color.IsFinite() || l.Environment.Fog.Start < 0 || l.Environment.Fog.End <= l.Environment.Fog.Start {
			errs = append(errs, errors.New("fog range is invalid"))
		}
	}
	if l.Mode != "" && !ValidMode(l.Mode) {
		errs = append(errs, fmt.Errorf("level mode %q is invalid (want %q, %q, or %q)", l.Mode, ModeArena, ModeCoop, ModeCampaign))
	}
	if l.View != nil {
		if l.View.Default != "" && !ValidViewMode(l.View.Default) {
			errs = append(errs, fmt.Errorf("view.default %q is invalid", l.View.Default))
		}
		for _, allowed := range l.View.Allowed {
			if !ValidViewMode(allowed) {
				errs = append(errs, fmt.Errorf("view.allowed contains invalid mode %q", allowed))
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
			if !found {
				errs = append(errs, fmt.Errorf("view.default %q is not listed in view.allowed", l.View.Default))
			}
		}
	}
	if l.Rules == nil {
		errs = append(errs, errors.New("rules block is required"))
	} else {
		switch l.Rules.Runtime {
		case RuntimeSession:
		default:
			errs = append(errs, fmt.Errorf("rules.runtime %q is invalid (want %q)", l.Rules.Runtime, RuntimeSession))
		}
		if l.Rules.SpawnProtection != nil && (!finite32(*l.Rules.SpawnProtection) || *l.Rules.SpawnProtection < 0) {
			errs = append(errs, fmt.Errorf("rules.spawn_protection must be a finite non-negative number"))
		}
	}

	seen := make(map[string]string)
	addID := func(kind, id string) {
		if id == "" {
			errs = append(errs, fmt.Errorf("%s has empty id", kind))
			return
		}
		if prev, ok := seen[id]; ok {
			errs = append(errs, fmt.Errorf("duplicate id %q used by %s and %s", id, prev, kind))
			return
		}
		seen[id] = kind
	}

	for i, g := range l.Geometry {
		addID("geometry", g.ID)
		if !g.Transform.IsFinite() {
			errs = append(errs, fmt.Errorf("geometry %q transform is not finite", g.ID))
			continue
		}
		if !GridVec3World(g.Transform.Position) {
			errs = append(errs, fmt.Errorf("geometry %q position %v is not on the %.2fm grid", g.ID, g.Transform.Position, GridSize))
		}
		if g.Transform.Scale != nil {
			for _, sc := range *g.Transform.Scale {
				if !GridWorld(sc) || sc == 0 {
					errs = append(errs, fmt.Errorf("geometry %q scale %v is not an integer grid scale", g.ID, *g.Transform.Scale))
					break
				}
			}
		}
		if g.Mesh == "" {
			errs = append(errs, fmt.Errorf("geometry %q has no mesh", g.ID))
		} else if resolver != nil && !resolver.HasMesh(g.Mesh) {
			errs = append(errs, fmt.Errorf("geometry %q references missing mesh %q", g.ID, g.Mesh))
		}
		if g.Collision != "" && resolver != nil && !resolver.HasMesh(g.Collision) {
			errs = append(errs, fmt.Errorf("geometry %q references missing collision mesh %q", g.ID, g.Collision))
		}
		_ = i
	}

	entityTypes := make(map[string]string, len(l.Entities))
	for _, e := range l.Entities {
		entityTypes[e.ID] = e.Type
	}
	transportProps := make(map[string]TransportDoorProps)
	for _, e := range l.Entities {
		addID("entity", e.ID)
		if e.Type == "" {
			errs = append(errs, fmt.Errorf("entity %q has no type", e.ID))
		} else if registry != nil {
			if !registry.Has(e.Type) {
				errs = append(errs, fmt.Errorf("entity %q has unknown type %q", e.ID, e.Type))
			} else if props, err := registry.Decode(e.Type, e.Properties); err != nil {
				errs = append(errs, fmt.Errorf("entity %q properties: %w", e.ID, err))
			} else {
				if td, ok := props.(TransportDoorProps); ok {
					transportProps[e.ID] = td
				}
				if err := validateEntity(e, props, entityTypes); err != nil {
					errs = append(errs, err)
				}
			}
		}
		if !e.Transform.IsFinite() {
			errs = append(errs, fmt.Errorf("entity %q transform is not finite", e.ID))
		} else if !GridVec3World(e.Transform.Position) {
			errs = append(errs, fmt.Errorf("entity %q position %v is not on the %.2fm grid", e.ID, e.Transform.Position, GridSize))
		}
	}
	scriptIDs := make(map[string]bool, len(l.Scripts))
	for _, spec := range l.Scripts {
		if spec.ID == "" {
			errs = append(errs, errors.New("script has empty id"))
			continue
		}
		if scriptIDs[spec.ID] {
			errs = append(errs, fmt.Errorf("duplicate script id %q", spec.ID))
			continue
		}
		scriptIDs[spec.ID] = true
		var parsed struct {
			ID string `json:"id"`
		}
		if len(spec.Module) == 0 || json.Unmarshal(spec.Module, &parsed) != nil {
			errs = append(errs, fmt.Errorf("script %q module is not valid JSON", spec.ID))
		} else if parsed.ID != spec.ID {
			errs = append(errs, fmt.Errorf("script %q module id is %q", spec.ID, parsed.ID))
		}
	}
	for _, e := range l.Entities {
		if e.Script != "" && !scriptIDs[e.Script] {
			errs = append(errs, fmt.Errorf("entity %q references missing script %q", e.ID, e.Script))
		}
	}
	objectiveIDs := make(map[string]bool, len(l.Objectives))
	for _, objective := range l.Objectives {
		if objective.ID == "" {
			errs = append(errs, errors.New("objective has empty id"))
			continue
		}
		if objectiveIDs[objective.ID] {
			errs = append(errs, fmt.Errorf("duplicate objective id %q", objective.ID))
			continue
		}
		objectiveIDs[objective.ID] = true
	}
	if l.EffectiveMode() == ModeCampaign {
		keenSpawns := 0
		for _, e := range l.Entities {
			if e.Type == "keen_spawn" {
				keenSpawns++
			}
		}
		if keenSpawns > 1 {
			errs = append(errs, fmt.Errorf("campaign mode supports one keen_spawn, got %d", keenSpawns))
		}
	}
	for id, props := range transportProps {
		if props.Link == "" || props.Link == id {
			continue
		}
		target, ok := transportProps[props.Link]
		if ok && target.ExitPosition == nil {
			errs = append(errs, fmt.Errorf("transport door %q links to %q, which has no exit_position", id, props.Link))
		}
	}

	for _, tile := range l.Tiles {
		addID("tile", tile.ID)
		if !ValidTileKind(tile.Kind) {
			errs = append(errs, fmt.Errorf("tile %q has unknown kind %q", tile.ID, tile.Kind))
		}
		if !tile.Position.IsFinite() || !GridVec3World(tile.Position) {
			errs = append(errs, fmt.Errorf("tile %q position %v is not on the %.2fm grid", tile.ID, tile.Position, GridSize))
		}
		if !tile.Rotation.IsFinite() || !GridRotationY(tile.Rotation[1]) {
			errs = append(errs, fmt.Errorf("tile %q rotation %v must use 90 degree steps", tile.ID, tile.Rotation))
		}
		if tile.Kind == TileLight {
			if tile.Light == nil {
				errs = append(errs, fmt.Errorf("light tile %q is missing light config", tile.ID))
			} else {
				l := tile.Light
				if !ValidLightType(l.Type) {
					errs = append(errs, fmt.Errorf("light tile %q has unknown light type %q", tile.ID, l.Type))
				}
				if !l.Color.IsFinite() || l.Color[0] < 0 || l.Color[1] < 0 || l.Color[2] < 0 {
					errs = append(errs, fmt.Errorf("light tile %q has invalid color %v", tile.ID, l.Color))
				}
				if math.IsNaN(float64(l.Intensity)) || math.IsInf(float64(l.Intensity), 0) || l.Intensity < 0 {
					errs = append(errs, fmt.Errorf("light tile %q has invalid intensity %v", tile.ID, l.Intensity))
				}
				if l.Range <= 0 || !GridWorld(l.Range) {
					errs = append(errs, fmt.Errorf("light tile %q range %v must be a positive %.2fm grid multiple", tile.ID, l.Range, GridSize))
				}
			}
		} else if tile.Light != nil {
			errs = append(errs, fmt.Errorf("tile %q has light config but kind %q is not a light tile", tile.ID, tile.Kind))
		}
	}

	for _, light := range l.Lights {
		addID("light", light.ID)
		if !light.Transform.IsFinite() || !light.Color.IsFinite() {
			errs = append(errs, fmt.Errorf("light %q has non-finite values", light.ID))
			continue
		}
		if !GridVec3World(light.Transform.Position) {
			errs = append(errs, fmt.Errorf("light %q position %v is not on the %.2fm grid", light.ID, light.Transform.Position, GridSize))
		}
		switch light.Type {
		case LightDirectional:
			// Direction is derived from the transform rotation.
		case LightPoint, LightSpot:
			if light.Range <= 0 || math.IsNaN(float64(light.Range)) || math.IsInf(float64(light.Range), 0) {
				errs = append(errs, fmt.Errorf("light %q has invalid range", light.ID))
			}
			if light.Type == LightSpot {
				if light.InnerCone < 0 || light.OuterCone <= light.InnerCone || light.OuterCone > 180 {
					errs = append(errs, fmt.Errorf("light %q has invalid cone angles", light.ID))
				}
			}
		default:
			errs = append(errs, fmt.Errorf("light %q has unknown type %q", light.ID, light.Type))
		}
		if light.Intensity < 0 {
			errs = append(errs, fmt.Errorf("light %q has negative intensity", light.ID))
		}
	}

	for _, t := range l.Triggers {
		addID("trigger", t.ID)
		if t.Type == "" {
			errs = append(errs, fmt.Errorf("trigger %q has no type", t.ID))
		}
		if !t.Transform.IsFinite() {
			errs = append(errs, fmt.Errorf("trigger %q transform is not finite", t.ID))
		} else if !GridVec3World(t.Transform.Position) {
			errs = append(errs, fmt.Errorf("trigger %q position %v is not on the %.2fm grid", t.ID, t.Transform.Position, GridSize))
		}
		if t.Size == nil && t.Radius <= 0 {
			errs = append(errs, fmt.Errorf("trigger %q has neither size nor positive radius", t.ID))
		}
		if t.Size != nil && (!t.Size.IsFinite() || t.Size.Vector().X < 0 || t.Size.Vector().Y < 0 || t.Size.Vector().Z < 0) {
			errs = append(errs, fmt.Errorf("trigger %q size is invalid", t.ID))
		}
	}
	return errors.Join(errs...)
}

func validateEntity(e EntitySpec, props any, entityTypes map[string]string) error {
	var errs []error
	switch p := props.(type) {
	case SpawnProps:
		if p.Slot < 0 || p.Slot > 4 {
			errs = append(errs, fmt.Errorf("entity %q spawn slot %d is out of range 1..4", e.ID, p.Slot))
		}
	case CheckpointProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
	case ExitProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
	case SublevelDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.TargetLevel == "" {
			errs = append(errs, fmt.Errorf("sublevel door %q has no target_level", e.ID))
		}
	case TransportDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.Cooldown < 0 {
			errs = append(errs, fmt.Errorf("transport door %q has negative cooldown", e.ID))
		}
		hasLink := p.Link != ""
		hasTarget := p.TargetPosition != nil
		if hasLink && hasTarget {
			errs = append(errs, fmt.Errorf("transport door %q cannot set both link and target_position", e.ID))
		}
		if !hasLink && !hasTarget {
			errs = append(errs, fmt.Errorf("transport door %q needs a link or target_position", e.ID))
		}
		if p.ExitPosition != nil && (!p.ExitPosition.IsFinite() || !GridVec3World(*p.ExitPosition)) {
			errs = append(errs, fmt.Errorf("transport door %q exit_position %v is not on the %.2fm grid", e.ID, *p.ExitPosition, GridSize))
		}
		if p.ExitRotation != nil && !p.ExitRotation.IsFinite() {
			errs = append(errs, fmt.Errorf("transport door %q exit_rotation is not finite", e.ID))
		}
		if hasLink {
			if p.Link == e.ID {
				errs = append(errs, fmt.Errorf("transport door %q links to itself", e.ID))
			} else if targetType, ok := entityTypes[p.Link]; !ok {
				errs = append(errs, fmt.Errorf("transport door %q links to missing entity %q", e.ID, p.Link))
			} else if targetType != "transport_door" {
				errs = append(errs, fmt.Errorf("transport door %q links to %s %q, want transport_door", e.ID, targetType, p.Link))
			}
		}
		if hasTarget && (!p.TargetPosition.IsFinite() || !GridVec3World(*p.TargetPosition)) {
			errs = append(errs, fmt.Errorf("transport door %q target_position %v is not on the %.2fm grid", e.ID, *p.TargetPosition, GridSize))
		}
		if p.TargetRotation != nil && !p.TargetRotation.IsFinite() {
			errs = append(errs, fmt.Errorf("transport door %q target_rotation is not finite", e.ID))
		}
	case KeyDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if !ValidKeyColor(p.Key) {
			errs = append(errs, fmt.Errorf("key door %q has invalid key color %q", e.ID, p.Key))
		}
	case SwitchProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.Link == "" {
			errs = append(errs, fmt.Errorf("switch %q has no link", e.ID))
		} else if p.Link == e.ID {
			errs = append(errs, fmt.Errorf("switch %q links to itself", e.ID))
		} else if targetType, ok := entityTypes[p.Link]; !ok {
			errs = append(errs, fmt.Errorf("switch %q links to missing entity %q", e.ID, p.Link))
		} else if targetType != "key_door" && targetType != "elevator" {
			errs = append(errs, fmt.Errorf("switch %q links to %s %q, want key_door or elevator", e.ID, targetType, p.Link))
		}
		if p.Cooldown < 0 {
			errs = append(errs, fmt.Errorf("switch %q has negative cooldown", e.ID))
		}
	case ElevatorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if len(p.Path) == 0 {
			if !p.TargetPosition.IsFinite() || !GridVec3World(p.TargetPosition) {
				errs = append(errs, fmt.Errorf("elevator %q target_position %v is not on the %.2fm grid", e.ID, p.TargetPosition, GridSize))
			}
		}
		for i, wp := range p.Path {
			if !wp.Position.IsFinite() || !GridVec3World(wp.Position) {
				errs = append(errs, fmt.Errorf("elevator %q path[%d] position %v is not on the %.2fm grid", e.ID, i, wp.Position, GridSize))
			}
			if wp.Wait < 0 || math.IsNaN(float64(wp.Wait)) || math.IsInf(float64(wp.Wait), 0) {
				errs = append(errs, fmt.Errorf("elevator %q path[%d] has invalid wait %v", e.ID, i, wp.Wait))
			}
		}
		switch p.Activation {
		case "", ElevatorActivationRider, ElevatorActivationSwitch, ElevatorActivationAuto:
		default:
			errs = append(errs, fmt.Errorf("elevator %q has unknown activation %q", e.ID, p.Activation))
		}
		switch p.Mode {
		case "", ElevatorModePingPong, ElevatorModeLoop:
		default:
			errs = append(errs, fmt.Errorf("elevator %q has unknown mode %q", e.ID, p.Mode))
		}
		if p.Speed < 0 || math.IsNaN(float64(p.Speed)) || math.IsInf(float64(p.Speed), 0) {
			errs = append(errs, fmt.Errorf("elevator %q has invalid speed %v", e.ID, p.Speed))
		}
		if p.Wait < 0 || math.IsNaN(float64(p.Wait)) || math.IsInf(float64(p.Wait), 0) {
			errs = append(errs, fmt.Errorf("elevator %q has invalid wait %v", e.ID, p.Wait))
		}
	}
	return errors.Join(errs...)
}
