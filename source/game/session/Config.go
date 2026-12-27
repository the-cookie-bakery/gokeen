package session

// Config controls the initial composition of a session. ScoreLimit zero means
// an endless skirmish.
type Config struct {
	Players             []PlayerConfig
	YorpCount           int
	GargCount           int
	VorticonCount       int
	VorticonGruntCount  int
	VorticonNinjaCount  int
	RobotCount          int
	VorticonWomanCount  int
	RandomVorticonCount int
	Seed                uint64
	ScoreLimit          int
	FriendlyFire        bool
	// EntrySpawn optionally names an entity in the level where the first human
	// slot enters (sublevel doors / returns). Empty uses the normal spawns.
	EntrySpawn string
}
