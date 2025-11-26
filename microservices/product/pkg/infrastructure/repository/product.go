package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"product/pkg/domain/model"
)

type productRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) model.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) NextID(ctx context.Context) (uuid.UUID, error) {
	return uuid.NewV7()
}

func (r *productRepository) Store(ctx context.Context, product *model.Product) error {
	query := `
		INSERT INTO products (id, name, price, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			name = VALUES(name),
			price = VALUES(price),
			updated_at = VALUES(updated_at),
			deleted_at = VALUES(deleted_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		product.ID,
		product.Name,
		product.Price,
		product.CreatedAt,
		product.UpdatedAt,
		product.DeletedAt,
	)

	return errors.Wrap(err, "failed to store product")
}

func (r *productRepository) Find(ctx context.Context, id uuid.UUID) (*model.Product, error) {
	query := `
		SELECT id, name, price, created_at, updated_at, deleted_at
		FROM products
		WHERE id = ? AND deleted_at IS NULL
	`

	var product struct {
		ID        string       `db:"id"`
		Name      string       `db:"name"`
		Price     float64      `db:"price"`
		CreatedAt time.Time    `db:"created_at"`
		UpdatedAt time.Time    `db:"updated_at"`
		DeletedAt sql.NullTime `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &product, query, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrProductNotFound
		}
		return nil, errors.Wrap(err, "failed to find product by id")
	}

	productID, err := uuid.Parse(product.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse product id")
	}

	return &model.Product{
		ID:        productID,
		Name:      product.Name,
		Price:     product.Price,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
		DeletedAt: nullTimeToPtr(product.DeletedAt),
	}, nil
}

func (r *productRepository) FindByName(ctx context.Context, name string) (*model.Product, error) {
	query := `
		SELECT id, name, price, created_at, updated_at, deleted_at
		FROM products
		WHERE name = ? AND deleted_at IS NULL
	`

	var product struct {
		ID        string       `db:"id"`
		Name      string       `db:"name"`
		Price     float64      `db:"price"`
		CreatedAt time.Time    `db:"created_at"`
		UpdatedAt time.Time    `db:"updated_at"`
		DeletedAt sql.NullTime `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &product, query, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrProductNotFound
		}
		return nil, errors.Wrap(err, "failed to find product by name")
	}

	productID, err := uuid.Parse(product.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse product id")
	}

	return &model.Product{
		ID:        productID,
		Name:      product.Name,
		Price:     product.Price,
		CreatedAt: product.CreatedAt,
		UpdatedAt: product.UpdatedAt,
		DeletedAt: nullTimeToPtr(product.DeletedAt),
	}, nil
}

func (r *productRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE products
		SET deleted_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), id.String())
	if err != nil {
		return errors.Wrap(err, "failed to delete product")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "failed to get rows affected")
	}

	if rowsAffected == 0 {
		return model.ErrProductNotFound
	}

	return nil
}

func nullTimeToPtr(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}