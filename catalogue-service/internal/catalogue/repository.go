package catalogue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrDuplicateSKU = errors.New("SKU code already exists")
)

type Store interface {
	CreateProduct(ctx context.Context, product *Product) error
	ListProducts(ctx context.Context) ([]Product, error)
	FindProductByID(ctx context.Context, id uint64) (*Product, error)

	CreateSKU(ctx context.Context, sku *SKU) error
	ListSKUsByProductID(ctx context.Context, productID uint64) ([]SKU, error)
	FindSKUByID(ctx context.Context, id uint64) (*SKU, error)
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateProduct(
	ctx context.Context,
	product *Product,
) error {
	query := `
		INSERT INTO products (name, brand, description)
		VALUES (?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		product.Name,
		product.Brand,
		product.Description,
	)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get product ID: %w", err)
	}

	product.ID = uint64(id)

	return r.FindProductFields(ctx, product)
}

// FindProductFields loads the timestamps after creation.
func (r *Repository) FindProductFields(
	ctx context.Context,
	product *Product,
) error {
	query := `
		SELECT created_at, updated_at
		FROM products
		WHERE id = ?
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		product.ID,
	).Scan(
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("load product timestamps: %w", err)
	}

	return nil
}

func (r *Repository) ListProducts(
	ctx context.Context,
) ([]Product, error) {
	query := `
		SELECT id, name, brand, description, created_at, updated_at
		FROM products
		ORDER BY id DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]Product, 0)

	for rows.Next() {
		var p Product

		err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Brand,
			&p.Description,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}

		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *Repository) FindProductByID(
	ctx context.Context,
	id uint64,
) (*Product, error) {
	query := `
		SELECT id, name, brand, description, created_at, updated_at
		FROM products
		WHERE id = ?
	`

	var p Product

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.Name,
		&p.Brand,
		&p.Description,
		&p.CreatedAt,
		&p.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}

	return &p, nil
}

func (r *Repository) CreateSKU(
	ctx context.Context,
	sku *SKU,
) error {
	query := `
		INSERT INTO skus (
			product_id,
			sku_code,
			color,
			storage_gb,
			price_paise
		)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		sku.ProductID,
		sku.SKUCode,
		sku.Color,
		sku.StorageGB,
		sku.PricePaise,
	)

	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicateSKU
		}

		return fmt.Errorf("insert SKU: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get SKU ID: %w", err)
	}

	sku.ID = uint64(id)

	return r.FindSKUFields(ctx, sku)
}

func (r *Repository) FindSKUFields(
	ctx context.Context,
	sku *SKU,
) error {
	query := `
		SELECT created_at, updated_at
		FROM skus
		WHERE id = ?
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		sku.ID,
	).Scan(
		&sku.CreatedAt,
		&sku.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("load SKU timestamps: %w", err)
	}

	return nil
}

func (r *Repository) ListSKUsByProductID(
	ctx context.Context,
	productID uint64,
) ([]SKU, error) {
	query := `
		SELECT id, product_id, sku_code, color,
		       storage_gb, price_paise, created_at, updated_at
		FROM skus
		WHERE product_id = ?
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("list SKUs: %w", err)
	}
	defer rows.Close()

	skus := make([]SKU, 0)

	for rows.Next() {
		var sku SKU

		err := rows.Scan(
			&sku.ID,
			&sku.ProductID,
			&sku.SKUCode,
			&sku.Color,
			&sku.StorageGB,
			&sku.PricePaise,
			&sku.CreatedAt,
			&sku.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan SKU: %w", err)
		}

		skus = append(skus, sku)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate SKUs: %w", err)
	}

	return skus, nil
}

func (r *Repository) FindSKUByID(
	ctx context.Context,
	id uint64,
) (*SKU, error) {
	query := `
		SELECT id, product_id, sku_code, color,
		       storage_gb, price_paise, created_at, updated_at
		FROM skus
		WHERE id = ?
	`

	var sku SKU

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&sku.ID,
		&sku.ProductID,
		&sku.SKUCode,
		&sku.Color,
		&sku.StorageGB,
		&sku.PricePaise,
		&sku.CreatedAt,
		&sku.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find SKU: %w", err)
	}

	return &sku, nil
}

// Keep the strings import out if your editor reports it unused.
var _ = strings.TrimSpace
var _ = time.Time{}
