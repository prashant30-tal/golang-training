package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("inventory record not found")

type Store interface {
	SetStock(ctx context.Context, skuID uint64, quantity uint32) error
	FindBySKUID(ctx context.Context, skuID uint64) (*Stock, error)
	List(ctx context.Context) ([]Stock, error)
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) SetStock(
	ctx context.Context,
	skuID uint64,
	quantity uint32,
) error {
	query := `
		INSERT INTO inventory (sku_id, quantity)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE
			quantity = ?
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		skuID,
		quantity,
		quantity,
	)
	if err != nil {
		return fmt.Errorf("set stock: %w", err)
	}

	return nil
}

func (r *Repository) FindBySKUID(
	ctx context.Context,
	skuID uint64,
) (*Stock, error) {
	query := `
		SELECT id, sku_id, quantity, created_at, updated_at
		FROM inventory
		WHERE sku_id = ?
	`

	var stock Stock

	err := r.db.QueryRowContext(
		ctx,
		query,
		skuID,
	).Scan(
		&stock.ID,
		&stock.SKUID,
		&stock.Quantity,
		&stock.CreatedAt,
		&stock.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find inventory by SKU: %w", err)
	}

	return &stock, nil
}

func (r *Repository) List(ctx context.Context) ([]Stock, error) {
	query := `
		SELECT id, sku_id, quantity, created_at, updated_at
		FROM inventory
		ORDER BY sku_id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list inventory: %w", err)
	}
	defer rows.Close()

	records := make([]Stock, 0)

	for rows.Next() {
		var stock Stock

		err := rows.Scan(
			&stock.ID,
			&stock.SKUID,
			&stock.Quantity,
			&stock.CreatedAt,
			&stock.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan inventory record: %w", err)
		}

		records = append(records, stock)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate inventory records: %w", err)
	}

	return records, nil
}
