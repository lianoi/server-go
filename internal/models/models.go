package models

type Item struct {
	ItemID      string  `json:"itemId"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Available   bool    `json:"available"`
	Description string  `json:"description,omitempty"`
}

type GetItemResponse struct {
	Success bool   `json:"success"`
	Items   []Item `json:"items"`
}

type CreateItemRequest struct {
	Name        *string  `json:"name"`
	Price       *float64 `json:"price"`
	Available   *bool    `json:"available"`
	Description string   `json:"description,omitempty"`
}

type CreateItemResponse struct {
	Success bool   `json:"success"`
	ItemID  string `json:"itemId"`
}

type HealthCheckResponse struct {
	Status string `json:"status,omitempty"`
}
