package arena

import (
	"fmt"

	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/presentation"
	"gokeen/game/session"
	"gokeen/levels"
)

// Visual owns the mesh/skinned instances and animation state for one actor.
type Visual struct {
	actor          *session.Actor
	yorp           *vulkan.SkinnedInstance
	garg           *vulkan.SkinnedInstance
	vorticon       *vulkan.SkinnedInstance
	keen           *vulkan.SkinnedInstance
	gun            *vulkan.MeshInstance
	portalOnly     bool
	rig            *animations.LocomotionRig
	rigSkeleton    *animations.Skeleton
	rigClip        *animations.Clip
	deathClip      *animations.Clip
	rigTime        float32
	deadFor        float32
	dieDuration    float32
	deadExploded   bool
	explodePending bool

	// Event-driven animation impulses and presentation state.
	hitTtl            float32
	hitDir            maths.Vec3
	fireTtl           float32
	attackTtl         float32
	eyeImpulsePending bool
	zapTTL            float32
	zapPhase          float32
	zapSeed           uint64
	zapSeedSet        bool
	dissolve          float32
	mouthOpen         float32
	deathReady        bool
	deathSeed         uint64
	deathAxis         maths.Vec3
	deathStagger      float32
	deathFallDur      float32
	deathBounce       float32
	splatterStarted   bool
	splatterFor       float32
}

// Scales stores model scales and vertical offsets derived from mesh bounds.
type Scales struct {
	YorpScale      float32
	YorpOffsetY    float32
	GargScale      float32
	GargOffsetY    float32
	VorticonScale  float32
	VorticonOffset float32
	KeenScale      float32
	KeenOffsetY    float32
}

// NewScales derives visual scale/offset values from the asset pack.
func NewScales(store *assets.Store) Scales {
	var s Scales
	if store == nil {
		return s
	}
	set := func(meshID assets.MeshID, target float32) (float32, float32) {
		mesh, err := store.Mesh(meshID)
		if err != nil || mesh.Bounds.Max.Y <= mesh.Bounds.Min.Y {
			return 1, 0
		}
		scale := target / (mesh.Bounds.Max.Y - mesh.Bounds.Min.Y)
		return scale, -mesh.Bounds.Min.Y * scale
	}
	s.YorpScale, s.YorpOffsetY = set("shared/mesh/enemy/yorp", 2.0)
	s.GargScale, s.GargOffsetY = set("shared/mesh/enemy/garg", 2.9)
	s.VorticonScale, s.VorticonOffset = set("shared/mesh/enemy/vorticon", 2.4)
	mesh, err := store.Mesh("shared/mesh/character/keen_skinned")
	if err == nil {
		s.KeenScale = PlayerModelScale
		s.KeenOffsetY = -mesh.Bounds.Min.Y * s.KeenScale
	} else {
		s.KeenScale = PlayerModelScale
	}
	return s
}

// NewVisual creates the rendered actor visual for the actor kind.
func NewVisual(store *assets.Store, renderer *vulkan.Renderer, actor *session.Actor, localPortal bool, scales Scales) (*Visual, error) {
	v := &Visual{actor: actor}
	if actor == nil {
		return v, nil
	}
	switch actor.Kind {
	case session.KindKeen:
		inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/character/keen_skinned", map[string]animations.ClipID{
			"walk": "shared/clip/character/keen_walk", "shoot": "shared/clip/character/keen_shoot",
			"jump": "shared/clip/character/keen_jump", "die": "shared/clip/character/keen_die",
		})
		if err != nil {
			return nil, fmt.Errorf("add keen visual: %w", err)
		}
		inst.SetClip("walk")
		inst.SetPaused(true)
		inst.SetPortalOnly(localPortal)
		v.keen = inst
		v.portalOnly = localPortal
		attachRig(store, v, "shared/mesh/character/keen_skinned", keenRigSpec(scales.KeenScale), "")
		gunInst, err := presentation.AddMeshInstance(renderer, store, "shared/mesh/item/gun")
		if err != nil {
			return nil, fmt.Errorf("add keen gun visual: %w", err)
		}
		gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
		gunInst.SetPortalOnly(localPortal)
		v.gun = gunInst
	case session.KindYorp:
		inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/enemy/yorp", map[string]animations.ClipID{
			"walk": "shared/clip/enemy/yorp_walk", "think": "shared/clip/enemy/yorp_think",
			"think2": "shared/clip/enemy/yorp_think2", "conk": "shared/clip/enemy/yorp_conk", "die": "shared/clip/enemy/yorp_die",
		})
		if err != nil {
			return nil, fmt.Errorf("add yorp visual: %w", err)
		}
		inst.SetClip("walk")
		inst.SetPaused(true)
		v.yorp = inst
		v.dieDuration = alienDeathDuration(store, session.KindYorp)
		attachRig(store, v, "shared/mesh/enemy/yorp", yorpRigSpec(scales.YorpScale), "shared/clip/enemy/yorp_think")
	case session.KindGarg:
		inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/enemy/garg", map[string]animations.ClipID{
			"think": "shared/clip/enemy/garg_think",
			"walk":  "shared/clip/enemy/garg_walk",
			"run":   "shared/clip/enemy/garg_run",
			"die":   "shared/clip/enemy/garg_die",
			"dead":  "shared/clip/enemy/garg_dead",
		})
		if err != nil {
			return nil, fmt.Errorf("add garg visual: %w", err)
		}
		inst.SetClip("think")
		v.garg = inst
		v.dieDuration = alienDeathDuration(store, session.KindGarg)
		attachRig(store, v, "shared/mesh/enemy/garg", gargRigSpec(scales.GargScale), "shared/clip/enemy/garg_think")
	case session.KindVorticon:
		inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/enemy/vorticon", map[string]animations.ClipID{
			"idle": "shared/clip/enemy/vorticon_idle", "walk": "shared/clip/enemy/vorticon_walk",
			"run": "shared/clip/enemy/vorticon_run", "aim": "shared/clip/enemy/vorticon_aim",
			"fire": "shared/clip/enemy/vorticon_fire", "hurt": "shared/clip/enemy/vorticon_hurt",
			"die": "shared/clip/enemy/vorticon_die",
		})
		if err != nil {
			return nil, fmt.Errorf("add vorticon visual: %w", err)
		}
		inst.SetClip("idle")
		v.vorticon = inst
		attachRig(store, v, "shared/mesh/enemy/vorticon", vorticonRigSpec(scales.VorticonScale), "shared/clip/enemy/vorticon_idle")
	}
	return v, nil
}

// NewViewmodelGun creates the first-person overlay gun instance.
func NewViewmodelGun(renderer *vulkan.Renderer, store *assets.Store) (*vulkan.MeshInstance, error) {
	return presentation.AddMeshInstance(renderer, store, "shared/mesh/item/gun")
}

// SetActor points the visual at a replicated actor copy.
func (v *Visual) SetActor(actor *session.Actor) {
	if v != nil {
		v.actor = actor
	}
}

// ActorRef returns the actor currently driven by this visual.
func (v *Visual) ActorRef() *session.Actor {
	if v == nil {
		return nil
	}
	return v.actor
}

// SetPortalOnly updates local first-person portal-only visibility.
func (v *Visual) SetPortalOnly(portalOnly bool) {
	if v == nil {
		return
	}
	v.portalOnly = portalOnly
	if v.keen != nil {
		v.keen.SetPortalOnly(portalOnly)
	}
	if v.gun != nil {
		v.gun.SetPortalOnly(portalOnly)
	}
}

// IsPortalOnly reports whether the visual is hidden in the main pass.
func (v *Visual) IsPortalOnly() bool {
	return v != nil && v.portalOnly
}

// HandleEvent applies a gameplay event to the visual animation state.
func (v *Visual) HandleEvent(ev session.Event, localID session.ActorID) {
	v.handleEvent(ev, localID)
}

// TakeExplosion consumes the deferred death-gore flag.
func (v *Visual) TakeExplosion() bool {
	if v == nil || !v.explodePending {
		return false
	}
	v.explodePending = false
	return true
}

// UpdateVisual advances the actor visual animation.
func UpdateVisual(v *Visual, scales Scales, level *levels.Level, dt float32, lookup func(session.ActorID) *session.Actor) {
	switch {
	case v == nil:
		return
	case v.yorp != nil:
		updateYorpVisual(v, scales.YorpScale, scales.YorpOffsetY, dt, lookup)
	case v.garg != nil:
		updateGargVisual(v, gargParams(level, scales.GargScale, scales.GargOffsetY), dt, lookup)
	case v.vorticon != nil:
		updateVorticonVisual(v, scales.VorticonScale, scales.VorticonOffset, dt, lookup)
	case v.keen != nil:
		updateKeenVisual(v, scales.KeenScale, scales.KeenOffsetY, dt)
	}
}
