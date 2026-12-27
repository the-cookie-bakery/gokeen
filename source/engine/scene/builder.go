package scene

import "fmt"
import "gokeen/engine/ecs"
import "gokeen/engine/physics"

// Builder assembles a world from a definition and first-class prefabs while
// maintaining stable source-ID to entity-handle bindings.
type Builder struct {
	world    *ecs.World
	physics  *physics.World
	queue    *ecs.CommandQueue
	registry *Registry
	ids      map[string]ecs.EntityID
	created  map[string][]ecs.EntityID
	prefabs  map[string]Prefab
}

// NewBuilder creates a scene builder over existing engine state.
func NewBuilder(world *ecs.World, physics_world *physics.World, registry *Registry) *Builder {
	if world == nil {

		world = ecs.NewWorld()
	}

	if physics_world == nil {

		physics_world = physics.NewWorld(nil)
	}

	if registry == nil {

		registry = NewRegistry()
	}

	return &Builder{
		world:    world,
		physics:  physics_world,
		queue:    ecs.NewCommandQueue(),
		registry: registry,
		ids:      make(map[string]ecs.EntityID),
		created:  make(map[string][]ecs.EntityID),
		prefabs:  make(map[string]Prefab),
	}
}

// World returns the ECS world.
func (b *Builder) World() *ecs.World {
	return b.world
}

// Physics returns the physics world.
func (b *Builder) Physics() *physics.World {
	return b.physics
}

// Queue returns the deferred command queue.
func (b *Builder) Queue() *ecs.CommandQueue {
	return b.queue
}

// BindID associates a stable source ID with an entity handle.
func (b *Builder) BindID(source_id string, entity_id ecs.EntityID) {
	if source_id == "" {

		return
	}

	b.ids[source_id] = entity_id
}

// ResolveID returns the entity bound to a stable source ID.
func (b *Builder) ResolveID(source_id string) (ecs.EntityID, bool) {
	entity_id, ok := b.ids[source_id]
	return entity_id, ok
}

// Entity returns an entity bound to a source ID.
func (b *Builder) Entity(source_id string) (ecs.EntityID, bool) {
	return b.ResolveID(source_id)
}

// Build spawns all placements, applies deferred commands, then runs linker
// hooks in placement order. It returns the created entities per placement ID.
func (b *Builder) Build(definition *Definition) (map[string][]ecs.EntityID, error) {
	if definition == nil {

		return b.created, nil
	}

	order := make([]Placement, 0, len(definition.Placements))
	prefab_by_id := make(map[string]Prefab)
	for _, placement := range definition.Placements {
		if placement.Prefab == "" {

			return nil, fmt.Errorf("SCENE: placement %q has no prefab", placement.ID)
		}

		prefab, ok := b.registry.Prefab(placement.Prefab)
		if ok == false {

			return nil, fmt.Errorf("SCENE: placement %q references unknown prefab %q", placement.ID, placement.Prefab)
		}

		entities, err := prefab.Spawn(b, placement)
		if err != nil {

			return nil, fmt.Errorf("SCENE: placement %q prefab %q: %w", placement.ID, placement.Prefab, err)
		}

		if placement.ID != "" && len(entities) > 0 {

			b.BindID(placement.ID, entities[0])
		}

		if placement.ID != "" {

			b.created[placement.ID] = append([]ecs.EntityID(nil), entities...)
		}

		order = append(order, placement)
		prefab_by_id[placement.ID] = prefab
	}

	b.queue.Apply(b.world)
	for _, placement := range order {
		prefab := prefab_by_id[placement.ID]
		linker, can_link := prefab.(Linker)
		if can_link == false {

			continue
		}

		if err := linker.Link(b, b.created[placement.ID]); err != nil {

			return nil, fmt.Errorf("SCENE: link placement %q: %w", placement.ID, err)
		}
	}

	return b.created, nil
}

// Entities returns entities created for a placement ID.
func (b *Builder) Entities(source_id string) []ecs.EntityID {
	return append([]ecs.EntityID(nil), b.created[source_id]...)
}

// Spawn instantiates one prefab immediately, applies queued commands, runs
// optional linker hooks, and binds the authored source ID.
func (b *Builder) Spawn(prefab_type string, placement Placement) ([]ecs.EntityID, error) {
	prefab, ok := b.registry.Prefab(prefab_type)
	if ok == false {

		return nil, fmt.Errorf("SCENE: unknown prefab %q", prefab_type)
	}

	if placement.Prefab == "" {

		placement.Prefab = prefab_type
	}

	entities, err := prefab.Spawn(b, placement)
	if err != nil {

		return nil, fmt.Errorf("SCENE: spawn %q: %w", prefab_type, err)
	}

	if placement.ID != "" && len(entities) > 0 {

		b.BindID(placement.ID, entities[0])
		b.created[placement.ID] = append([]ecs.EntityID(nil), entities...)
	}

	b.queue.Apply(b.world)
	if linker, can_link := prefab.(Linker); can_link == true {

		if err := linker.Link(b, entities); err != nil {

			return nil, fmt.Errorf("SCENE: link %q: %w", placement.ID, err)
		}
	}

	return entities, nil
}

// UnbindID removes a source-ID binding and its created-entity record.
func (b *Builder) UnbindID(source_id string) {
	if b == nil || source_id == "" {

		return
	}

	delete(b.ids, source_id)
	delete(b.created, source_id)
}
