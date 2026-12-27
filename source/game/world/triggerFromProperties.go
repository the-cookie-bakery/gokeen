package world

import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "gokeen/levels"

// triggerFromProperties derives a gameplay trigger volume from common
// properties without coupling prefabs to session internals.
func triggerFromProperties(position maths.Vec3, properties any) (components.TriggerVolume, bool) {
	switch props := properties.(type) {

	case levels.CheckpointProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.ExitProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.SublevelDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.TransportDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.KeyDoorProps:
		size, radius := props.ResolveVolume(levels.Vec3{1, 3, 1})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.SwitchProps:
		size, radius := props.ResolveVolume(levels.Vec3{1, 2, 1})
		return components.TriggerVolume{
			Center: position.Add(props.OffsetVector().Vector()),
			Size:   size.Vector(),
			Radius: radius,
		}, true

	case levels.PickupProps:
		return components.TriggerVolume{
			Center: position,
			Radius: 1.5,
		}, true

	default:
		return components.TriggerVolume{}, false

	}
}
