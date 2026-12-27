package script

// Timer is one scheduled script event.
type Timer struct {
	ID        string
	Event     string
	Args      Args
	Remaining float32
	Repeat    float32
}
