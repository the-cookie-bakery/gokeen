package assets

import maths "gokeen/engine/mathematics"
import "encoding/binary"
import "fmt"
import "math"

type encoder struct {
	buf []byte
	err error
}

func (e *encoder) bytes(v []byte) {
	e.buf = append(e.buf, v...)
}

func (e *encoder) u8(v uint8) {
	e.buf = append(e.buf, v)
}

func (e *encoder) u32(v uint32) {

	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	e.buf = append(e.buf, b[:]...)

}

func (e *encoder) u64(v uint64) {

	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], v)
	e.buf = append(e.buf, b[:]...)

}

func (e *encoder) i32(v int32) {
	e.u32(uint32(v))
}

func (e *encoder) f32(v float32) {
	e.u32(math.Float32bits(v))
}

func (e *encoder) boolean(is_v bool) {
	if is_v == true {
		e.u8(1)
	} else {
		e.u8(0)
	}
}

func (e *encoder) str(v string) {

	if len(v) > maxString {

		e.err = fmt.Errorf("assets.encoder.Str: String too large: %d", len(v))
		return

	}
	e.u32(uint32(len(v)))
	e.bytes([]byte(v))

}

func (e *encoder) vec2(v maths.Vec2) {

	e.f32(v.X)
	e.f32(v.Y)

}

func (e *encoder) vec3(v maths.Vec3) {

	e.f32(v.X)
	e.f32(v.Y)
	e.f32(v.Z)

}

func (e *encoder) quat(v maths.Quat) {

	e.f32(v.W)
	e.f32(v.X)
	e.f32(v.Y)
	e.f32(v.Z)

}

func (e *encoder) mat4(v maths.Mat4) {
	for _, f := range v {
		e.f32(f)
	}
}

func (e *encoder) transform(v maths.Transform) {

	e.vec3(v.Position)
	e.quat(v.Rotation)
	e.vec3(v.Scale)

}
