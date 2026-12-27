package ecs

// CommandQueue accumulates deferred world mutations in FIFO order.
type CommandQueue struct {
	commands []Command
}

// NewCommandQueue allocates an empty command queue.
func NewCommandQueue() *CommandQueue {
	return &CommandQueue{}
}

// Push appends one command.
func (q *CommandQueue) Push(command Command) {

	if q == nil || command == nil {

		return
	}

	q.commands = append(q.commands, command)

}

// Len returns the number of queued commands.
func (q *CommandQueue) Len() int {

	if q == nil {

		return 0
	}

	return len(q.commands)

}

// Apply all pending commands in order and clear the queue. Commands added
// during Apply run in the same batch unless Apply is called iteratively by a
// caller that wants bounded draining; Apply captures the current length first.
func (q *CommandQueue) Apply(world *World) {

	if q == nil || world == nil {

		return
	}

	n := len(q.commands)
	for i := 0; i < n; i++ {

		q.commands[i].Apply(world)
	}

	if n == len(q.commands) {

		q.commands = q.commands[:0]
		return

	}

	q.commands = append([]Command(nil), q.commands[n:]...)

}
