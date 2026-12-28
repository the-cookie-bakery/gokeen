package gameharness

type planQueue []*planItem

func (q planQueue) Len() int { return len(q) }

func (q planQueue) Less(i, j int) bool {

	qi, qj := q[i], q[j]
	if qi.placements == qj.placements {

		if qi.steps == qj.steps {

			if qi.node.X == qj.node.X {

				if qi.node.Y != qj.node.Y {
					return qi.node.Y < qj.node.Y
				}
				return qi.node.Z < qj.node.Z

			} else {
				return qi.node.X < qj.node.X

			}
		} else {
			return qi.steps < qj.steps

		}
	} else {
		return qi.placements < qj.placements
	}

}

func (q planQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i]; q[i].index = i; q[j].index = j }

func (q *planQueue) Push(value any) { *q = append(*q, value.(*planItem)) }

func (q *planQueue) Pop() any {

	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last

}
