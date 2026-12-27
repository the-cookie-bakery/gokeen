package menu

func levelVisibleRows(w, h float32) int {

	list := levelListRect(w, h)
	n := int((list.H - 12) / 40)
	if n < 1 {
		n = 1
	}
	return n

}
