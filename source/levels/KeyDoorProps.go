package levels

// KeyDoorProps describes a colored keycard door. The door blocks actors until
// one enters its volume carrying the matching key, which is consumed.
type KeyDoorProps struct {
	VolumeProps
	Key string `json:"key"`
}
