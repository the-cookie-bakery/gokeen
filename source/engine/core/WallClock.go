package core

import "time"

type WallClock struct {
	last time.Time
}

func NewWallClock() *WallClock {
	return &WallClock{last: time.Now()}
}

func (w *WallClock) Delta() float64 {

	now := time.Now()
	d := now.Sub(w.last).Seconds()
	w.last = now
	return d

}
