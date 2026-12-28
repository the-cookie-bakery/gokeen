package presentation

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"

// Fleet keeps emitters in level order so particle seeds are reproducible.
type Fleet []landedShip

type landedShip struct {
	ship  *Spaceship
	model maths.Mat4
}

func (ships Fleet) Update(sys *fx.System, dt float32) {
	for _, craft := range ships {
		craft.ship.Update(craft.model, sys, dt)
	}
}
