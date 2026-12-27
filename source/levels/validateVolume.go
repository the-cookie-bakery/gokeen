package levels

import "fmt"

func validateVolume(props VolumeProps, entityID string, errs *[]error) {

	if props.Radius < 0 {
		*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q has negative trigger radius", entityID))
	}
	if props.Radius > 0 && props.Size != nil {
		*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q sets both trigger size and radius", entityID))
	}
	if props.Radius > 0 && (GridWorld(props.Radius) == false || props.Radius == 0) {
		*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q trigger radius %v is not on the %.2fm grid", entityID, props.Radius, GridSize))
	}
	if props.Size != nil {
		if props.Size.IsFinite() == false || props.Size[0] < 0 || props.Size[1] < 0 || props.Size[2] < 0 {
			*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q trigger size is invalid", entityID))
		} else if GridVec3World(*props.Size) == false {
			*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q trigger size %v is not on the %.2fm grid", entityID, *props.Size, GridSize))
		}
	}
	if props.Offset != nil && (props.Offset.IsFinite() == false || GridVec3World(*props.Offset) == false) {
		*errs = append(*errs, fmt.Errorf("levels.ValidateVolume: Entity %q trigger offset %v is not on the %.2fm grid", entityID, *props.Offset, GridSize))
	}

}
