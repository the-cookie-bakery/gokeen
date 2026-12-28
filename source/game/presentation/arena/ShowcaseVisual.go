package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/session"
import "gokeen/levels"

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
		sc.Actor.Alive = state != levels.StateDie && state != levels.StateDead
		sc.applyState(spec.Phase)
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

func (s *ShowcaseVisual) applyState(phase float32) {

	v := s.Visual
	var inst *vulkan.SkinnedInstance
	scale := float32(1)
	offset := float32(0)
	switch s.Kind {

	case session.KindKeen:
		inst = v.keen
		scale, offset = s.Scales.KeenScale, s.Scales.KeenOffsetY

	case session.KindYorp:
		inst = v.yorp
		scale, offset = s.Scales.YorpScale, s.Scales.YorpOffsetY

	case session.KindRobot:
		inst = v.robot
		scale, offset = s.Scales.RobotScale, s.Scales.RobotOffset

	case session.KindGarg:
		inst = v.garg
		scale, offset = s.Scales.GargScale, s.Scales.GargOffsetY

	case session.KindVorticonGuard, session.KindVorticonGrunt, session.KindVorticonNinja, session.KindVorticonWoman, session.KindVorticonElder:
		inst = v.vorticon
		scale, offset = s.Scales.VorticonScale, s.Scales.VorticonOffset

	}
	if inst != nil {

		inst.ClearLocalPose()
		inst.SetPaused(false)
		inst.SetClip(s.State)
		inst.Update(phase)
		rot := actorVisualRotation(s.Actor)
		model := maths.M4Translate(s.Actor.Position.Add(maths.V3(0, offset, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		inst.SetTransform(model)
		if s.Kind == session.KindKeen {

			hurt := s.State == levels.StateHurt
			v.placeKeenGun(model, hurt || s.State == levels.StateAim || s.State == levels.StateAttack, hurt)

		}

	}

}

// Update advances the display animation.
func (s *ShowcaseVisual) Update(dt float32) {

	if s == nil || s.Actor == nil || s.Visual == nil {
		return
	}
	s.Elapsed += dt
	s.applyState(dt)

}
