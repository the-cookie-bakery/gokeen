package levels

type PickupProps struct {
	Item   string `json:"item"`
	Amount int    `json:"amount,omitempty"`
	Score  int    `json:"score,omitempty"`
}
