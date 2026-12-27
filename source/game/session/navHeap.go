package session

type navHeap []navItem

func (h navHeap) Len() int { return len(h) }

func (h navHeap) Less(i, j int) bool { return h[i].f < h[j].f }

func (h navHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *navHeap) Push(x any) { *h = append(*h, x.(navItem)) }

func (h *navHeap) Pop() any {

	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item

}
