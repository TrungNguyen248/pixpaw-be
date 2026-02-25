package entity

import "github.com/google/uuid"


type CheckoutItemReq struct {
	VariantID uuid.UUID `json:"variant_id"`
	Quantity  int       `json:"quantity"`
}

type CheckoutItem struct {
	VariantID uuid.UUID `json:"variant_id"`
	Name      string    `json:"name"`
	Image     string    `json:"image"`
	Color     string    `json:"color"`
	Size      string    `json:"size"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	SubTotal  float64   `json:"sub_total"`
}

type CheckoutSession struct {
	SessionID string         `json:"session_id"`
	UserID    uuid.UUID         `json:"user_id"`
	Items     []CheckoutItem `json:"items"`
	Total     float64        `json:"total"`
	CreatedAt int64          `json:"created_at"`
}