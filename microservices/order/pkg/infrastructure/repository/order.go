package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"order/pkg/domain/model"
)

type orderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) model.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) NextID(ctx context.Context) (uuid.UUID, error) {
	return uuid.NewV7()
}

func (r *orderRepository) Store(ctx context.Context, order *model.Order) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	orderQuery := `
		INSERT INTO orders (id, customer_id, status, created_at, updated_at, deleted_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			customer_id = VALUES(customer_id),
			status = VALUES(status),
			updated_at = VALUES(updated_at),
			deleted_at = VALUES(deleted_at)
	`

	_, err = tx.ExecContext(ctx, orderQuery,
		order.ID,
		order.CustomerID,
		int(order.Status),
		order.CreatedAt,
		order.UpdatedAt,
		order.DeletedAt,
	)
	if err != nil {
		return errors.Wrap(err, "failed to store order")
	}

	deleteItemsQuery := `DELETE FROM order_items WHERE order_id = ?`
	_, err = tx.ExecContext(ctx, deleteItemsQuery, order.ID)
	if err != nil {
		return errors.Wrap(err, "failed to delete existing order items")
	}

	if len(order.Items) > 0 {
		itemsQuery := `
			INSERT INTO order_items (id, order_id, product_id, price)
			VALUES (?, ?, ?, ?)
		`

		for _, item := range order.Items {
			_, err = tx.ExecContext(ctx, itemsQuery,
				item.ID,
				order.ID,
				item.ProductID,
				item.Price,
			)
			if err != nil {
				return errors.Wrap(err, "failed to store order item")
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

func (r *orderRepository) Find(ctx context.Context, id uuid.UUID) (*model.Order, error) {
	orderQuery := `
		SELECT id, customer_id, status, created_at, updated_at, deleted_at
		FROM orders
		WHERE id = ? AND deleted_at IS NULL
	`

	var order struct {
		ID         string       `db:"id"`
		CustomerID string       `db:"customer_id"`
		Status     int          `db:"status"`
		CreatedAt  time.Time    `db:"created_at"`
		UpdatedAt  time.Time    `db:"updated_at"`
		DeletedAt  sql.NullTime `db:"deleted_at"`
	}

	err := r.db.GetContext(ctx, &order, orderQuery, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrOrderNotFound
		}
		return nil, errors.Wrap(err, "failed to find order by id")
	}

	orderID, err := uuid.Parse(order.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse order id")
	}

	customerID, err := uuid.Parse(order.CustomerID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse customer id")
	}

	itemsQuery := `
		SELECT id, product_id, price
		FROM order_items
		WHERE order_id = ?
	`

	rows, err := r.db.QueryxContext(ctx, itemsQuery, order.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query order items")
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item struct {
			ID        string  `db:"id"`
			ProductID string  `db:"product_id"`
			Price     float64 `db:"price"`
		}

		err := rows.StructScan(&item)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan order item")
		}

		itemID, err := uuid.Parse(item.ID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse item id")
		}

		productID, err := uuid.Parse(item.ProductID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse product id")
		}

		items = append(items, model.Item{
			ID:        itemID,
			ProductID: productID,
			Price:     item.Price,
		})
	}

	return &model.Order{
		ID:         orderID,
		CustomerID: customerID,
		Status:     model.OrderStatus(order.Status),
		Items:      items,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
		DeletedAt:  nullTimeToPtr(order.DeletedAt),
	}, nil
}

func (r *orderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE orders
		SET deleted_at = ?
		WHERE id = ? AND deleted_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), id.String())
	if err != nil {
		return errors.Wrap(err, "failed to delete order")
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "failed to get rows affected")
	}

	if rowsAffected == 0 {
		return model.ErrOrderNotFound
	}

	return nil
}

func nullTimeToPtr(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}