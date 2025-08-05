package entity

type QuoteReceive struct {
	Recipient Recipient `json:"recipient"`
	Volumes   []Volumes `json:"volumes"`
}
type Recipient struct {
	Address Address `json:"address"`
}
type Address struct {
	Zipcode string `json:"zipcode"`
}
type Volumes struct {
	Category      int     `json:"category"`
	Amount        int     `json:"amount"`
	UnitaryWeight float64 `json:"unitary_weight"`
	UnitaryPrice  float64 `json:"price"`
	Sku           string  `json:"sku"`
	Height        float64 `json:"height"`
	Width         float64 `json:"width"`
	Length        float64 `json:"length"`
}

type QuoteResponse struct {
	Carrier []CarrierResponse `json:"carrier"`
}
type CarrierResponse struct {
	Name     string  `json:"name"`
	Service  string  `json:"service"`
	Deadline int     `json:"deadline"`
	Price    float64 `json:"price"`
}
