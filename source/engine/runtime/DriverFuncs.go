package runtime

import "time"

// DriverFuncs adapts callbacks into a Driver implementation.
type DriverFuncs struct {
	PollFunc    func() (bool, error)
	PresentFunc func() error
	SleepFunc   func(duration time.Duration)
}

// Poll invokes the poll callback.
func (d *DriverFuncs) Poll() (bool, error) {

	if d.PollFunc != nil {
		return d.PollFunc()
	} else {
		return false, nil
	}

}

// Present invokes the present callback.
func (d *DriverFuncs) Present() error {

	if d.PresentFunc != nil {
		return d.PresentFunc()
	} else {
		return nil
	}

}

// Sleep invokes the pacing callback.
func (d *DriverFuncs) Sleep(duration time.Duration) {

	if d.SleepFunc == nil {

		return
	}

	d.SleepFunc(duration)

}
