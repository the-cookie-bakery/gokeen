package main

import (
	"math"

	maths "gokeen/engine/mathematics"
	"gokeen/gameplay/session"
)

// viewmodel spring constants. Tuned for quick recoil recovery with a small
// amount of secondary sway.
const (
	vmMainFOVDeg   = 75.0
	vmWeaponFOVDeg = 58.0
)

type spring1d struct {
	x, v float32
}

func (s *spring1d) step(dt, stiffness, damping float32) {
	if dt <= 0 {
		return
	}
	// Two substeps keep the springs stable across frame spikes.
	h := dt * 0.5
	for i := 0; i < 2; i++ {
		a := -stiffness*s.x - damping*s.v
		s.v += a * h
		s.x += s.v * h
	}
}

func (s *spring1d) impulse(vel float32) { s.v += vel }

type viewmodelState struct {
	kickBack  spring1d // forward/back recoil in camera space
	kickPitch spring1d // muzzle climb
	kickRoll  spring1d // tiny lateral recoil jitter
	swayYaw   spring1d // gun lags camera yaw
	swayPitch spring1d // gun lags camera pitch
	dip       spring1d // landing dip
	roll      spring1d // strafe/turn roll

	prevYaw, prevPitch float32
	initialized        bool
	bobPhase           float32
	bobWeight          float32
	shotCount          int
	reloadDrop         float32
}

type viewmodelInput struct {
	yaw, pitch      float32
	speed           float32
	forward, strafe float32
	grounded        bool
	alive           bool
	reloading       bool
	reloadTimer     float32
	reloadTime      float32
}

func newViewmodelState() *viewmodelState { return &viewmodelState{} }

func (v *viewmodelState) Reset() {
	if v == nil {
		return
	}
	*v = viewmodelState{}
}

// Kick triggers firing recoil. Alternating shots add a little lateral jitter.
func (v *viewmodelState) Kick() {
	if v == nil {
		return
	}
	v.shotCount++
	sign := float32(1)
	if v.shotCount%2 == 0 {
		sign = -1
	}
	v.kickBack.impulse(2.4)
	v.kickPitch.impulse(5.2)
	v.kickRoll.impulse(1.6 * sign)
}

// OnLand triggers a downward viewmodel dip scaled by fall strength.
func (v *viewmodelState) OnLand(strength float32) {
	if v == nil {
		return
	}
	if strength < 0 {
		strength = 0
	}
	if strength > 1 {
		strength = 1
	}
	v.dip.impulse(-(1.6 + 2.4*strength))
}

func wrapAngle(a float32) float32 {
	for a > maths.Pi {
		a -= 2 * maths.Pi
	}
	for a < -maths.Pi {
		a += 2 * maths.Pi
	}
	return a
}

func (v *viewmodelState) Update(dt float32, in viewmodelInput) {
	if v == nil || dt <= 0 {
		return
	}
	if dt > 0.05 {
		dt = 0.05
	}
	if !in.alive {
		*v = viewmodelState{}
		return
	}
	if !v.initialized {
		v.prevYaw, v.prevPitch = in.yaw, in.pitch
		v.initialized = true
	}
	dyaw := wrapAngle(in.yaw - v.prevYaw)
	dpitch := in.pitch - v.prevPitch
	v.prevYaw, v.prevPitch = in.yaw, in.pitch

	// Look-lag targets from angular velocity, clamped so fast flicks stay
	// readable instead of throwing the weapon off screen.
	invDT := 1 / dt
	yawTarget := clamp(-dyaw*invDT*0.014, -0.12, 0.12)
	pitchTarget := clamp(-dpitch*invDT*0.012, -0.10, 0.10)

	// Movement bob runs on ground speed and fades out in the air.
	wantBob := float32(0)
	if in.grounded && in.speed > 0.35 {
		wantBob = 1
	}
	v.bobWeight += (wantBob - v.bobWeight) * (1 - float32(math.Exp(-10*float64(dt))))
	if in.grounded && in.speed > 0.2 {
		v.bobPhase += in.speed * dt * 2.4
		for v.bobPhase > 2*maths.Pi {
			v.bobPhase -= 2 * maths.Pi
		}
	}
	rollTarget := clamp(-in.strafe*0.06-dyaw*invDT*0.012, -0.09, 0.09)

	// Reload envelope: dip, hold, settle.
	reload := float32(0)
	if in.reloading {
		progress := float32(0.5)
		if in.reloadTime > 0 {
			progress = clamp01f(1 - in.reloadTimer/in.reloadTime)
		}
		reload = float32(math.Sin(math.Pi * float64(progress)))
		if reload < 0 {
			reload = 0
		}
	}
	v.reloadDrop += (reload - v.reloadDrop) * (1 - float32(math.Exp(-18*float64(dt))))

	v.kickBack.step(dt, 300, 22)
	v.kickPitch.step(dt, 280, 20)
	v.kickRoll.step(dt, 260, 18)
	v.swayYaw.x += (yawTarget - v.swayYaw.x) * (1 - float32(math.Exp(-14*float64(dt))))
	v.swayYaw.step(dt, 150, 18)
	v.swayPitch.x += (pitchTarget - v.swayPitch.x) * (1 - float32(math.Exp(-14*float64(dt))))
	v.swayPitch.step(dt, 150, 18)
	v.dip.step(dt, 210, 16)
	v.roll.x += (rollTarget - v.roll.x) * (1 - float32(math.Exp(-12*float64(dt))))
	v.roll.step(dt, 140, 17)
}

func viewmodelInputFrom(human *session.Actor, hud *arenaHudState) viewmodelInput {
	var in viewmodelInput
	if hud != nil {
		in.yaw, in.pitch = hud.viewYaw, hud.viewPitch
	}
	if human == nil {
		return in
	}
	in.alive = human.Alive
	in.grounded = human.Grounded
	in.reloading = human.Reloading
	in.reloadTimer = human.ReloadTimer
	in.reloadTime = human.Weapon.ReloadTime
	in.speed = float32(math.Sqrt(float64(human.Velocity.X*human.Velocity.X + human.Velocity.Z*human.Velocity.Z)))
	if in.speed > 0.001 {
		aim := session.AimDirection(human.Yaw, 0)
		right := aim.Cross(maths.V3(0, 1, 0))
		if right.LengthSquared() > 1e-6 {
			right = right.Normalize()
			in.forward = (human.Velocity.X*aim.X + human.Velocity.Z*aim.Z) / in.speed
			in.strafe = (human.Velocity.X*right.X + human.Velocity.Z*right.Z) / in.speed
		}
	}
	return in
}

// Transform builds the world model matrix for the first-person gun. Lateral
// offsets and weapon size are scaled so the weapon is presented at a narrower
// effective FOV while sharing the world projection pipeline.
func (v *viewmodelState) Transform(eye, aim, right, camUp maths.Vec3) maths.Mat4 {
	if v == nil {
		return maths.M4Identity()
	}
	fovScale := float32(math.Tan(vmMainFOVDeg*0.5*math.Pi/180) / math.Tan(vmWeaponFOVDeg*0.5*math.Pi/180))
	bobX := float32(math.Sin(float64(v.bobPhase))) * 0.012 * v.bobWeight
	bobY := -float32(math.Abs(math.Sin(float64(v.bobPhase*2)))) * 0.012 * v.bobWeight

	lateral := 0.25*fovScale + v.swayYaw.x*0.22 + bobX + v.reloadDrop*0.04
	vertical := -0.20*fovScale - v.dip.x*0.045 + bobY + v.swayPitch.x*0.14 - v.reloadDrop*0.17
	forward := 0.52 - v.kickBack.x*0.022 - v.reloadDrop*0.05
	pos := eye.
		Add(right.Scale(lateral)).
		Add(camUp.Scale(vertical)).
		Add(aim.Scale(forward))

	pitchOff := -v.kickPitch.x*0.035 - v.swayPitch.x*0.55 - v.reloadDrop*0.45
	yawOff := v.swayYaw.x*0.75 + v.kickRoll.x*0.015
	rollOff := v.roll.x*0.8 + v.kickRoll.x*0.02 + v.reloadDrop*0.7
	localRot := maths.QFromEuler(pitchOff, yawOff, rollOff)
	rot := quatFromForward(aim).Mul(localRot)
	scale := 0.16 * fovScale
	return maths.M4Translate(pos).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
}
