package catalogue

import "time"

type Product struct {
	ID          uint64    `json:"id"`
	Name        string    `json:"name"`
	Brand       string    `json:"brand"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SKU struct {
	ID         uint64    `json:"id"`
	ProductID  uint64    `json:"product_id"`
	SKUCode    string    `json:"sku_code"`
	Color      string    `json:"color"`
	StorageGB  uint32    `json:"storage_gb"`
	PricePaise uint64    `json:"price_paise"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=150"`
	Brand       string `json:"brand" binding:"required,min=2,max=100"`
	Description string `json:"description" binding:"max=2000"`
}

type CreateSKURequest struct {
	SKUCode    string `json:"sku_code" binding:"required,min=3,max=64"`
	Color      string `json:"color" binding:"required,min=2,max=50"`
	StorageGB  uint32 `json:"storage_gb" binding:"required,oneof=64 128 256 512 1024"`
	PricePaise uint64 `json:"price_paise" binding:"required,gt=0"`
}

type ProductDetailsResponse struct {
	Product Product `json:"product"`
	SKUs    []SKU   `json:"skus"`
}
