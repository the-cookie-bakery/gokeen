package viewmodel

import maths "gokeen/engine/mathematics"
import "math"

type State struct {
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

func NewState() *State {
	return &State{}
}

func (v *State) Reset() {

	if v == nil {
		return
	}
	*v = State{}

}

// Kick triggers firing recoil. Alternating shots add a little lateral jitter.
func (v *State) Kick() {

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
func (v *State) OnLand(strength float32) {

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

func (v *State) Update(dt float32, in Input) {

	if v == nil || dt <= 0 {
		return
	}
	if dt > 0.05 {
		dt = 0.05
	}
	if in.Alive == false {

		*v = State{}
		return

	}
	if v.initialized == false {

		v.prevYaw, v.prevPitch = in.Yaw, in.Pitch
		v.initialized = true

	}
	dyaw := wrapAngle(in.Yaw - v.prevYaw)
	dpitch := in.Pitch - v.prevPitch
	v.prevYaw, v.prevPitch = in.Yaw, in.Pitch

	// Look-lag targets from angular velocity, clamped so fast flicks stay
	// readable instead of throwing the weapon off screen.
	inv_dt := 1 / dt
	yaw_target := clamp(-dyaw*inv_dt*0.014, -0.12, 0.12)
	pitch_target := clamp(-dpitch*inv_dt*0.012, -0.10, 0.10)

	// Movement bob runs on ground speed and fades out in the air.
	want_bob := float32(0)
	if in.Grounded && in.Speed > 0.35 {
		want_bob = 1
	}
	v.bobWeight += (want_bob - v.bobWeight) * (1 - float32(math.Exp(-10*float64(dt))))
	if in.Grounded && in.Speed > 0.2 {

		v.bobPhase += in.Speed * dt * 2.4
		for v.bobPhase > 2*maths.Pi {
			v.bobPhase -= 2 * maths.Pi
		}

	}
	roll_target := clamp(-in.Strafe*0.06-dyaw*inv_dt*0.012, -0.09, 0.09)

	// Reload envelope: dip, hold, settle.
	reload := float32(0)
	if in.Reloading == true {

		progress := float32(0.5)
		if in.ReloadTime > 0 {
			progress = clamp01f(1 - in.ReloadTimer/in.ReloadTime)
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
	v.swayYaw.x += (yaw_target - v.swayYaw.x) * (1 - float32(math.Exp(-14*float64(dt))))
	v.swayYaw.step(dt, 150, 18)
	v.swayPitch.x += (pitch_target - v.swayPitch.x) * (1 - float32(math.Exp(-14*float64(dt))))
	v.swayPitch.step(dt, 150, 18)
	v.dip.step(dt, 210, 16)
	v.roll.x += (roll_target - v.roll.x) * (1 - float32(math.Exp(-12*float64(dt))))
	v.roll.step(dt, 140, 17)

}

// Transform builds the world model matrix for the first-person gun. Lateral
// offsets and weapon size are scaled so the weapon is presented at a narrower
// effective FOV while sharing the world projection pipeline.
func (v *State) Transform(eye, aim, right, cam_up maths.Vec3) maths.Mat4 {

	if v == nil {
		return maths.M4Identity()
	}
	fov_scale := float32(math.Tan(vmMainFOVDeg*0.5*math.Pi/180) / math.Tan(vmWeaponFOVDeg*0.5*math.Pi/180))
	bob_x := float32(math.Sin(float64(v.bobPhase))) * 0.012 * v.bobWeight
	bob_y := -float32(math.Abs(math.Sin(float64(v.bobPhase*2)))) * 0.012 * v.bobWeight

	lateral := 0.25*fov_scale + v.swayYaw.x*0.22 + bob_x + v.reloadDrop*0.04
	vertical := -0.20*fov_scale - v.dip.x*0.045 + bob_y + v.swayPitch.x*0.14 - v.reloadDrop*0.17
	forward := 0.52 - v.kickBack.x*0.022 - v.reloadDrop*0.05
	pos := eye.
		Add(right.Scale(lateral)).
		Add(cam_up.Scale(vertical)).
		Add(aim.Scale(forward))

	pitch_off := -v.kickPitch.x*0.035 - v.swayPitch.x*0.55 - v.reloadDrop*0.45
	yaw_off := v.swayYaw.x*0.75 + v.kickRoll.x*0.015
	roll_off := v.roll.x*0.8 + v.kickRoll.x*0.02 + v.reloadDrop*0.7
	local_rot := maths.QFromEuler(pitch_off, yaw_off, roll_off)
	rot := quatFromForward(aim).Mul(local_rot)
	scale := 0.16 * fov_scale
	return maths.M4Translate(pos).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))

}
