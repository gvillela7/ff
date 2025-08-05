package entity

type SimulateRequest struct {
	Shipper        Shipper           `json:"shipper"`
	Recipient      RecipientSimulate `json:"recipient"`
	Dispatchers    []Dispatchers     `json:"dispatchers"`
	SimulationType []int             `json:"simulation_type"`
}

type Shipper struct {
	RegisteredNumber string `json:"registered_number"`
	Token            string `json:"token"`
	PlatformCode     string `json:"platform_code"`
}
type RecipientSimulate struct {
	Zipcode int `json:"zipcode"`
}

type Dispatchers struct {
	RegisteredNumber string            `json:"registered_number"`
	Zipcode          int               `json:"zipcode"`
	Volumes          []VolumesSimulate `json:"volumes"`
}

type VolumesSimulate struct {
	Category      string  `json:"category"`
	Amount        int     `json:"amount"`
	UnitaryWeight float64 `json:"unitary_weight"`
	UnitaryPrice  float64 `json:"unitary_price"`
	Sku           string  `json:"sku"`
	Height        float64 `json:"height"`
	Width         float64 `json:"width"`
	Length        float64 `json:"length"`
}

type SimulateResponse struct {
	Dispatchers []DispatchersResponse `json:"dispatchers"`
}
type DispatchersResponse struct {
	Offers []Offers `json:"offers"`
}
type Offers struct {
	Offer                       int                         `json:"offer"`
	Carrier                     Carrier                     `json:"carrier"`
	Service                     string                      `json:"service"`
	CostPrice                   float64                     `json:"cost_price"`
	FinalPrice                  float64                     `json:"final_price"`
	CarrierOriginalDeliveryTime CarrierOriginalDeliveryTime `json:"carrier_original_delivery_time"`
}
type Carrier struct {
	Name             string `json:"name"`
	RegisteredNumber string `json:"registered_number"`
	StateInscription string `json:"state_inscription"`
	Reference        int    `json:"reference"`
	CompanyName      string `json:"company_name"`
}
type CarrierOriginalDeliveryTime struct {
	Days int `json:"days"`
}
