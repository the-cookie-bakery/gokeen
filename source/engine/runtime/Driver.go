package runtime

import "time"

// Driver abstracts the host window/platform from the runtime loop.
type Driver interface {
	Poll() (bool, error)

	Present() error

	Sleep(duration time.Duration)
}
