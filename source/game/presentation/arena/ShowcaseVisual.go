package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/session"
import "gokeen/levels"
import "math"

// ShowcaseVisual owns one display-only character visual.
type ShowcaseVisual struct {
	Visual  *Visual
	Actor   *session.Actor
	Kind    session.ActorKind
	State   string
	Scales  Scales
	Elapsed float32
}

// NewShowcaseVisual creates the display-only visual for one showcase entity.
func NewShowcaseVisual(store *assets.Store, renderer *vulkan.Renderer, scales Scales, spec ShowcaseSpec) (*ShowcaseVisual, error) {

	actor := &session.Actor{
		Kind:     spec.Kind,
		Alive:    true,
		Grounded: true,
		Position: spec.Position,
		Yaw:      spec.Yaw,
	}
	visual, err := NewVisual(store, renderer, actor, false, scales)
	if err == nil {

		state := spec.State
		if state == "" {
			state = defaultShowcaseState(spec.Kind)
		}
		sc := &ShowcaseVisual{
			Visual: visual, Actor: actor, Kind: spec.Kind, State: state,
			Scales: scales, Elapsed: spec.Phase,
		}
		if sc.Kind == session.KindKeen {

			sc.Actor.Alive = state != "die"
			sc.applyKeenState(0)

		} else {

			sc.applyEnemyState(spec.Phase)

		}
		return sc, nil

	} else {
		return nil, err
	}

}

// ActorRef returns the display actor driven by this showcase visual.
func (s *ShowcaseVisual) ActorRef() *session.Actor {

	if s == nil {
		return nil
	}
	return s.Actor

}

func (s *ShowcaseVisual) applyKeenState(dt float32) {

	a := s.Actor
	v := s.Visual
	a.Velocity = maths.Vec3{}
	switch s.State {

	case levels.StateWalk:
		a.Alive = true
		a.Grounded = true
		forward_x := float32(math.Sin(float64(a.Yaw)))
		forward_z := -float32(math.Cos(float64(a.Yaw)))
		a.Velocity = maths.V3(forward_x*2.4, 0, forward_z*2.4)

	case levels.StateJump:
		a.Alive = true
		a.Grounded = false
		a.Velocity = maths.V3(0, 3.0+2.5*float32(math.Sin(float64(s.Elapsed)*4.0)), 0)

	case levels.StateAttack:
		a.Alive = true
		a.Grounded = true
		phase := float32(math.Mod(float64(s.Elapsed), 0.45))
		if phase < 0.12 {

			v.fireTtl = 0.16

		} else {

			v.fireTtl = 0

		}

	case levels.StateDie:
		a.Alive = false
		a.Grounded = true

	default:
		a.Alive = true
		a.Grounded = true
		v.fireTtl = 0

	}
	if dt > 0 {
		updateKeenVisual(v, s.Scales.KeenScale, s.Scales.KeenOffsetY, dt)
	}

}

func (s *ShowcaseVisual) applyEnemyState(phase float32) {

	v := s.Visual
	var inst *vulkan.SkinnedInstance
	scale := float32(1)
	offset := float32(0)
	switch s.Kind {

	case session.KindYorp:
		inst = v.yorp
		scale, offset = s.Scales.YorpScale, s.Scales.YorpOffsetY

	case session.KindRobot:
		inst = v.robot
		scale, offset = s.Scales.RobotScale, s.Scales.RobotOffset
	case session.KindGarg:
		inst = v.garg
		scale, offset = s.Scales.GargScale, s.Scales.GargOffsetY

	case session.KindVorticonGuard, session.KindVorticonGrunt, session.KindVorticonNinja, session.KindVorticonWoman:
		inst = v.vorticon
		scale, offset = s.Scales.VorticonScale, s.Scales.VorticonOffset

	}
	if inst != nil {

		inst.ClearLocalPose()
		inst.SetPaused(false)
		inst.SetClip(s.State)
		if phase > 0 {
			inst.Update(phase)
		}
		rot := actorVisualRotation(s.Actor)
		model := maths.M4Translate(s.Actor.Position.Add(maths.V3(0, offset, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		inst.SetTransform(model)

	}

}

// Update advances the display animation.
func (s *ShowcaseVisual) Update(dt float32) {

	if s == nil || s.Actor == nil || s.Visual == nil {
		return
	}
	s.Elapsed += dt
	if s.Kind == session.KindKeen {

		s.applyKeenState(dt)
		return

	} else {

		s.applyEnemyState(dt)
	}
}
