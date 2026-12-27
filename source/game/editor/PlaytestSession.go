package editor

import "gokeen/levels"

// PlaytestSession is a live in-process playtest scene driven by the editor's
// engine/runtime loop without blocking editor editing.
type PlaytestSession interface {
	Step(dt float32) error

	Render(alpha float32, frame_dt float32) error

	Poll() (PlaytestEvent, error)

	ApplyLevel(level *levels.Level) error

	SetEditing(editing bool)

	Close() error
}
