package editor

import "bytes"
import "encoding/json"

// formatScriptModule pretty-prints a script module for editing.
func formatScriptModule(raw json.RawMessage) string {

	if len(raw) != 0 {

		var out bytes.Buffer
		if err := json.Indent(&out, raw, "", "  "); err == nil {
			return out.String()
		} else {
			return string(raw)
		}

	} else {
		return ""
	}

}
