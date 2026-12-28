package gameharness

import "gokeen/levels"

// ApplyFunc installs a committed effective level into an external runtime. It
// must validate before changing runtime state and return an error without side
// effects when installation fails.
type ApplyFunc func(previous, next *levels.Level) error
