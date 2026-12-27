package animations

import (
	"fmt"
	"math"

	maths "gokeen/engine/mathematics"
)

// LegSpec maps one leg chain onto skeleton bones. Hip and Knee drive the
// two-bone IK chain; End is the ankle/foot bone IK reaches, and Foot (optional)
// is kept level with the ground as it moves.
type LegSpec struct {
	Hip, Knee, End, Foot string
	Side                 float32
}

// ArmSpec maps an upper arm bone used for balance/jump arm posing.
type ArmSpec struct {
	Bone   string
	Parent string
	Side   float32
}

// HoldArmSpec maps the weapon arm. Grip is the desired hand position in model
// space relative to the body origin, at zero aim pitch.
type HoldArmSpec struct {
	Hip, Knee, End, Hand string
	Side                 float32
	Grip                 maths.Vec3
}

// StalkSpec bends a multi-bone eye stem toward the look target. Children inherit
// their parent's bend, so the weights are incremental per-bone shares of the
// total curve (for a bowed stalk put the largest share on the middle bone).
type StalkSpec struct {
	Bones        []string
	YawWeights   []float32
	PitchWeights []float32
	MaxYaw       float32
	MaxPitchUp   float32
	MaxPitchDown float32
	IdleYaw      float32
	IdlePitch    float32
	IdleSpeed    float32
}

type resolvedStalk struct {
	spec StalkSpec
}

// RigSpec describes how a procedural locomotion rig drives a skeleton. All
// distances are in model units (the same units as the skeleton and mesh), while
// CycleDistance is in world metres per full left-right gait cycle.
type RigSpec struct {
	Name      string
	Scale     float32
	Body      string
	Legs      []LegSpec
	Arms      []ArmSpec
	HoldArm   *HoldArmSpec
	Stalks    []StalkSpec
	EyePivots []string
	// GazeBones are the eye-geometry bones (descendants of the pivots) used to
	// measure and correct the actual pupil direction when looking at a target.
	// Missing entries fall back to the corresponding pivot bone.
	GazeBones []string
	// GazeOrigins are bind/model-space eye centres for the GazeBones, used as
	// the ray origin when aiming each eye at a focus point.
	GazeOrigins     []maths.Vec3
	CycleDistance   float32
	Stance          float32
	BaseDrop        float32
	BobAmp          float32
	Lift            float32
	StrideMax       float32
	SideSway        float32
	Lean            float32
	Twist           float32
	Roll            float32
	EyeStiffness    float32
	EyeDamping      float32
	EyeDrive        float32
	LandingDrop     float32
	LandingArm      float32
	LandingDuration float32
	JumpLift        float32
	JumpBack        float32
	JumpSpeed       float32
	CanJump         bool
	// ForwardSign selects the model-space front axis: +1 means -Z (Keen),
	// -1 means +Z (legacy Yorp/Garg meshes authored facing +Z).
	ForwardSign float32
}

// LocomotionInput is the actor motion that drives the rig, expressed in the
// actor's ground-plane frame. ForwardSpeed is signed along model forward (-Z).
type LocomotionInput struct {
	Speed            float32
	ForwardSpeed     float32
	Airborne         bool
	VerticalVelocity float32
	Holding          bool
	AimPitch         float32
	FireKick         float32
	// LookDir is an optional model-space unit direction toward a focus target
	// (e.g. the player an alien is attacking). LookWeight fades gaze in/out.
	LookDir    maths.Vec3
	LookWeight float32
	// Optional exact gaze target in model-local space. When HasLookTarget is
	// set, each eye aims from its real posed eye position at this point.
	LookTargetLocal maths.Vec3
	HasLookTarget   bool
}

type resolvedHold struct {
	hip, knee, end, hand int
	l1, l2, handLen      float32
	side                 float32
	grip                 maths.Vec3
}

type resolvedLeg struct {
	spec           LegSpec
	hip, knee, end int
	foot           int
	l1, l2, reach  float32
	restFoot       maths.Vec3
	hipRest        maths.Vec3
}

type resolvedArm struct {
	bone, parent int
	side         float32
}

type eyeSpring struct {
	bone          int
	gazeBone      int
	gazeOrigin    maths.Vec3
	angle, vel    float32
	roll, rollVel float32
	factor        float32
}

// LocomotionRig evaluates a distance-driven gait and secondary motion on top of
// a rest (or idle) pose. It keeps all animation state local to one character.
type LocomotionRig struct {
	spec         RigSpec
	skeleton     *Skeleton
	body         int
	legs         []resolvedLeg
	arms         []resolvedArm
	hold         *resolvedHold
	stalks       []resolvedStalk
	eyes         []eyeSpring
	restLocal    []maths.Transform
	restWorldRot []maths.Quat

	phase           float32
	moveWeight      float32
	last            LocomotionInput
	prevBob         float32
	bobVel          float32
	prevSway        float32
	swayVel         float32
	wasAirborne     bool
	landingTimer    float32
	landingDur      float32
	landingStrength float32
	lastFallSpeed   float32
	airWeight       float32
	time            float32
	lookDir         maths.Vec3
	lookWeight      float32
	lookTarget      maths.Vec3
	hasLookTarget   bool
	gazeDir         maths.Vec3
	frontSign       float32
}

// NewLocomotionRig resolves a rig spec against a skeleton and records the bind
// pose geometry needed for IK.
func NewLocomotionRig(skeleton *Skeleton, spec RigSpec) (*LocomotionRig, error) {
	if skeleton == nil || len(skeleton.Bones) == 0 {
		return nil, fmt.Errorf("rig %s: nil or empty skeleton", spec.Name)
	}
	if spec.Scale <= 0 {
		spec.Scale = 1
	}
	if spec.Stance <= 0 || spec.Stance >= 1 {
		spec.Stance = 0.58
	}
	if spec.CycleDistance <= 0 {
		spec.CycleDistance = 1.5
	}
	if spec.EyeStiffness <= 0 {
		spec.EyeStiffness = 120
	}
	if spec.EyeDamping <= 0 {
		spec.EyeDamping = 11
	}
	if spec.LandingDuration <= 0 {
		spec.LandingDuration = 0.28
	}
	if spec.JumpSpeed <= 0 {
		spec.JumpSpeed = 9.5
	}
	if spec.ForwardSign == 0 {
		spec.ForwardSign = 1
	}
	if spec.ForwardSign < 0 {
		spec.ForwardSign = -1
	} else {
		spec.ForwardSign = 1
	}
	idx := make(map[string]int, len(skeleton.Bones))
	for i, b := range skeleton.Bones {
		idx[b.Name] = i
	}
	r := &LocomotionRig{spec: spec, skeleton: skeleton, body: -1, frontSign: spec.ForwardSign,
		lookDir: maths.V3(0, 0, -spec.ForwardSign)}
	if i, ok := idx[spec.Body]; ok {
		r.body = i
	} else {
		return nil, fmt.Errorf("rig %s: body bone %q not found", spec.Name, spec.Body)
	}
	r.restLocal = make([]maths.Transform, len(skeleton.Bones))
	for i, b := range skeleton.Bones {
		r.restLocal[i] = b.Local
	}
	_, restRot, err := buildWorldFromLocal(skeleton, r.restLocal)
	if err != nil {
		return nil, err
	}
	r.restWorldRot = restRot
	restPos, _, _ := buildWorldFromLocal(skeleton, r.restLocal)
	for _, ls := range spec.Legs {
		leg := resolvedLeg{spec: ls, hip: -1, knee: -1, end: -1, foot: -1}
		var ok bool
		if leg.hip, ok = idx[ls.Hip]; !ok {
			return nil, fmt.Errorf("rig %s: hip bone %q not found", spec.Name, ls.Hip)
		}
		if leg.knee, ok = idx[ls.Knee]; !ok {
			return nil, fmt.Errorf("rig %s: knee bone %q not found", spec.Name, ls.Knee)
		}
		if leg.end, ok = idx[ls.End]; !ok {
			return nil, fmt.Errorf("rig %s: end bone %q not found", spec.Name, ls.End)
		}
		if ls.Foot != "" {
			if leg.foot, ok = idx[ls.Foot]; !ok {
				return nil, fmt.Errorf("rig %s: foot bone %q not found", spec.Name, ls.Foot)
			}
		}
		leg.hipRest = restPos[leg.hip]
		leg.restFoot = restPos[leg.end]
		leg.l1 = restPos[leg.knee].Sub(restPos[leg.hip]).Length()
		leg.l2 = restPos[leg.end].Sub(restPos[leg.knee]).Length()
		if leg.l1 < 1e-4 || leg.l2 < 1e-4 {
			return nil, fmt.Errorf("rig %s: degenerate leg %q", spec.Name, ls.Hip)
		}
		leg.reach = leg.l1 + leg.l2
		r.legs = append(r.legs, leg)
	}
	for _, as := range spec.Arms {
		bi, ok := idx[as.Bone]
		if !ok {
			continue
		}
		pi := skeleton.Bones[bi].Parent
		if pi < 0 {
			continue
		}
		r.arms = append(r.arms, resolvedArm{bone: bi, parent: int(pi), side: as.Side})
	}
	if hs := spec.HoldArm; hs != nil {
		hi, ok1 := idx[hs.Hip]
		ki, ok2 := idx[hs.Knee]
		ei, ok3 := idx[hs.End]
		hiHand, ok4 := idx[hs.Hand]
		if ok1 && ok2 && ok3 && ok4 {
			h := &resolvedHold{hip: hi, knee: ki, end: ei, hand: hiHand, side: hs.Side, grip: hs.Grip}
			h.l1 = restPos[ki].Sub(restPos[hi]).Length()
			h.l2 = restPos[ei].Sub(restPos[ki]).Length()
			h.handLen = restPos[hiHand].Sub(restPos[ei]).Length()
			if h.l1 > 1e-4 && h.l2 > 1e-4 {
				r.hold = h
			}
		}
	}
	for i, name := range spec.EyePivots {
		bi, ok := idx[name]
		if !ok {
			continue
		}
		gazeBone := bi
		if i < len(spec.GazeBones) {
			if gi, ok := idx[spec.GazeBones[i]]; ok {
				gazeBone = gi
			}
		}
		factor := float32(1)
		if i%2 == 1 {
			factor = 0.88
		}
		var gazeOrigin maths.Vec3
		if i < len(spec.GazeOrigins) {
			gazeOrigin = spec.GazeOrigins[i]
		}
		r.eyes = append(r.eyes, eyeSpring{bone: bi, gazeBone: gazeBone, gazeOrigin: gazeOrigin, factor: factor})
	}
	for _, ss := range spec.Stalks {
		if len(ss.Bones) == 0 {
			continue
		}
		for _, name := range ss.Bones {
			if _, ok := idx[name]; !ok {
				return nil, fmt.Errorf("rig %s: stalk bone %q not found", spec.Name, name)
			}
		}
		ss.YawWeights = normalizedShares(ss.YawWeights, len(ss.Bones))
		ss.PitchWeights = normalizedShares(ss.PitchWeights, len(ss.Bones))
		if ss.MaxYaw <= 0 {
			ss.MaxYaw = 0.85
		}
		if ss.MaxPitchUp <= 0 {
			ss.MaxPitchUp = 0.55
		}
		if ss.MaxPitchDown <= 0 {
			ss.MaxPitchDown = 0.40
		}
		if ss.IdleSpeed <= 0 {
			ss.IdleSpeed = 0.30
		}
		r.stalks = append(r.stalks, resolvedStalk{spec: ss})
	}
	r.gazeDir = r.lookDir
	return r, nil
}

func normalizedShares(weights []float32, count int) []float32 {
	out := make([]float32, count)
	if len(weights) > 0 {
		var sum float32
		for i := 0; i < count; i++ {
			if i < len(weights) && weights[i] > 0 {
				out[i] = weights[i]
				sum += weights[i]
			}
		}
		if sum > 1e-6 {
			for i := range out {
				out[i] /= sum
			}
			return out
		}
	}
	for i := range out {
		out[i] = 1 / float32(count)
	}
	return out
}

// BasePose samples an optional idle clip on the rig's skeleton. Pass the
// result to Evaluate to layer procedural locomotion over the authored pose.
func (r *LocomotionRig) BasePose(clip *Clip, time float32) []maths.Transform {
	if r == nil || clip == nil {
		return nil
	}
	return Sample(r.skeleton, clip, time)
}

// ApplyModelSpaceOffset layers a model-space rotation delta and translation
// onto one bone of a local pose. Use this for body leaning, flinches, and
// crouches: bone-local axes may differ from model axes because a Blender
// armature's root bone has its own bind orientation.
func ApplyModelSpaceOffset(local []maths.Transform, skeleton *Skeleton, bone string, delta maths.Quat, offset maths.Vec3) {
	if len(local) == 0 || skeleton == nil {
		return
	}
	idx := BoneIndex(skeleton, bone)
	if idx < 0 || idx >= len(local) {
		return
	}
	_, worldRot, err := buildWorldFromLocal(skeleton, local)
	if err != nil {
		return
	}
	parentRot := maths.QIdentity()
	if p := skeleton.Bones[idx].Parent; p >= 0 {
		parentRot = worldRot[p]
	}
	if delta.LengthSquared() > maths.Epsilon {
		wantRot := delta.Mul(worldRot[idx]).Normalize()
		local[idx].Rotation = parentRot.Conjugate().Mul(wantRot).Normalize()
	}
	if offset.LengthSquared() > maths.Epsilon {
		local[idx].Position = local[idx].Position.Add(parentRot.Conjugate().Rotate(offset))
	}
}

// Spec returns the resolved rig specification.
func (r *LocomotionRig) Spec() RigSpec {
	if r == nil {
		return RigSpec{}
	}
	return r.spec
}

// EyeAngles returns the current (pitch, roll) spring angles in radians for
// each eye. Primarily useful for diagnostics and tests.
func (r *LocomotionRig) EyeAngles() [][2]float32 {
	if r == nil {
		return nil
	}
	out := make([][2]float32, len(r.eyes))
	for i, e := range r.eyes {
		out[i] = [2]float32{e.angle, e.roll}
	}
	return out
}

// HasEyes reports whether the rig found at least one eye bone to wobble.
func (r *LocomotionRig) HasEyes() bool { return r != nil && len(r.eyes) > 0 }

// ImpulseEyes adds angular velocity to the spring-loaded eye stalks, used for
// hit flinches and attack anticipation.
func (r *LocomotionRig) ImpulseEyes(pitchVel, rollVel float32) {
	if r == nil {
		return
	}
	for i := range r.eyes {
		r.eyes[i].vel += pitchVel
		r.eyes[i].rollVel += rollVel
	}
}

// LandingStrength returns the current landing impact strength in [0, 1.4].
func (r *LocomotionRig) LandingStrength() float32 {
	if r == nil {
		return 0
	}
	return r.landingStrength
}

// LookAngles returns the smoothed gaze yaw/pitch relative to the rig's front
// axis, plus the current look weight. Useful for tests and diagnostics.
func (r *LocomotionRig) LookAngles() (yaw, pitch, weight float32) {
	if r == nil {
		return 0, 0, 0
	}
	d := r.lookDir
	if d.LengthSquared() < 1e-8 {
		d = maths.V3(0, 0, -r.frontSign)
	}
	if r.frontSign < 0 {
		// Rotate from +Z front into the canonical -Z frame.
		d = maths.QFromAxisAngle(maths.V3(0, 1, 0), maths.Pi).Rotate(d)
	}
	yaw = float32(math.Atan2(float64(-d.X), float64(-d.Z)))
	horiz := float32(math.Sqrt(float64(d.X*d.X + d.Z*d.Z)))
	pitch = float32(math.Atan2(float64(d.Y), float64(horiz)))
	return yaw, pitch, r.lookWeight
}

// Update advances gait phase, landing recovery and eye springs. dt should be
// the visual frame delta in seconds.
func (r *LocomotionRig) Update(dt float32, in LocomotionInput) {
	if r == nil {
		return
	}
	if dt < 0 {
		dt = 0
	}
	if dt > 0.05 {
		dt = 0.05
	}
	r.last = in
	r.time += dt
	if dt > 0 {
		restFront := maths.V3(0, 0, -r.frontSign)
		if r.lookDir.LengthSquared() < 1e-8 {
			r.lookDir = restFront
		}
		wantWeight := in.LookWeight
		if wantWeight < 0 {
			wantWeight = 0
		}
		if wantWeight > 1 {
			wantWeight = 1
		}
		targetDir := restFront
		if wantWeight > 0 && in.LookDir.LengthSquared() > 1e-6 {
			d := in.LookDir.Normalize()
			// Clamp the angular offset from the rig's rest front axis.
			const maxLookAngle = 1.0
			dot := restFront.Dot(d)
			if dot > 1 {
				dot = 1
			}
			if dot < -1 {
				dot = -1
			}
			angle := float32(math.Acos(float64(dot)))
			if angle > maxLookAngle {
				axis := restFront.Cross(d)
				if axis.LengthSquared() < 1e-6 {
					axis = maths.V3(0, 1, 0)
				}
				d = maths.QFromAxisAngle(axis.Normalize(), maxLookAngle).Rotate(restFront)
			}
			targetDir = d
		} else {
			wantWeight = 0
		}
		k := 1 - float32(math.Exp(-11*float64(dt)))
		r.lookDir = r.lookDir.Normalize().Lerp(targetDir, k).Normalize()
		r.lookWeight += (wantWeight - r.lookWeight) * k
		r.hasLookTarget = in.HasLookTarget && wantWeight > 0
		if r.hasLookTarget {
			r.lookTarget = in.LookTargetLocal
		}
	}
	if dt > 0 {
		// Distance-driven phase: steps stop when the actor stops and never
		// drift out of sync with actual ground speed.
		if !in.Airborne && in.Speed > 0.15 {
			r.phase += in.Speed * dt / r.spec.CycleDistance
			for r.phase >= 1 {
				r.phase -= 1
			}
		}
		want := float32(0)
		if !in.Airborne && in.Speed > 0.25 {
			want = 1
		}
		blend := float32(1) - float32(math.Exp(-12*float64(dt)))
		r.moveWeight += (want - r.moveWeight) * blend
		airWant := float32(0)
		if in.Airborne {
			airWant = 1
		}
		r.airWeight += (airWant - r.airWeight) * (1 - float32(math.Exp(-16*float64(dt))))

		// Landing begins on the air->ground transition, using the fall speed
		// captured on the previous airborne frame.
		if r.wasAirborne && !in.Airborne {
			strength := r.lastFallSpeed / r.spec.JumpSpeed
			if strength < 0.35 {
				strength = 0.35
			}
			if strength > 1.4 {
				strength = 1.4
			}
			r.landingStrength = strength
			r.landingDur = r.spec.LandingDuration
			if r.landingDur <= 0 {
				r.landingDur = 0.28
			}
			r.landingTimer = r.landingDur
			for i := range r.eyes {
				// Impact knocks the eyes downward briefly; the spring rebounds.
				r.eyes[i].vel += 1.8 * strength
			}
		}
		if in.Airborne {
			r.wasAirborne = true
			if in.VerticalVelocity < 0 {
				r.lastFallSpeed = -in.VerticalVelocity
			} else {
				r.lastFallSpeed = 0
			}
		} else {
			r.wasAirborne = false
			if r.landingTimer > 0 {
				r.landingTimer -= dt
				if r.landingTimer < 0 {
					r.landingTimer = 0
				}
			}
		}
	}

	// Estimate body bob velocity and lateral sway velocity from the same
	// curves used by Evaluate. Eye springs are driven by these so they lag the
	// step and settle after stopping.
	bob, sway := r.bodyOffsets()
	if dt > 0 {
		instBobVel := (bob - r.prevBob) / dt
		instSwayVel := (sway - r.prevSway) / dt
		smooth := float32(1) - float32(math.Exp(-18*float64(dt)))
		r.bobVel += (instBobVel - r.bobVel) * smooth
		r.swayVel += (instSwayVel - r.swayVel) * smooth
		r.prevBob, r.prevSway = bob, sway
	}

	drivePitch := r.bobVel * r.spec.EyeDrive
	idle := float32(math.Sin(float64(r.time*1.7))) * 0.018
	drivePitch += idle
	driveRoll := r.swayVel * r.spec.EyeDrive * 0.8
	for i := range r.eyes {
		e := &r.eyes[i]
		// Sub-step the spring for stability across frame-rate spikes.
		steps := 2
		h := dt / float32(steps)
		for s := 0; s < steps; s++ {
			pa := e.angle - drivePitch*e.factor
			acc := -r.spec.EyeStiffness*pa - r.spec.EyeDamping*e.vel
			e.vel += acc * h
			e.angle += e.vel * h
			if e.angle > 0.32 {
				e.angle, e.vel = 0.32, 0
			} else if e.angle < -0.32 {
				e.angle, e.vel = -0.32, 0
			}
			ra := e.roll - driveRoll*e.factor
			racc := -r.spec.EyeStiffness*ra - r.spec.EyeDamping*e.rollVel
			e.rollVel += racc * h
			e.roll += e.rollVel * h
			if e.roll > 0.25 {
				e.roll, e.rollVel = 0.25, 0
			} else if e.roll < -0.25 {
				e.roll, e.rollVel = -0.25, 0
			}
		}
	}
}

func (r *LocomotionRig) bodyOffsets() (bob, sway float32) {
	in := r.last
	amp := r.moveWeight
	bob = -r.spec.BaseDrop * (0.25 + 0.75*amp)
	bob += -r.spec.BobAmp * float32(math.Cos(float64(4*math.Pi*r.phase))) * amp
	sway = r.spec.SideSway * float32(math.Sin(float64(2*math.Pi*r.phase))) * amp
	if r.spec.CanJump {
		landCurve := float32(0)
		if r.landingTimer > 0 && r.landingDur > 0 {
			t := 1 - r.landingTimer/r.landingDur
			landCurve = float32(math.Sin(float64(math.Pi * t)))
		}
		bob -= r.spec.LandingDrop * r.landingStrength * landCurve
		if in.Airborne {
			// While airborne the body recovers its natural stance height and
			// rises slightly with tucked legs.
			bob = 0
		}
	}
	return bob, sway
}

func (r *LocomotionRig) landingCurve() float32 {
	if !r.spec.CanJump || r.landingTimer <= 0 || r.landingDur <= 0 {
		return 0
	}
	t := 1 - r.landingTimer/r.landingDur
	return float32(math.Sin(float64(math.Pi*t))) * r.landingStrength
}

// Evaluate produces local bone transforms. base may be nil (bind pose) or an
// idle clip sample; body bob, leg IK, jump posing, arm balance and eye wobble
// are layered on top without mutating base.
func (r *LocomotionRig) Evaluate(base []maths.Transform) []maths.Transform {
	if r == nil {
		return base
	}
	local := make([]maths.Transform, len(r.restLocal))
	if len(base) == len(r.restLocal) {
		copy(local, base)
	} else {
		copy(local, r.restLocal)
	}
	in := r.last
	bob, sway := r.bodyOffsets()
	// During a jump the actor root already moves vertically. Keep the torso
	// near its normal height and let the feet tuck relative to the body.
	fs := r.frontSign
	lean := -r.spec.Lean * r.moveWeight * fs
	twist := r.spec.Twist * float32(math.Sin(float64(2*math.Pi*r.phase))) * r.moveWeight * fs
	roll := r.spec.Roll * float32(math.Sin(float64(2*math.Pi*r.phase))) * r.moveWeight

	airTuck := float32(0)
	airFall := float32(0)
	jumpWeight := r.airWeight
	if r.spec.CanJump && (in.Airborne || jumpWeight > 0.001) {
		v := in.VerticalVelocity / r.spec.JumpSpeed
		if v > 1.2 {
			v = 1.2
		}
		if v < -1.4 {
			v = -1.4
		}
		airTuck = clamp01(0.62 + 0.38*v)
		if v < 0 {
			airFall = -v
		}
		// Slight forward tuck on launch, opening up before landing.
		lean += (-0.12*airTuck + 0.05*airFall) * jumpWeight * fs
	}
	lc := r.landingCurve()
	if lc > 0 {
		t := 1 - r.landingTimer/r.landingDur
		// Lean forward on impact then straighten during recovery.
		lean += -0.16 * lc * float32(math.Sin(float64(math.Pi*(0.25+0.75*t)))) * fs
	}

	// Gaze delta maps the rig's rest front axis onto the smoothed look target.
	restFront := maths.V3(0, 0, -fs)
	lookDelta := maths.QIdentity()
	if r.lookWeight > 0.0001 && r.lookDir.LengthSquared() > 1e-6 {
		d := r.lookDir.Normalize()
		lookDelta = maths.QIdentity().Slerp(quatFromTo(restFront, d), r.lookWeight)
	}
	bodyLook := maths.QIdentity().Slerp(lookDelta, 0.18)
	if r.body >= 0 {
		// Body offsets are authored in model/world axes. Convert them into the
		// body bone's parent frame so rigs whose root bone has a non-identity
		// bind orientation still bob vertically and lean around the model axes.
		_, worldRot, _ := buildWorldFromLocal(r.skeleton, local)
		parentRot := maths.QIdentity()
		if p := r.skeleton.Bones[r.body].Parent; p >= 0 {
			parentRot = worldRot[p]
		}
		delta := bodyLook.Mul(maths.QFromEuler(lean, twist, roll))
		wantRot := delta.Mul(worldRot[r.body]).Normalize()
		local[r.body].Rotation = parentRot.Conjugate().Mul(wantRot).Normalize()
		offset := parentRot.Conjugate().Rotate(maths.V3(sway, bob, 0))
		local[r.body].Position = local[r.body].Position.Add(offset)
	}

	// Sample base pose first so planted targets stay independent of torso bob.
	plantedTargets := make([]maths.Vec3, len(r.legs))
	stride := r.spec.Stance * r.spec.CycleDistance / (2 * r.spec.Scale)
	if r.spec.StrideMax > 0 && stride > r.spec.StrideMax {
		stride = r.spec.StrideMax
	}
	for i, leg := range r.legs {
		target := leg.restFoot
		legPhase := r.phase
		if leg.spec.Side > 0 {
			legPhase += 0.5
		}
		legPhase -= float32(math.Floor(float64(legPhase)))
		movement := r.moveWeight
		if r.spec.CanJump && jumpWeight > 0.001 {
			// Blend from ground gait to an airborne tucked/extended leg pose.
			tuckY := r.spec.JumpLift * airTuck
			// Toes trail slightly during tuck and spread for balance in fall.
			tuckZ := r.spec.JumpBack * airTuck * fs
			airTarget := leg.restFoot.Add(maths.V3(leg.spec.Side*0.8*airFall, tuckY, tuckZ))
			movement *= 1 - jumpWeight
			zOff, lift := gaitFootOffset(legPhase, stride, r.spec.Lift, r.spec.Stance)
			zOff *= fs
			groundTarget := target.Add(maths.V3(0, lift, zOff))
			target = groundTarget.Scale(1 - jumpWeight).Add(airTarget.Scale(jumpWeight))
			_ = movement
			// Extra landing crouch is handled by the body drop while IK keeps
			// the feet fixed to the ground.
			plantedTargets[i] = target
			continue
		}
		zOff, lift := gaitFootOffset(legPhase, stride, r.spec.Lift, r.spec.Stance)
		target = target.Add(maths.V3(0, lift*movement, zOff*movement*fs))
		_ = target
		plantedTargets[i] = target
	}

	// Apply arms before the final IK solve so shoulders and body share one
	// consistent world pose.
	armRaise := float32(0)
	armSpread := float32(0)
	if r.spec.CanJump {
		if in.Airborne {
			// Arms swing up during launch, open for balance during the fall.
			armRaise = (0.32 + 0.42*airTuck + 0.25*airFall) * jumpWeight
			armSpread = (0.18 + 0.22*airFall) * jumpWeight
		}
		armRaise += 0.32 * lc
		armSpread += 0.10 * lc
	}
	if len(r.arms) > 0 && (armRaise != 0 || armSpread != 0) {
		_, wr, _ := buildWorldFromLocal(r.skeleton, local)
		for _, arm := range r.arms {
			delta := maths.QFromAxisAngle(maths.V3(1, 0, 0), armRaise).
				Mul(maths.QFromAxisAngle(maths.V3(0, 0, 1), armSpread*arm.side))
			wantRot := delta.Mul(wr[arm.bone]).Normalize()
			local[arm.bone].Rotation = wr[arm.parent].Conjugate().Mul(wantRot).Normalize()
		}
	}

	// Solve legs after body and arm transforms.
	for i := range r.legs {
		local = r.solveLeg(local, i, plantedTargets[i])
	}

	// Weapon arm: keep the right hand at the gun grip while the body moves,
	// leans and pitches the aim. The left arm remains free for balance.
	if in.Holding && r.hold != nil {
		worldPos, _, _ := buildWorldFromLocal(r.skeleton, local)
		bodyPos := worldPos[r.body]
		qBody := maths.QFromEuler(lean, twist, roll)
		kick := in.FireKick
		if kick < 0 {
			kick = 0
		}
		if kick > 1 {
			kick = 1
		}
		baseGrip := r.hold.grip
		baseGrip.Z *= fs
		gripOffset := baseGrip.Add(maths.V3(0, 0.04*kick, 0.10*kick*fs))
		gripLocal := maths.QFromAxisAngle(maths.V3(1, 0, 0), in.AimPitch*fs).Rotate(gripOffset)
		grip := bodyPos.Add(qBody.Rotate(gripLocal))
		local = r.solveHoldArm(local, grip)
	}

	// Curved eye stalks. The stem bows toward the look direction by distributing
	// incremental model-space bends along neck_01 → neck_02 → head. With no
	// focused target the stem performs a slow alert scan so the creature keeps
	// looking around with the bowed curve seen in the sprites.
	if len(r.stalks) > 0 {
		up := maths.V3(0, 1, 0)
		front := maths.V3(0, 0, -fs).Normalize()
		pitchAxis := front.Cross(up)
		if pitchAxis.LengthSquared() < 1e-6 {
			pitchAxis = maths.V3(1, 0, 0)
		}
		pitchAxis = pitchAxis.Normalize()
		lookW := clamp01(r.lookWeight)
		effDir := front
		if lookW > 0.001 && r.lookDir.LengthSquared() > 1e-6 {
			d := r.lookDir.Normalize()
			if lookW < 0.999 {
				effDir = front.Lerp(d, lookW).Normalize()
			} else {
				effDir = d
			}
		}
		horizLen := float32(math.Sqrt(float64(effDir.X*effDir.X + effDir.Z*effDir.Z)))
		var yawAngle, pitchAngle float32
		if horizLen > 1e-6 {
			horiz := maths.V3(effDir.X/horizLen, 0, effDir.Z/horizLen)
			dot := float32(math.Max(-1, math.Min(1, float64(front.Dot(horiz)))))
			yawAngle = float32(math.Acos(float64(dot)))
			if front.Cross(horiz).Y < 0 {
				yawAngle = -yawAngle
			}
			pitchAngle = float32(math.Atan2(float64(effDir.Y), float64(horizLen)))
		}
		idleW := (1 - lookW) * (1 - clamp01(r.moveWeight))
		if idleW > 0.001 {
			ss := r.stalks[0].spec
			ph := float64(r.time) * 2 * math.Pi * float64(ss.IdleSpeed)
			idleYaw := ss.IdleYaw * idleW * (0.78*float32(math.Sin(ph)) + 0.22*float32(math.Sin(ph*0.43+1.2)))
			idlePitch := ss.IdlePitch * idleW * float32(math.Sin(ph*0.71+0.8))
			yawAngle += idleYaw
			pitchAngle += idlePitch
		}
		sideDir := up.Cross(front)
		if sideDir.LengthSquared() < 1e-6 {
			sideDir = maths.V3(1, 0, 0)
		}
		sideDir = sideDir.Normalize()
		// Leaning a vertical stem sideways rotates around the horizontal axis
		// perpendicular to the lean direction (not around the vertical axis).
		leanYawAxis := up.Cross(sideDir).Normalize()
		for _, st := range r.stalks {
			ss := st.spec
			yaw := clampFloat(yawAngle, -ss.MaxYaw, ss.MaxYaw)
			pitch := clampFloat(pitchAngle, -ss.MaxPitchDown, ss.MaxPitchUp)
			for i, boneName := range ss.Bones {
				delta := maths.QFromAxisAngle(leanYawAxis, yaw*ss.YawWeights[i]).
					Mul(maths.QFromAxisAngle(sideDir, -pitch*ss.PitchWeights[i]))
				ApplyModelSpaceOffset(local, r.skeleton, boneName, delta, maths.Vec3{})
			}
		}
		ss := r.stalks[0].spec
		yaw := clampFloat(yawAngle, -ss.MaxYaw, ss.MaxYaw)
		pitch := clampFloat(pitchAngle, -ss.MaxPitchDown, ss.MaxPitchUp)
		r.gazeDir = maths.QFromAxisAngle(up, yaw).
			Mul(maths.QFromAxisAngle(pitchAxis, pitch)).
			Rotate(front).Normalize()
	}

	// Eye wobble + gaze tracking. Wobble is applied first; then each eye's
	// actual pupil direction is measured from its skinned gaze bone and
	// corrected to the focus target, so base clips, body lean and the mesh's
	// authored front axis cannot leave the eyes looking off-target.
	if len(r.eyes) > 0 {
		pos, wr, _ := buildWorldFromLocal(r.skeleton, local)
		for _, e := range r.eyes {
			bone := r.skeleton.Bones[e.bone]
			if bone.Parent < 0 {
				continue
			}
			p := int(bone.Parent)
			wobble := maths.QFromEuler(e.angle*e.factor, 0, e.roll*e.factor)
			wantRot := wobble.Mul(wr[e.bone]).Normalize()
			local[e.bone].Rotation = wr[p].Conjugate().Mul(wantRot).Normalize()
		}
		pos, wr, _ = buildWorldFromLocal(r.skeleton, local)
		restGaze := maths.V3(0, 0, -fs)
		for _, e := range r.eyes {
			bone := r.skeleton.Bones[e.bone]
			if bone.Parent < 0 {
				continue
			}
			p := int(bone.Parent)
			gazeBone := e.gazeBone
			if gazeBone < 0 || gazeBone >= len(wr) {
				gazeBone = e.bone
			}
			worldMat := maths.Transform{Position: pos[gazeBone], Rotation: wr[gazeBone], Scale: maths.V3(1, 1, 1)}.Matrix()
			skin := worldMat.Mul(r.skeleton.Bones[gazeBone].InverseBind)
			currentGaze := skin.TransformVector(restGaze)
			if currentGaze.LengthSquared() < 1e-8 {
				continue
			}
			currentGaze = currentGaze.Normalize()
			targetDir := r.lookDir
			if len(r.stalks) > 0 && r.gazeDir.LengthSquared() > 1e-6 {
				targetDir = r.gazeDir
			}
			if r.hasLookTarget && r.lookTarget.LengthSquared() > 1e-8 {
				eyePos := skin.TransformPoint(e.gazeOrigin)
				if d := r.lookTarget.Sub(eyePos); d.LengthSquared() > 1e-8 {
					targetDir = d.Normalize()
				}
			}
			if targetDir.LengthSquared() < 1e-8 {
				continue
			}
			targetDir = targetDir.Normalize()
			lookCorr := maths.QIdentity().Slerp(quatFromTo(currentGaze, targetDir), r.lookWeight)
			wantRot := lookCorr.Mul(wr[e.bone]).Normalize()
			local[e.bone].Rotation = wr[p].Conjugate().Mul(wantRot).Normalize()
		}
	}
	return local
}

func gaitFootOffset(phase, stride, lift, stance float32) (zOff, liftY float32) {
	phase -= float32(math.Floor(float64(phase)))
	if phase < stance {
		s := phase / stance
		// Stance travels from front (-Z) to back (+Z) at ground speed.
		return -stride + 2*stride*s, 0
	}
	u := (phase - stance) / (1 - stance)
	// Swing arcs back to the front with a smooth lift.
	z := stride * float32(math.Cos(float64(math.Pi*u)))
	return z, lift * float32(math.Sin(float64(math.Pi*u)))
}

func (r *LocomotionRig) solveLeg(local []maths.Transform, legIndex int, target maths.Vec3) []maths.Transform {
	leg := r.legs[legIndex]
	pos, rot, _ := buildWorldFromLocal(r.skeleton, local)
	H := pos[leg.hip]
	K := pos[leg.knee]
	F := pos[leg.end]

	l1, l2 := leg.l1, leg.l2
	d := target.Sub(H)
	dist := d.Length()
	maxDist := l1 + l2 - 1e-3
	minDist := float32(math.Abs(float64(l1-l2))) + 1e-3
	if dist < 1e-5 {
		return local
	}
	if dist > maxDist {
		target = H.Add(d.Scale(maxDist / dist))
		dist = maxDist
	} else if dist < minDist {
		target = H.Add(d.Scale(minDist / dist))
		dist = minDist
	}
	baseDir := target.Sub(H).Scale(1 / dist)
	// Knee pole points forward (-Z) with a slight outward bias so knees do not
	// fold inward when a foot crosses the body midline.
	pole := maths.V3(leg.spec.Side*0.12, -0.12, -r.frontSign)
	pole = pole.Sub(baseDir.Scale(pole.Dot(baseDir)))
	if pole.LengthSquared() < 1e-5 {
		pole = maths.V3(0, 0, -1)
	}
	pole = pole.Normalize()
	a := (l1*l1 + dist*dist - l2*l2) / (2 * dist)
	h2 := l1*l1 - a*a
	if h2 < 0 {
		h2 = 0
	}
	h := float32(math.Sqrt(float64(h2)))
	kneeTarget := H.Add(baseDir.Scale(a)).Add(pole.Scale(h))

	// Rotate the hip so the thigh points at the solved knee.
	q1 := quatFromTo(K.Sub(H), kneeTarget.Sub(H))
	if q1.LengthSquared() > 0 {
		newRot := q1.Mul(rot[leg.hip])
		p := r.skeleton.Bones[leg.hip].Parent
		if p >= 0 {
			local[leg.hip].Rotation = rot[p].Conjugate().Mul(newRot).Normalize()
		}
	}
	// Rebuild and rotate the knee so the lower leg reaches the target.
	pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
	K = pos[leg.knee]
	F = pos[leg.end]
	q2 := quatFromTo(F.Sub(K), target.Sub(K))
	if q2.LengthSquared() > 0 {
		newRot := q2.Mul(rot[leg.knee])
		local[leg.knee].Rotation = rot[leg.hip].Conjugate().Mul(newRot).Normalize()
	}
	// Keep the foot level with its bind orientation if this leg has one.
	if leg.foot >= 0 {
		pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
		fb := r.skeleton.Bones[leg.foot]
		if fb.Parent >= 0 {
			local[leg.foot].Rotation = rot[fb.Parent].Conjugate().Mul(r.restWorldRot[leg.foot]).Normalize()
		}
	}
	return local
}

func (r *LocomotionRig) solveHoldArm(local []maths.Transform, grip maths.Vec3) []maths.Transform {
	h := r.hold
	pos, rot, _ := buildWorldFromLocal(r.skeleton, local)
	H := pos[h.hip]
	// The hand extends beyond the wrist along the forearm. Aim the wrist so
	// the hand lands on the grip instead of overshooting it.
	dir := grip.Sub(H)
	if dir.LengthSquared() < 1e-5 {
		return local
	}
	dir = dir.Normalize()
	target := grip.Sub(dir.Scale(h.handLen * 0.86))
	d := target.Sub(H)
	dist := d.Length()
	if dist < 1e-5 {
		return local
	}
	l1, l2 := h.l1, h.l2
	maxDist := l1 + l2 - 1e-3
	minDist := float32(math.Abs(float64(l1-l2))) + 1e-3
	if dist > maxDist {
		target = H.Add(d.Scale(maxDist / dist))
		dist = maxDist
	} else if dist < minDist {
		target = H.Add(d.Scale(minDist / dist))
		dist = minDist
	}
	baseDir := target.Sub(H).Scale(1 / dist)
	// Elbows fold down and slightly outward.
	pole := maths.V3(h.side*0.65, -0.85, 0.15)
	pole = pole.Sub(baseDir.Scale(pole.Dot(baseDir)))
	if pole.LengthSquared() < 1e-5 {
		pole = maths.V3(0, -1, 0)
	}
	pole = pole.Normalize()
	a := (l1*l1 + dist*dist - l2*l2) / (2 * dist)
	h2 := l1*l1 - a*a
	if h2 < 0 {
		h2 = 0
	}
	kneeTarget := H.Add(baseDir.Scale(a)).Add(pole.Scale(float32(math.Sqrt(float64(h2)))))
	K := pos[h.knee]
	q1 := quatFromTo(K.Sub(H), kneeTarget.Sub(H))
	if q1.LengthSquared() > 0 {
		newRot := q1.Mul(rot[h.hip])
		if p := r.skeleton.Bones[h.hip].Parent; p >= 0 {
			local[h.hip].Rotation = rot[p].Conjugate().Mul(newRot).Normalize()
		}
	}
	pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
	K = pos[h.knee]
	F := pos[h.end]
	q2 := quatFromTo(F.Sub(K), target.Sub(K))
	if q2.LengthSquared() > 0 {
		newRot := q2.Mul(rot[h.knee])
		local[h.knee].Rotation = rot[h.hip].Conjugate().Mul(newRot).Normalize()
	}
	// Turn the hand so its long axis follows the aim direction toward the grip.
	pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
	E := pos[h.end]
	handDir := grip.Sub(E)
	if handDir.LengthSquared() > 1e-5 {
		handDir = handDir.Normalize()
		_, restRot, _ := buildWorldFromLocal(r.skeleton, r.restLocal)
		restHandDir := buildRestDir(r, h.hand, h.end)
		q3 := quatFromTo(restHandDir, handDir)
		newRot := q3.Mul(restRot[h.hand])
		local[h.hand].Rotation = rot[h.end].Conjugate().Mul(newRot).Normalize()
	}
	return local
}

func buildRestDir(r *LocomotionRig, bone, parent int) maths.Vec3 {
	pos, _, _ := buildWorldFromLocal(r.skeleton, r.restLocal)
	return pos[bone].Sub(pos[parent]).Normalize()
}

// buildWorldFromLocal mirrors BuildPose's hierarchy accumulation while also
// returning per-bone world rotations needed by IK and secondary motion.
func buildWorldFromLocal(skeleton *Skeleton, local []maths.Transform) ([]maths.Vec3, []maths.Quat, error) {
	n := len(skeleton.Bones)
	pos := make([]maths.Vec3, n)
	rot := make([]maths.Quat, n)
	for i, bone := range skeleton.Bones {
		tr := maths.IdentityTransform()
		if i < len(local) {
			tr = local[i]
		}
		if bone.Parent < 0 {
			pos[i] = tr.Position
			rot[i] = tr.Rotation.Normalize()
		} else {
			p := int(bone.Parent)
			if p >= i || p < 0 {
				return nil, nil, fmt.Errorf("bone %q has invalid parent %d", bone.Name, bone.Parent)
			}
			pos[i] = pos[p].Add(rot[p].Rotate(tr.Position))
			rot[i] = rot[p].Mul(tr.Rotation).Normalize()
		}
	}
	return pos, rot, nil
}

func quatFromTo(a, b maths.Vec3) maths.Quat {
	if a.LengthSquared() < 1e-10 || b.LengthSquared() < 1e-10 {
		return maths.QIdentity()
	}
	a = a.Normalize()
	b = b.Normalize()
	dot := a.Dot(b)
	if dot > 0.99999 {
		return maths.QIdentity()
	}
	if dot < -0.99999 {
		axis := a.Cross(maths.V3(0, 1, 0))
		if axis.LengthSquared() < 1e-5 {
			axis = a.Cross(maths.V3(1, 0, 0))
		}
		return maths.QFromAxisAngle(axis.Normalize(), maths.Pi)
	}
	axis := a.Cross(b)
	angle := float32(math.Acos(float64(clampf(dot, -1, 1))))
	return maths.QFromAxisAngle(axis, angle)
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
