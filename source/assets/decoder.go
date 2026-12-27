package assets

import maths "gokeen/engine/mathematics"
import "encoding/binary"
import "fmt"
import "math"

type decoder struct {
	buf []byte
	off int
	err error
}

func (d *decoder) fail(format string, args ...any) {
	if d.err == nil {
		d.err = fmt.Errorf(format, args...)
	}
}

func (d *decoder) bytes(n int) []byte {

	if d.err == nil {

		if n < 0 || d.off+n > len(d.buf) {

			d.fail("truncated data at offset %d (need %d, have %d)", d.off, n, len(d.buf)-d.off)
			return nil

		}
		v := d.buf[d.off : d.off+n]
		d.off += n
		return v

	} else {
		return nil
	}

}

func (d *decoder) u8() uint8 {

	b := d.bytes(1)
	if len(b) == 1 {
		return b[0]
	} else {
		return 0
	}

}

func (d *decoder) u32() uint32 {

	b := d.bytes(4)
	if len(b) == 4 {
		return binary.LittleEndian.Uint32(b)
	} else {
		return 0
	}

}

func (d *decoder) u64() uint64 {

	b := d.bytes(8)
	if len(b) == 8 {
		return binary.LittleEndian.Uint64(b)
	} else {
		return 0
	}

}

func (d *decoder) i32() int32 {
	return int32(d.u32())
}

func (d *decoder) f32() float32 {
	return math.Float32frombits(d.u32())
}

func (d *decoder) boolean() bool {
	return d.u8() != 0
}

func (d *decoder) str() string {

	n := d.u32()
	if d.err == nil {

		if n > maxString {

			d.fail("string too large: %d", n)
			return ""

		}
		return string(d.bytes(int(n)))

	} else {
		return ""
	}

}

func (d *decoder) count() int {

	n := d.u32()
	if d.err == nil {

		if n > maxItems {

			d.fail("item count too large: %d", n)
			return 0

		}
		return int(n)

	} else {
		return 0
	}

}

func (d *decoder) vec2() maths.Vec2 {
	return maths.Vec2{X: d.f32(), Y: d.f32()}
}

func (d *decoder) vec3() maths.Vec3 {
	return maths.Vec3{X: d.f32(), Y: d.f32(), Z: d.f32()}
}

func (d *decoder) quat() maths.Quat {
	return maths.Quat{W: d.f32(), X: d.f32(), Y: d.f32(), Z: d.f32()}
}

func (d *decoder) mat4() maths.Mat4 {

	var m maths.Mat4
	for i := range m {
		m[i] = d.f32()
	}
	return m

}

func (d *decoder) transform() maths.Transform {
	return maths.Transform{
		Position: d.vec3(),
		Rotation: d.quat(),
		Scale:    d.vec3(),
	}
}
