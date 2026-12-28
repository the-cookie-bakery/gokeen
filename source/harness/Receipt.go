package harness

// Receipt is returned by a successful mutation.
type Receipt struct {
	Revision Revision  `json:"revision"`
	Applied  []Applied `json:"applied"`
}
