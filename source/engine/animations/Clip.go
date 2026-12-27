package animations

type Clip struct {
	ID       ClipID
	Name     string
	Duration float32
	Loop     bool
	Tracks   []BoneTrack
}
