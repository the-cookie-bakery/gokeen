package harness

// Rejection is a stable, machine-readable refusal. Rejections never indicate a
// partial mutation.
type Rejection struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
