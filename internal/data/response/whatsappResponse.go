package response

type WhatsappResponse struct {
	StatusCode int         `json:"StatusCode"`
	Message    string      `json:"message,omitempty"`
	Data       interface{} `json:"data,omitempty"`
}
