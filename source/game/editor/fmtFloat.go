package editor

import "strconv"
import "strings"

func fmtFloat(v float32) string {

	s := strconv.FormatFloat(float64(v), 'f', 3, 32)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if (s == "-0" || s == "") == false {
		return s
	} else {
		return "0"
	}

}
