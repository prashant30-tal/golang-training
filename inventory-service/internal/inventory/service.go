package inventory

import (
	"context"
	"errors"
	"fmt"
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

func (s *Service) SetStock(
	ctx context.Context,
	skuID uint64,
	quantity uint32,
) (*Stock, error) {
	if skuID == 0 {
		return nil, ErrInvalidInput
	}

	if err := s.store.SetStock(ctx, skuID, quantity); err != nil {
		return nil, fmt.Errorf("set stock: %w", err)
	}

	stock, err := s.store.FindBySKUID(ctx, skuID)
	if err != nil {
		return nil, fmt.Errorf("fetch updated stock: %w", err)
	}

	return stock, nil
}

func (s *Service) GetStock(
	ctx context.Context,
	skuID uint64,
) (*Stock, error) {
	if skuID == 0 {
		return nil, ErrInvalidInput
	}

	return s.store.FindBySKUID(ctx, skuID)
}

func (s *Service) ListStock(
	ctx context.Context,
) ([]Stock, error) {
	return s.store.List(ctx)
}
