package session

import maths "gokeen/engine/mathematics"

const (
	ElderMaxHits          = 10
	ElderCastTelegraph    = 0.55
	ElderCastCooldown     = 1.15
	ElderCastRange        = 14
	ElderWaveSpeed        = 10
	ElderWaveRadius       = 0.28
	ElderWaveLifetime     = 3.2
	ElderWaveDamage       = 10
	ElderConjureInterval  = 14
	ElderConjureFirstTime = 7
	ElderPatrolSpeed      = 0.20
)

// ElderDebt records how many landed hits the Elder owes one Keen attacker.
type ElderDebt struct {
	Target ActorID
	Owed   int
}

type elderWave struct {
	owner  ActorID
	target ActorID
	pos    maths.Vec3
	dir    maths.Vec3
	life   float32
}

type elderConjureRequest struct {
	owner ActorID
	item  string
}

var elderConjureItems = []string{"pizza", "battery", "soda", "chocolate", "teddy"}
