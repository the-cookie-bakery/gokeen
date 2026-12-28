package harness

// Applied describes one committed root object. Object is the stable handle;
// Kind is the logical operation kind.
type Applied struct {
	OperationID string `json:"operation_id"`
	Object      string `json:"object"`
	Kind        string `json:"kind"`
}
