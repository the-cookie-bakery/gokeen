package animations

import maths "gokeen/engine/mathematics"
import "fmt"
import "math"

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

	if (skeleton == nil || len(skeleton.Bones) == 0) == false {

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
		if i, ok := idx[spec.Body]; ok == true {
			r.body = i
		} else {
			return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: body bone %q not found", spec.Name, spec.Body)
		}
		r.restLocal = make([]maths.Transform, len(skeleton.Bones))
		for i, b := range skeleton.Bones {
			r.restLocal[i] = b.Local
		}
		_, rest_rot, err := buildWorldFromLocal(skeleton, r.restLocal)
		if err == nil {

			r.restWorldRot = rest_rot
			rest_pos, _, _ := buildWorldFromLocal(skeleton, r.restLocal)
			for _, ls := range spec.Legs {

				leg := resolvedLeg{spec: ls, hip: -1, knee: -1, end: -1, foot: -1}
				var ok bool
				if leg.hip, ok = idx[ls.Hip]; ok == false {
					return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: hip bone %q not found", spec.Name, ls.Hip)
				} else if leg.knee, ok = idx[ls.Knee]; ok == false {
					return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: knee bone %q not found", spec.Name, ls.Knee)
				} else if leg.end, ok = idx[ls.End]; ok == false {
					return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: end bone %q not found", spec.Name, ls.End)
				} else {

					if ls.Foot != "" {
						if leg.foot, ok = idx[ls.Foot]; ok == false {
							return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: foot bone %q not found", spec.Name, ls.Foot)
						}
					}
					leg.hipRest = rest_pos[leg.hip]
					leg.restFoot = rest_pos[leg.end]
					leg.l1 = rest_pos[leg.knee].Sub(rest_pos[leg.hip]).Length()
					leg.l2 = rest_pos[leg.end].Sub(rest_pos[leg.knee]).Length()
					if (leg.l1 < 1e-4 || leg.l2 < 1e-4) == false {

						leg.reach = leg.l1 + leg.l2
						r.legs = append(r.legs, leg)

					} else {
						return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: degenerate leg %q", spec.Name, ls.Hip)
					}

				}

			}
			for _, as := range spec.Arms {

				bi, ok := idx[as.Bone]
				if ok == false {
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
				hi_hand, ok4 := idx[hs.Hand]
				if ok1 && ok2 && ok3 && ok4 {

					h := &resolvedHold{hip: hi, knee: ki, end: ei, hand: hi_hand, side: hs.Side, grip: hs.Grip}
					h.l1 = rest_pos[ki].Sub(rest_pos[hi]).Length()
					h.l2 = rest_pos[ei].Sub(rest_pos[ki]).Length()
					h.handLen = rest_pos[hi_hand].Sub(rest_pos[ei]).Length()
					if h.l1 > 1e-4 && h.l2 > 1e-4 {
						r.hold = h
					}

				}

			}
			for i, name := range spec.EyePivots {

				bi, ok := idx[name]
				if ok == false {
					continue
				}
				gaze_bone := bi
				if i < len(spec.GazeBones) {
					if gi, ok := idx[spec.GazeBones[i]]; ok == true {
						gaze_bone = gi
					}
				}
				factor := float32(1)
				if i%2 == 1 {
					factor = 0.88
				}
				var gaze_origin maths.Vec3
				if i < len(spec.GazeOrigins) {
					gaze_origin = spec.GazeOrigins[i]
				}
				r.eyes = append(r.eyes, eyeSpring{bone: bi, gazeBone: gaze_bone, gazeOrigin: gaze_origin, factor: factor})

			}
			for _, ss := range spec.Stalks {

				if len(ss.Bones) == 0 {
					continue
				}
				for _, name := range ss.Bones {
					if _, ok := idx[name]; ok == false {
						return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: stalk bone %q not found", spec.Name, name)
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

		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("animations.NewLocomotionRig: Rig %s: nil or empty skeleton", spec.Name)
	}

}

// BasePose samples an optional idle clip on the rig's skeleton. Pass the
// result to Evaluate to layer procedural locomotion over the authored pose.
func (r *LocomotionRig) BasePose(clip *Clip, time float32) []maths.Transform {

	if (r == nil || clip == nil) == false {
		return Sample(r.skeleton, clip, time)
	} else {
		return nil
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
func (r *LocomotionRig) ImpulseEyes(pitch_vel, roll_vel float32) {

	if r == nil {
		return
	}
	for i := range r.eyes {

		r.eyes[i].vel += pitch_vel
		r.eyes[i].rollVel += roll_vel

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

		rest_front := maths.V3(0, 0, -r.frontSign)
		if r.lookDir.LengthSquared() < 1e-8 {
			r.lookDir = rest_front
		}
		want_weight := in.LookWeight
		if want_weight < 0 {
			want_weight = 0
		}
		if want_weight > 1 {
			want_weight = 1
		}
		target_dir := rest_front
		if want_weight > 0 && in.LookDir.LengthSquared() > 1e-6 {

			d := in.LookDir.Normalize()
			// Clamp the angular offset from the rig's rest front axis.
			const max_look_angle = 1.0
			dot := rest_front.Dot(d)
			if dot > 1 {
				dot = 1
			}
			if dot < -1 {
				dot = -1
			}
			angle := float32(math.Acos(float64(dot)))
			if angle > max_look_angle {

				axis := rest_front.Cross(d)
				if axis.LengthSquared() < 1e-6 {
					axis = maths.V3(0, 1, 0)
				}
				d = maths.QFromAxisAngle(axis.Normalize(), max_look_angle).Rotate(rest_front)

			}
			target_dir = d

		} else {
			want_weight = 0
		}
		k := 1 - float32(math.Exp(-11*float64(dt)))
		r.lookDir = r.lookDir.Normalize().Lerp(target_dir, k).Normalize()
		r.lookWeight += (want_weight - r.lookWeight) * k
		r.hasLookTarget = in.HasLookTarget && want_weight > 0
		if r.hasLookTarget == true {
			r.lookTarget = in.LookTargetLocal
		}

	}
	if dt > 0 {
		// Distance-driven phase: steps stop when the actor stops and never
		// drift out of sync with actual ground speed.
		if in.Airborne == false && in.Speed > 0.15 {

			r.phase += in.Speed * dt / r.spec.CycleDistance
			for r.phase >= 1 {
				r.phase -= 1
			}

		}
		want := float32(0)
		if in.Airborne == false && in.Speed > 0.25 && (r.spec.CanJump == false || r.landingTimer <= .75*r.landingDur) {
			want = 1
		}
		blend := float32(1) - float32(math.Exp(-12*float64(dt)))
		r.moveWeight += (want - r.moveWeight) * blend
		if in.Airborne == true {

			r.airWeight += (1 - r.airWeight) * (1 - float32(math.Exp(-16*float64(dt))))
			r.landingTimer = 0

		} else {
			// Ground contact is a constraint, not a gradual fade out of flight.
			r.airWeight = 0
		}

		// Landing begins on the air->ground transition, using the fall speed
		// captured on the previous airborne frame.
		if r.wasAirborne && in.Airborne == false {

			if r.spec.CanJump == true {
				r.moveWeight = 0
			}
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
		if in.Airborne == true {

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

		inst_bob_vel := (bob - r.prevBob) / dt
		inst_sway_vel := (sway - r.prevSway) / dt
		smooth := float32(1) - float32(math.Exp(-18*float64(dt)))
		r.bobVel += (inst_bob_vel - r.bobVel) * smooth
		r.swayVel += (inst_sway_vel - r.swayVel) * smooth
		r.prevBob, r.prevSway = bob, sway

	}

	drive_pitch := r.bobVel * r.spec.EyeDrive
	idle := float32(math.Sin(float64(r.time*1.7))) * 0.018
	drive_pitch += idle
	drive_roll := r.swayVel * r.spec.EyeDrive * 0.8
	for i := range r.eyes {

		e := &r.eyes[i]
		// Sub-step the spring for stability across frame-rate spikes.
		steps := 2
		h := dt / float32(steps)
		for s := 0; s < steps; s++ {

			pa := e.angle - drive_pitch*e.factor
			acc := -r.spec.EyeStiffness*pa - r.spec.EyeDamping*e.vel
			e.vel += acc * h
			e.angle += e.vel * h
			if e.angle > 0.32 {
				e.angle, e.vel = 0.32, 0
			} else if e.angle < -0.32 {
				e.angle, e.vel = -0.32, 0
			}
			ra := e.roll - drive_roll*e.factor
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
	if r.spec.CanJump == true {

		if in.AuthoredAirPose == false {
			bob -= r.spec.LandingDrop * r.landingCurve()
		}
		if in.Airborne == true {
			// While airborne the body recovers its natural stance height and
			// rises slightly with tucked legs.
			bob = 0
		}

	}
	return bob, sway

}

func (r *LocomotionRig) landingCurve() float32 {

	if (r.spec.CanJump == false || r.landingTimer <= 0 || r.landingDur <= 0) == false {

		t := 1 - r.landingTimer/r.landingDur
		return float32(math.Sin(float64(math.Pi*t))) * r.landingStrength

	} else {
		return 0
	}

}

// Evaluate produces local bone transforms. base may be nil (bind pose) or an
// idle clip sample; body bob, leg IK, jump posing, arm balance and eye wobble
// are layered on top without mutating base.
func (r *LocomotionRig) Evaluate(base []maths.Transform) []maths.Transform {

	local := r.EvaluateBody(base)
	r.ApplyEyes(local)
	return local

}

// EvaluateBody leaves gaze correction until after any extra body motion.
// Call ApplyEyes on the final pose to aim from the actual eye positions.
func (r *LocomotionRig) EvaluateBody(base []maths.Transform) []maths.Transform {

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

	air_tuck := float32(0)
	air_fall := float32(0)
	jump_weight := r.airWeight
	if r.spec.CanJump && in.Airborne {
		// Peak tuck at the apex. Extend before contact, including long falls.
		v := in.VerticalVelocity / r.spec.JumpSpeed
		air_tuck = SmoothStep(1 - float32(math.Abs(float64(v))))
		air_fall = clamp01(-v)
		if in.AuthoredAirPose == false {
			lean -= 0.10 * air_tuck * jump_weight * fs
		}

	}
	lc := r.landingCurve()
	if lc > 0 && in.AuthoredAirPose == false {

		t := 1 - r.landingTimer/r.landingDur
		// Lean forward on impact then straighten during recovery.
		lean += -0.16 * lc * float32(math.Sin(float64(math.Pi*(0.25+0.75*t)))) * fs

	}

	// Gaze delta maps the rig's rest front axis onto the smoothed look target.
	rest_front := maths.V3(0, 0, -fs)
	look_delta := maths.QIdentity()
	if r.lookWeight > 0.0001 && r.lookDir.LengthSquared() > 1e-6 {

		d := r.lookDir.Normalize()
		look_delta = maths.QIdentity().Slerp(quatFromTo(rest_front, d), r.lookWeight)

	}
	body_look := maths.QIdentity().Slerp(look_delta, 0.18)
	if r.body >= 0 {
		// Body offsets are authored in model/world axes. Convert them into the
		// body bone's parent frame so rigs whose root bone has a non-identity
		// bind orientation still bob vertically and lean around the model axes.
		_, world_rot, _ := buildWorldFromLocal(r.skeleton, local)
		parent_rot := maths.QIdentity()
		if p := r.skeleton.Bones[r.body].Parent; p >= 0 {
			parent_rot = world_rot[p]
		}
		delta := body_look.Mul(maths.QFromEuler(lean, twist, roll))
		want_rot := delta.Mul(world_rot[r.body]).Normalize()
		local[r.body].Rotation = parent_rot.Conjugate().Mul(want_rot).Normalize()
		offset := parent_rot.Conjugate().Rotate(maths.V3(sway, bob, 0))
		local[r.body].Position = local[r.body].Position.Add(offset)

	}

	// Sample base pose first so planted targets stay independent of torso bob.
	planted_targets := make([]maths.Vec3, len(r.legs))
	stride := r.spec.Stance * r.spec.CycleDistance / (2 * r.spec.Scale)
	if r.spec.StrideMax > 0 && stride > r.spec.StrideMax {
		stride = r.spec.StrideMax
	}
	for i, leg := range r.legs {

		target := leg.restFoot
		leg_phase := r.phase
		if leg.spec.Side > 0 {
			leg_phase += 0.5
		}
		leg_phase -= float32(math.Floor(float64(leg_phase)))
		z_off, lift := gaitFootOffset(leg_phase, stride, r.spec.Lift, r.spec.Stance)
		target = target.Add(maths.V3(0, lift*r.moveWeight, z_off*r.moveWeight*fs))
		if r.spec.CanJump && in.Airborne {
			// Bend in the forward plane; lateral separation stays at bind width.
			tuck := maths.V3(0, r.spec.JumpLift*air_tuck, r.spec.JumpBack*air_tuck*fs)
			target = target.Lerp(leg.restFoot.Add(tuck), jump_weight)

		}
		planted_targets[i] = target

	}

	// Apply arms before the final IK solve so shoulders and body share one
	// consistent world pose.
	arm_raise := float32(0)
	arm_spread := float32(0)
	if r.spec.CanJump && in.AuthoredAirPose == false {

		if in.Airborne == true {
			// Arms swing up during launch, open for balance during the fall.
			arm_raise = (0.32 + 0.42*air_tuck + 0.25*air_fall) * jump_weight
			arm_spread = (0.18 + 0.22*air_fall) * jump_weight

		}
		arm_raise += 0.32 * lc
		arm_spread += 0.10 * lc

	}
	if len(r.arms) > 0 && (arm_raise != 0 || arm_spread != 0) {

		_, wr, _ := buildWorldFromLocal(r.skeleton, local)
		for _, arm := range r.arms {

			delta := maths.QFromAxisAngle(maths.V3(1, 0, 0), arm_raise*fs).
				Mul(maths.QFromAxisAngle(maths.V3(0, 0, 1), arm_spread*arm.side))
			want_rot := delta.Mul(wr[arm.bone]).Normalize()
			local[arm.bone].Rotation = wr[arm.parent].Conjugate().Mul(want_rot).Normalize()

		}

	}

	// Solve legs after body and arm transforms.
	for i := range r.legs {
		local = r.solveLeg(local, i, planted_targets[i])
	}

	// Weapon arm: keep the right hand at the gun grip while the body moves,
	// leans and pitches the aim. The left arm remains free for balance.
	if in.Holding && r.hold != nil {

		world_pos, _, _ := buildWorldFromLocal(r.skeleton, local)
		body_pos := world_pos[r.body]
		q_body := maths.QFromEuler(lean, twist, roll)
		kick := in.FireKick
		if kick < 0 {
			kick = 0
		}
		if kick > 1 {
			kick = 1
		}
		base_grip := r.hold.grip
		base_grip.Z *= fs
		grip_offset := base_grip.Add(maths.V3(0, 0.04*kick, 0.10*kick*fs))
		grip_local := maths.QFromAxisAngle(maths.V3(1, 0, 0), in.AimPitch*fs).Rotate(grip_offset)
		grip := body_pos.Add(q_body.Rotate(grip_local))
		local = r.solveHoldArm(local, grip)

	}

	// Curved eye stalks. The stem bows toward the look direction by distributing
	// incremental model-space bends along neck_01 → neck_02 → head. With no
	// focused target the stem performs a slow alert scan so the creature keeps
	// looking around with the bowed curve seen in the sprites.
	if len(r.stalks) > 0 {

		up := maths.V3(0, 1, 0)
		front := maths.V3(0, 0, -fs).Normalize()
		pitch_axis := front.Cross(up)
		if pitch_axis.LengthSquared() < 1e-6 {
			pitch_axis = maths.V3(1, 0, 0)
		}
		pitch_axis = pitch_axis.Normalize()
		look_w := clamp01(r.lookWeight)
		eff_dir := front
		if look_w > 0.001 && r.lookDir.LengthSquared() > 1e-6 {

			d := r.lookDir.Normalize()
			if look_w < 0.999 {
				eff_dir = front.Lerp(d, look_w).Normalize()
			} else {
				eff_dir = d
			}

		}
		horiz_len := float32(math.Sqrt(float64(eff_dir.X*eff_dir.X + eff_dir.Z*eff_dir.Z)))
		var yaw_angle, pitch_angle float32
		if horiz_len > 1e-6 {

			horiz := maths.V3(eff_dir.X/horiz_len, 0, eff_dir.Z/horiz_len)
			dot := float32(math.Max(-1, math.Min(1, float64(front.Dot(horiz)))))
			yaw_angle = float32(math.Acos(float64(dot)))
			if front.Cross(horiz).Y < 0 {
				yaw_angle = -yaw_angle
			}
			pitch_angle = float32(math.Atan2(float64(eff_dir.Y), float64(horiz_len)))

		}
		idle_w := (1 - look_w) * (1 - clamp01(r.moveWeight))
		if idle_w > 0.001 {

			ss := r.stalks[0].spec
			ph := float64(r.time) * 2 * math.Pi * float64(ss.IdleSpeed)
			idle_yaw := ss.IdleYaw * idle_w * (0.78*float32(math.Sin(ph)) + 0.22*float32(math.Sin(ph*0.43+1.2)))
			idle_pitch := ss.IdlePitch * idle_w * float32(math.Sin(ph*0.71+0.8))
			yaw_angle += idle_yaw
			pitch_angle += idle_pitch

		}
		side_dir := up.Cross(front)
		if side_dir.LengthSquared() < 1e-6 {
			side_dir = maths.V3(1, 0, 0)
		}
		side_dir = side_dir.Normalize()
		// Leaning a vertical stem sideways rotates around the horizontal axis
		// perpendicular to the lean direction (not around the vertical axis).
		lean_yaw_axis := up.Cross(side_dir).Normalize()
		for _, st := range r.stalks {

			ss := st.spec
			yaw := clampFloat(yaw_angle, -ss.MaxYaw, ss.MaxYaw)
			pitch := clampFloat(pitch_angle, -ss.MaxPitchDown, ss.MaxPitchUp)
			for i, bone_name := range ss.Bones {

				delta := maths.QFromAxisAngle(lean_yaw_axis, yaw*ss.YawWeights[i]).
					Mul(maths.QFromAxisAngle(side_dir, -pitch*ss.PitchWeights[i]))
				ApplyModelSpaceOffset(local, r.skeleton, bone_name, delta, maths.Vec3{})

			}

		}
		ss := r.stalks[0].spec
		yaw := clampFloat(yaw_angle, -ss.MaxYaw, ss.MaxYaw)
		pitch := clampFloat(pitch_angle, -ss.MaxPitchDown, ss.MaxPitchUp)
		r.gazeDir = maths.QFromAxisAngle(up, yaw).
			Mul(maths.QFromAxisAngle(pitch_axis, pitch)).
			Rotate(front).Normalize()

	}

	return local

}

// ApplyEyes layers spring motion and gaze onto an already posed skeleton.
func (r *LocomotionRig) ApplyEyes(local []maths.Transform) {

	if r == nil || len(local) != len(r.restLocal) {
		return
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
			want_rot := wobble.Mul(wr[e.bone]).Normalize()
			local[e.bone].Rotation = wr[p].Conjugate().Mul(want_rot).Normalize()

		}
		pos, wr, _ = buildWorldFromLocal(r.skeleton, local)
		rest_gaze := maths.V3(0, 0, -r.frontSign)
		for _, e := range r.eyes {

			gaze_bone := e.gazeBone
			if gaze_bone < 0 || gaze_bone >= len(wr) {
				gaze_bone = e.bone
			}
			// Turn the eye, not the stem: moving the pivot would also move
			// the ray origin and cancel the independent stalk motion.
			p := r.skeleton.Bones[gaze_bone].Parent
			if p < 0 {
				continue
			}
			world_mat := maths.Transform{Position: pos[gaze_bone], Rotation: wr[gaze_bone], Scale: maths.V3(1, 1, 1)}.Matrix()
			skin := world_mat.Mul(r.skeleton.Bones[gaze_bone].InverseBind)
			current_gaze := skin.TransformVector(rest_gaze)
			if current_gaze.LengthSquared() < 1e-8 {
				continue
			}
			current_gaze = current_gaze.Normalize()
			target_dir := r.lookDir
			if len(r.stalks) > 0 && r.gazeDir.LengthSquared() > 1e-6 {
				target_dir = r.gazeDir
			}
			if r.hasLookTarget && r.lookTarget.LengthSquared() > 1e-8 {

				eye_pos := skin.TransformPoint(e.gazeOrigin)
				if d := r.lookTarget.Sub(eye_pos); d.LengthSquared() > 1e-8 {
					target_dir = d.Normalize()
				}

			}
			if target_dir.LengthSquared() < 1e-8 {
				continue
			}
			target_dir = target_dir.Normalize()
			look_corr := maths.QIdentity().Slerp(quatFromTo(current_gaze, target_dir), r.lookWeight)
			want_rot := look_corr.Mul(wr[gaze_bone]).Normalize()
			local[gaze_bone].Rotation = wr[p].Conjugate().Mul(want_rot).Normalize()

		}

	}

}

func (r *LocomotionRig) solveLeg(local []maths.Transform, leg_index int, target maths.Vec3) []maths.Transform {

	leg := r.legs[leg_index]
	pos, rot, _ := buildWorldFromLocal(r.skeleton, local)
	H := pos[leg.hip]
	K := pos[leg.knee]
	F := pos[leg.end]

	l1, l2 := leg.l1, leg.l2
	d := target.Sub(H)
	dist := d.Length()
	max_dist := l1 + l2 - 1e-3
	min_dist := float32(math.Abs(float64(l1-l2))) + 1e-3
	if dist >= 1e-5 {

		if dist > max_dist {

			target = H.Add(d.Scale(max_dist / dist))
			dist = max_dist

		} else if dist < min_dist {

			target = H.Add(d.Scale(min_dist / dist))
			dist = min_dist

		}
		base_dir := target.Sub(H).Scale(1 / dist)
		// Knee pole points forward (-Z) with a slight outward bias so knees do not
		// fold inward when a foot crosses the body midline.
		pole := maths.V3(leg.spec.Side*0.12, -0.12, -r.frontSign)
		pole = pole.Sub(base_dir.Scale(pole.Dot(base_dir)))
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
		knee_target := H.Add(base_dir.Scale(a)).Add(pole.Scale(h))

		// Rotate the hip so the thigh points at the solved knee.
		q1 := quatFromTo(K.Sub(H), knee_target.Sub(H))
		if q1.LengthSquared() > 0 {

			new_rot := q1.Mul(rot[leg.hip])
			p := r.skeleton.Bones[leg.hip].Parent
			if p >= 0 {
				local[leg.hip].Rotation = rot[p].Conjugate().Mul(new_rot).Normalize()
			}

		}
		// Rebuild and rotate the knee so the lower leg reaches the target.
		pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
		K = pos[leg.knee]
		F = pos[leg.end]
		q2 := quatFromTo(F.Sub(K), target.Sub(K))
		if q2.LengthSquared() > 0 {

			new_rot := q2.Mul(rot[leg.knee])
			local[leg.knee].Rotation = rot[leg.hip].Conjugate().Mul(new_rot).Normalize()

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

	} else {
		return local
	}

}

func (r *LocomotionRig) solveHoldArm(local []maths.Transform, grip maths.Vec3) []maths.Transform {

	h := r.hold
	pos, rot, _ := buildWorldFromLocal(r.skeleton, local)
	H := pos[h.hip]
	// The hand extends beyond the wrist along the forearm. Aim the wrist so
	// the hand lands on the grip instead of overshooting it.
	dir := grip.Sub(H)
	if dir.LengthSquared() >= 1e-5 {

		dir = dir.Normalize()
		target := grip.Sub(dir.Scale(h.handLen * 0.86))
		d := target.Sub(H)
		dist := d.Length()
		if dist >= 1e-5 {

			l1, l2 := h.l1, h.l2
			max_dist := l1 + l2 - 1e-3
			min_dist := float32(math.Abs(float64(l1-l2))) + 1e-3
			if dist > max_dist {

				target = H.Add(d.Scale(max_dist / dist))
				dist = max_dist

			} else if dist < min_dist {

				target = H.Add(d.Scale(min_dist / dist))
				dist = min_dist

			}
			base_dir := target.Sub(H).Scale(1 / dist)
			// Elbows fold down and slightly outward.
			pole := maths.V3(h.side*0.65, -0.85, 0.15)
			pole = pole.Sub(base_dir.Scale(pole.Dot(base_dir)))
			if pole.LengthSquared() < 1e-5 {
				pole = maths.V3(0, -1, 0)
			}
			pole = pole.Normalize()
			a := (l1*l1 + dist*dist - l2*l2) / (2 * dist)
			h2 := l1*l1 - a*a
			if h2 < 0 {
				h2 = 0
			}
			knee_target := H.Add(base_dir.Scale(a)).Add(pole.Scale(float32(math.Sqrt(float64(h2)))))
			K := pos[h.knee]
			q1 := quatFromTo(K.Sub(H), knee_target.Sub(H))
			if q1.LengthSquared() > 0 {

				new_rot := q1.Mul(rot[h.hip])
				if p := r.skeleton.Bones[h.hip].Parent; p >= 0 {
					local[h.hip].Rotation = rot[p].Conjugate().Mul(new_rot).Normalize()
				}

			}
			pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
			K = pos[h.knee]
			F := pos[h.end]
			q2 := quatFromTo(F.Sub(K), target.Sub(K))
			if q2.LengthSquared() > 0 {

				new_rot := q2.Mul(rot[h.knee])
				local[h.knee].Rotation = rot[h.hip].Conjugate().Mul(new_rot).Normalize()

			}
			// Turn the hand so its long axis follows the aim direction toward the grip.
			pos, rot, _ = buildWorldFromLocal(r.skeleton, local)
			E := pos[h.end]
			hand_dir := grip.Sub(E)
			if hand_dir.LengthSquared() > 1e-5 {

				hand_dir = hand_dir.Normalize()
				_, rest_rot, _ := buildWorldFromLocal(r.skeleton, r.restLocal)
				rest_hand_dir := buildRestDir(r, h.hand, h.end)
				q3 := quatFromTo(rest_hand_dir, hand_dir)
				new_rot := q3.Mul(rest_rot[h.hand])
				local[h.hand].Rotation = rot[h.end].Conjugate().Mul(new_rot).Normalize()

			}
			return local

		} else {
			return local
		}

	} else {
		return local
	}

}
