package maths

type AxisAlignedBoundingBox struct {
	Min Vec3
	Max Vec3
}

func NewAABB(min, max Vec3) AxisAlignedBoundingBox {
	return AxisAlignedBoundingBox{Min: min, Max: max}
}

func (b AxisAlignedBoundingBox) IsValid() bool {
	return b.Min.X <= b.Max.X && b.Min.Y <= b.Max.Y && b.Min.Z <= b.Max.Z
}

func (b AxisAlignedBoundingBox) Center() Vec3 {
	return b.Min.Add(b.Max).Scale(0.5)
}

func (b AxisAlignedBoundingBox) Size() Vec3 {
	return b.Max.Sub(b.Min)
}

func (b AxisAlignedBoundingBox) Extents() Vec3 {
	return b.Size().Scale(0.5)
}

func (b AxisAlignedBoundingBox) Volume() float32 {

	s := b.Size()
	if (s.X < 0 || s.Y < 0 || s.Z < 0) == false {
		return s.X * s.Y * s.Z
	} else {
		return 0
	}

}

func (b AxisAlignedBoundingBox) SurfaceArea() float32 {

	s := b.Size()
	if (s.X < 0 || s.Y < 0 || s.Z < 0) == false {
		return 2 * (s.X*s.Y + s.Y*s.Z + s.Z*s.X)
	} else {
		return 0
	}

}

func (b AxisAlignedBoundingBox) ExpandByPoint(p Vec3) AxisAlignedBoundingBox {
	return AxisAlignedBoundingBox{Min: b.Min.Min(p), Max: b.Max.Max(p)}
}

func (b AxisAlignedBoundingBox) ExpandByAABB(o AxisAlignedBoundingBox) AxisAlignedBoundingBox {
	return AxisAlignedBoundingBox{Min: b.Min.Min(o.Min), Max: b.Max.Max(o.Max)}
}

func (b AxisAlignedBoundingBox) Expand(amount float32) AxisAlignedBoundingBox {

	d := V3(amount, amount, amount)
	return AxisAlignedBoundingBox{Min: b.Min.Sub(d), Max: b.Max.Add(d)}

}

func (b AxisAlignedBoundingBox) ContainsPoint(p Vec3) bool {
	return p.X >= b.Min.X && p.X <= b.Max.X &&
		p.Y >= b.Min.Y && p.Y <= b.Max.Y &&
		p.Z >= b.Min.Z && p.Z <= b.Max.Z
}

func (b AxisAlignedBoundingBox) Intersects(o AxisAlignedBoundingBox) bool {
	return b.Min.X <= o.Max.X && b.Max.X >= o.Min.X &&
		b.Min.Y <= o.Max.Y && b.Max.Y >= o.Min.Y &&
		b.Min.Z <= o.Max.Z && b.Max.Z >= o.Min.Z
}

func (b AxisAlignedBoundingBox) Translated(v Vec3) AxisAlignedBoundingBox {
	return AxisAlignedBoundingBox{Min: b.Min.Add(v), Max: b.Max.Add(v)}
}
