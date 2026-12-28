package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// Barrel tips in bind space. Blender (X, -Y, Z) maps to engine (X, Z, -Y)
// before the actor's yaw/offset and mesh scale are applied.
var (
	vorticonMuzzleBind = maths.V3(-0.36, 1.238, 0.72)
	robotMuzzleBind    = maths.V3(-0.339, 1.12, 0.72)
)

// MuzzleResolver finds the world-space gun origin for a firing actor.
// World effects use the actual placed weapon even for the local player, so
// shots seen through portals match the visible character and pistol.
type MuzzleResolver struct {
	VisualOf func(session.ActorID) *Visual
}

// Resolve returns the muzzle origin for a shot or plasma bolt.
func (r MuzzleResolver) Resolve(ev session.Event) (maths.Vec3, bool) {

	if r.VisualOf != nil {
		if v := r.VisualOf(ev.Actor); v != nil {
			return v.MuzzlePosition()
		}
	}
	return maths.Vec3{}, false

}
