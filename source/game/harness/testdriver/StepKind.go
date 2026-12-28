// Package testdriver contains a seeded, public-API-only tool caller used to
// exercise the world harness without an LLM. It never receives backend,
// session, overlay, or ECS references.
package testdriver

// StepKind identifies the intent selected by one driver step.
type StepKind string

const (
	StepSpawnItem   StepKind = "spawn_item"
	StepPlaceTile   StepKind = "place_tile"
	StepBuildPath   StepKind = "build_path"
	StepCreateProp  StepKind = "create_entity"
	StepSetStyle    StepKind = "set_style"
	StepRemoveOwned StepKind = "remove_owned"
	StepForbidden   StepKind = "forbidden_remove"
)
