package editor

func toggleYesNo(v string) string {

	if parseYesNo(v) == false {
		return "YES"
	} else {
		return "NO"
	}

}
