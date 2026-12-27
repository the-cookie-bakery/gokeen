package levels

// KeyCard describes one keycard color identity. Letter is the printed/UI
// label (A-H), ID is the canonical lower-case identifier, and Color is the
// legacy color alias kept for authored levels and pickups.
type KeyCard struct {
	ID     string
	Letter string
	Color  string
}

var keyCards = []KeyCard{
	{ID: "a", Letter: "A", Color: "yellow"},
	{ID: "b", Letter: "B", Color: "red"},
	{ID: "c", Letter: "C", Color: "green"},
	{ID: "d", Letter: "D", Color: "blue"},
	{ID: "e", Letter: "E", Color: "magenta"},
	{ID: "f", Letter: "F", Color: "orange"},
	{ID: "g", Letter: "G", Color: "brown"},
	{ID: "h", Letter: "H", Color: "cyan"},
}
