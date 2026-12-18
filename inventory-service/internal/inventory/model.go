package inventory

import "time"

type Stock struct {
	ID        uint64    `json:"id"`
	SKUID     uint64    `json:"sku_id"`
	Quantity  uint32    `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SetStockRequest struct {
	Quantity *uint32 `json:"quantity" binding:"required"`
}
