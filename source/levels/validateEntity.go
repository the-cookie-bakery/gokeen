package levels

import "errors"
import "fmt"
import "math"

func validateEntity(e EntitySpec, props any, entity_types map[string]string) error {

	var errs []error
	switch p := props.(type) {

	case SpawnProps:
		if p.Slot < 0 || p.Slot > 4 {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Entity %q spawn slot %d is out of range 1..4", e.ID, p.Slot))
		}

	case ShowcaseProps:
		if ValidShowcaseKind(p.Kind) == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Showcase %q has invalid kind %q", e.ID, p.Kind))
		} else if ValidShowcaseState(p.Kind, p.State) == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Showcase %q has invalid state %q for kind %q", e.ID, p.State, p.Kind))
		}
		if math.IsNaN(float64(p.Phase)) || math.IsInf(float64(p.Phase), 0) || p.Phase < 0 {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Showcase %q has invalid phase %v", e.ID, p.Phase))
		}

	case CheckpointProps:
		validateVolume(p.VolumeProps, e.ID, &errs)

	case ExitProps:
		validateVolume(p.VolumeProps, e.ID, &errs)

	case SublevelDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.TargetLevel == "" {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Sublevel door %q has no target_level", e.ID))
		}

	case TransportDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.Cooldown < 0 {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q has negative cooldown", e.ID))
		}
		has_link := p.Link != ""
		has_target := p.TargetPosition != nil
		if has_link && has_target {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q cannot set both link and target_position", e.ID))
		}
		if has_link == false && has_target == false && p.ExitPosition == nil {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q needs a link, target_position, or exit_position", e.ID))
		}
		if p.ExitPosition != nil && (p.ExitPosition.IsFinite() == false || GridVec3World(*p.ExitPosition) == false) {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q exit_position %v is not on the %.2fm grid", e.ID, *p.ExitPosition, GridSize))
		}
		if p.ExitRotation != nil && p.ExitRotation.IsFinite() == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q exit_rotation is not finite", e.ID))
		}
		if has_link == true {
			if p.Link == e.ID {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q links to itself", e.ID))
			} else if target_type, ok := entity_types[p.Link]; ok == false {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q links to missing entity %q", e.ID, p.Link))
			} else if target_type != "transport_door" {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q links to %s %q, want transport_door", e.ID, target_type, p.Link))
			}
		}
		if has_target && (p.TargetPosition.IsFinite() == false || GridVec3World(*p.TargetPosition) == false) {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q target_position %v is not on the %.2fm grid", e.ID, *p.TargetPosition, GridSize))
		}
		if p.TargetRotation != nil && p.TargetRotation.IsFinite() == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Transport door %q target_rotation is not finite", e.ID))
		}

	case KeyDoorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if ValidKeyColor(p.Key) == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Key door %q has invalid key %q (want A-H or yellow/red/green/blue/magenta/orange/brown/cyan)", e.ID, p.Key))
		}

	case SwitchProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if p.Link == "" {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Switch %q has no link", e.ID))
		} else if p.Link == e.ID {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Switch %q links to itself", e.ID))
		} else if target_type, ok := entity_types[p.Link]; ok == false {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Switch %q links to missing entity %q", e.ID, p.Link))
		} else if target_type != "key_door" && target_type != "elevator" {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Switch %q links to %s %q, want key_door or elevator", e.ID, target_type, p.Link))
		}
		if p.Cooldown < 0 {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Switch %q has negative cooldown", e.ID))
		}

	case ElevatorProps:
		validateVolume(p.VolumeProps, e.ID, &errs)
		if len(p.Path) == 0 {
			if p.TargetPosition.IsFinite() == false || GridVec3World(p.TargetPosition) == false {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q target_position %v is not on the %.2fm grid", e.ID, p.TargetPosition, GridSize))
			}
		}
		for i, wp := range p.Path {

			if wp.Position.IsFinite() == false || GridVec3World(wp.Position) == false {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q path[%d] position %v is not on the %.2fm grid", e.ID, i, wp.Position, GridSize))
			}
			if wp.Wait < 0 || math.IsNaN(float64(wp.Wait)) || math.IsInf(float64(wp.Wait), 0) {
				errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q path[%d] has invalid wait %v", e.ID, i, wp.Wait))
			}

		}
		switch p.Activation {

		case "", ElevatorActivationRider, ElevatorActivationSwitch, ElevatorActivationAuto:

		default:
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q has unknown activation %q", e.ID, p.Activation))

		}
		switch p.Mode {

		case "", ElevatorModePingPong, ElevatorModeLoop:

		default:
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q has unknown mode %q", e.ID, p.Mode))

		}
		if p.Speed < 0 || math.IsNaN(float64(p.Speed)) || math.IsInf(float64(p.Speed), 0) {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q has invalid speed %v", e.ID, p.Speed))
		}
		if p.Wait < 0 || math.IsNaN(float64(p.Wait)) || math.IsInf(float64(p.Wait), 0) {
			errs = append(errs, fmt.Errorf("levels.ValidateEntity: Elevator %q has invalid wait %v", e.ID, p.Wait))
		}

	}
	return errors.Join(errs...)

}
