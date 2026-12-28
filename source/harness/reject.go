package harness

func reject(code, message string) *Rejection {
	return &Rejection{Code: code, Message: message}
}
