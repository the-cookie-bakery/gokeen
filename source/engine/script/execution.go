package script

import "gokeen/engine/camera"
import "gokeen/engine/ecs"

// Resolver maps stable source/entity IDs to live ECS handles.
type Resolver func(source_id string) (ecs.EntityID, bool)

// CameraSink accepts camera requests emitted by scripts.
type CameraSink func(request camera.Request)

// Execution is the concrete script Context used for one module run.
type Execution struct {
	world        *ecs.World
	queue        *ecs.CommandQueue
	resolver     Resolver
	camera_sink  CameraSink
	time         float32
	emitted      []Emitted
	camera_queue []camera.Request
	spawner      func(request SpawnRequest) (ecs.EntityID, error)
}

// NewExecution constructs a script execution context.
func NewExecution(world *ecs.World, queue *ecs.CommandQueue, resolver Resolver, camera_sink CameraSink, time_seconds float32) *Execution {
	if queue == nil {

		queue = ecs.NewCommandQueue()
	}

	return &Execution{
		world:       world,
		queue:       queue,
		resolver:    resolver,
		camera_sink: camera_sink,
		time:        time_seconds,
	}
}

// World returns the ECS world visible to scripts.
func (e *Execution) World() *ecs.World {
	return e.world
}

// Queue returns the deferred command queue.
func (e *Execution) Queue() *ecs.CommandQueue {
	return e.queue
}

// Resolve looks up a stable source ID.
func (e *Execution) Resolve(source_id string) (ecs.EntityID, bool) {
	if e.resolver == nil {

		return 0, false
	}

	return e.resolver(source_id)
}

// Emit records an outgoing script event.
func (e *Execution) Emit(event string, data Args) {
	e.emitted = append(e.emitted, Emitted{Event: event, Args: cloneArgs(data)})
}

// RequestCamera forwards a camera request to the presentation director.
func (e *Execution) RequestCamera(request camera.Request) {
	e.camera_queue = append(e.camera_queue, request)
	if e.camera_sink != nil {

		e.camera_sink(request)
	}
}

// SetSpawner installs the host prefab spawn callback.
func (e *Execution) SetSpawner(spawner func(request SpawnRequest) (ecs.EntityID, error)) *Execution {
	e.spawner = spawner
	return e
}

// Spawn instantiates a predefined prefab through the host builder.
func (e *Execution) Spawn(request SpawnRequest) (ecs.EntityID, error) {
	if e == nil || e.spawner == nil {

		return 0, nil
	}

	return e.spawner(request)
}

// Time returns the current simulation time.
func (e *Execution) Time() float32 {
	return e.time
}

// Emitted returns a copy of events produced during execution.
func (e *Execution) Emitted() []Emitted {
	return append([]Emitted(nil), e.emitted...)
}

// TakeEmitted returns and clears events produced during execution.
func (e *Execution) TakeEmitted() []Emitted {
	if e == nil || len(e.emitted) == 0 {

		return nil
	}

	out := append([]Emitted(nil), e.emitted...)
	e.emitted = e.emitted[:0]
	return out
}

// CameraRequests returns a copy of camera requests produced during execution.
func (e *Execution) CameraRequests() []camera.Request {
	return append([]camera.Request(nil), e.camera_queue...)
}

// cloneArgs copies an argument map so recorded events remain stable.
func cloneArgs(source Args) Args {
	if source == nil {

		return nil
	}

	out := make(Args, len(source))
	for key, value := range source {

		out[key] = value
	}

	return out
}
