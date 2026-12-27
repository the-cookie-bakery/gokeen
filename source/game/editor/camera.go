package editor

import maths "gokeen/engine/mathematics"
import "math"

// camera is the editor's noclip fly camera.
type camera struct {
	position maths.Vec3
	yaw      float32
	pitch    float32
	speed    float32
}

// forward returns the normalized view direction.
func (c *camera) forward() maths.Vec3 {
	cy := float32(math.Cos(float64(c.yaw)))
	sy := float32(math.Sin(float64(c.yaw)))
	cp := float32(math.Cos(float64(c.pitch)))
	sp := float32(math.Sin(float64(c.pitch)))
	return maths.V3(sy*cp, sp, -cy*cp).Normalize()
}

// right returns the horizontal right vector.
func (c *camera) right() maths.Vec3 {
	return c.forward().Cross(maths.V3(0, 1, 0)).Normalize()
}

// update moves the fly camera from held keys.
func (c *camera) update(dt float32, keys map[int]bool) {
	speed := c.speed
	if keys[1073742049] || keys[1073742053] {

		speed *= 4
	}

	var move maths.Vec3
	fwd := maths.V3(c.forward().X, 0, c.forward().Z).Normalize()
	right := maths.V3(c.right().X, 0, c.right().Z).Normalize()
	if keys[int('w')] || keys[1073741906] {

		move = move.Add(fwd)
	}

	if keys[int('s')] || keys[1073741905] {

		move = move.Sub(fwd)
	}

	if keys[int('a')] || keys[1073741904] {

		move = move.Sub(right)
	}

	if keys[int('d')] || keys[1073741903] {

		move = move.Add(right)
	}

	if keys[int('q')] {

		move = move.Sub(maths.V3(0, 1, 0))
	}

	if keys[int('e')] {

		move = move.Add(maths.V3(0, 1, 0))
	}

	if move.LengthSquared() > 0 {

		c.position = c.position.Add(move.Normalize().Scale(speed * dt))
	}

	if keys[int('j')] {

		c.yaw += 1.5 * dt
	}

	if keys[int('l')] {

		c.yaw -= 1.5 * dt
	}

	if keys[int('i')] {

		c.pitch += 1.0 * dt
	}

	if keys[int('k')] {

		c.pitch -= 1.0 * dt
	}

	c.pitch = clamp(c.pitch, -1.4, 1.4)
}

// clamp restricts value to [minimum, maximum].
func clamp(value, minimum, maximum float32) float32 {
	if value < minimum {

		return minimum
	}

	if value > maximum {

		return maximum
	}

	return value
}
