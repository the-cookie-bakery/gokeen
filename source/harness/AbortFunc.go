package harness

// AbortFunc releases any resources reserved while preparing a batch.
type AbortFunc func()
