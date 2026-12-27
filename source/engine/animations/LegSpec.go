package animations

// LegSpec maps one leg chain onto skeleton bones. Hip and Knee drive the
// two-bone IK chain; End is the ankle/foot bone IK reaches, and Foot (optional)
// is kept level with the ground as it moves.
type LegSpec struct {
	Hip, Knee, End, Foot string
	Side                 float32
}
