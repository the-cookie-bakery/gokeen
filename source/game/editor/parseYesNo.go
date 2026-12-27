package editor

import "strings"

func parseYesNo(v string) bool {

	v = strings.ToUpper(strings.TrimSpace(v))
	return v == "YES" || v == "TRUE" || v == "ON" || v == "1"

}
