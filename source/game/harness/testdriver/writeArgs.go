package testdriver

import "gokeen/harness"
import "encoding/json"
import "fmt"

func writeArgs(revision harness.Revision, kind, target string, payload map[string]any) []byte {

	operation := map[string]any{"id": fmt.Sprintf("op-%d-%s", revision, kind), "kind": kind}
	if target != "" {
		operation["target"] = target
	}
	if payload != nil {
		operation["payload"] = payload
	}
	args, _ := json.Marshal(map[string]any{"expected_revision": revision, "operations": []map[string]any{operation}})
	return args

}
