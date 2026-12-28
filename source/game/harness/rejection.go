package gameharness

import "gokeen/harness"

func rejection(code, message string) *harness.Rejection {
	return &harness.Rejection{Code: code, Message: message}
}
