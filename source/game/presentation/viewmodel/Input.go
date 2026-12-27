package viewmodel

type Input struct {
	Yaw, Pitch      float32
	Speed           float32
	Forward, Strafe float32
	Grounded        bool
	Alive           bool
	Reloading       bool
	ReloadTimer     float32
	ReloadTime      float32
}
