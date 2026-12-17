package catalogue

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrInvalidInput = errors.New("invalid input")

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) CreateProduct(
	ctx context.Context,
	req CreateProductRequest,
) (*Product, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Brand = strings.TrimSpace(req.Brand)
	req.Description = strings.TrimSpace(req.Description)

	if len(req.Name) < 2 || len(req.Name) > 150 {
		return nil, ErrInvalidInput
	}

	if len(req.Brand) < 2 || len(req.Brand) > 100 {
		return nil, ErrInvalidInput
	}

	product := &Product{
		Name:        req.Name,
		Brand:       req.Brand,
		Description: req.Description,
	}

	if err := s.store.CreateProduct(ctx, product); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}

	return product, nil
}

func (s *Service) ListProducts(
	ctx context.Context,
) ([]Product, error) {
	return s.store.ListProducts(ctx)
}

func (s *Service) GetProduct(
	ctx context.Context,
	id uint64,
) (*ProductDetailsResponse, error) {
	product, err := s.store.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	skus, err := s.store.ListSKUsByProductID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get product SKUs: %w", err)
	}

	return &ProductDetailsResponse{
		Product: *product,
		SKUs:    skus,
	}, nil
}

func (s *Service) AddSKU(
	ctx context.Context,
	productID uint64,
	req CreateSKURequest,
) (*SKU, error) {
	req.SKUCode = strings.TrimSpace(req.SKUCode)
	req.Color = strings.TrimSpace(req.Color)

	if len(req.SKUCode) < 3 || len(req.SKUCode) > 64 {
		return nil, ErrInvalidInput
	}

	if len(req.Color) < 2 || len(req.Color) > 50 {
		return nil, ErrInvalidInput
	}

	if req.StorageGB == 0 || req.PricePaise == 0 {
		return nil, ErrInvalidInput
	}

	// Ensure that the parent product exists.
	_, err := s.store.FindProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	sku := &SKU{
		ProductID:  productID,
		SKUCode:    req.SKUCode,
		Color:      req.Color,
		StorageGB:  req.StorageGB,
		PricePaise: req.PricePaise,
	}

	if err := s.store.CreateSKU(ctx, sku); err != nil {
		return nil, fmt.Errorf("create SKU: %w", err)
	}

	return sku, nil
}

func (s *Service) GetSKU(
	ctx context.Context,
	id uint64,
) (*SKU, error) {
	return s.store.FindSKUByID(ctx, id)
}
