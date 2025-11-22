package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"

	"order/pkg/domain/model"
)

// orderRepository - реализация репозитория заказов для работы с MySQL
type orderRepository struct {
	db *sql.DB
}

// NewOrderRepository - создает новый экземпляр репозитория заказов
func NewOrderRepository(db *sql.DB) model.OrderRepository {
	return &orderRepository{
		db: db,
	}
}

// NextID - генерирует следующий уникальный идентификатор
func (r *orderRepository) NextID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

// Store - сохраняет заказ в базе данных
func (r *orderRepository) Store(order *model.Order) error {
	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback()

	// Если заказ новый (не существует в базе), создаем его
	// Иначе обновляем существующий
	exists, err := r.orderExists(tx, order.ID)
	if err != nil {
		return errors.Wrap(err, "failed to check if order exists")
	}

	if !exists {
		// Создаем новый заказ
		err = r.createOrder(tx, order)
	} else {
		// Обновляем существующий заказ
		err = r.updateOrder(tx, order)
	}
	if err != nil {
		return errors.Wrap(err, "failed to store order")
	}

	// Обновляем товары в заказе
	err = r.updateOrderItems(tx, order)
	if err != nil {
		return errors.Wrap(err, "failed to update order items")
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

// Find - находит заказ по идентификатору
func (r *orderRepository) Find(id uuid.UUID) (*model.Order, error) {
	// Получаем основную информацию о заказе
	order, err := r.getOrder(id)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get order")
	}

	// Получаем товары в заказе
	items, err := r.getOrderItems(id)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get order items")
	}

	order.Items = items
	return order, nil
}

// Delete - удаляет заказ (помечает как удаленный)
func (r *orderRepository) Delete(id uuid.UUID) error {
	// Проверяем, существует ли заказ
	exists, err := r.orderExists(nil, id)
	if err != nil {
		return errors.Wrap(err, "failed to check if order exists")
	}
	if !exists {
		return model.ErrOrderNotFound
	}

	// Помечаем заказ как удаленный
	query := "UPDATE orders SET deleted_at = ? WHERE id = ?"
	_, err = r.db.Exec(query, time.Now(), id)
	if err != nil {
		return errors.Wrap(err, "failed to delete order")
	}

	return nil
}

// FindByCustomer - находит все заказы клиента
func (r *orderRepository) FindByCustomer(customerID uuid.UUID) ([]*model.Order, error) {
	// Получаем все заказы клиента
	query := "SELECT id, customer_id, status, created_at, updated_at, deleted_at FROM orders WHERE customer_id = ? AND deleted_at IS NULL"
	rows, err := r.db.Query(query, customerID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query orders")
	}
	defer rows.Close()

	var orders []*model.Order
	for rows.Next() {
		var order model.Order
		var statusStr string
		var deletedAt *time.Time

		err := rows.Scan(&order.ID, &order.CustomerID, &statusStr, &order.CreatedAt, &order.UpdatedAt, &deletedAt)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan order")
		}

		// Преобразуем строковый статус в тип OrderStatus
		order.Status = stringToOrderStatus(statusStr)

		// Получаем товары в заказе
		items, err := r.getOrderItems(order.ID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to get order items")
		}
		order.Items = items

		orders = append(orders, &order)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate over orders")
	}

	return orders, nil
}

// orderExists - проверяет, существует ли заказ в базе данных
func (r *orderRepository) orderExists(tx *sql.Tx, id uuid.UUID) (bool, error) {
	var queryDB interface{ QueryRow(query string, args ...interface{}) *sql.Row }
	if tx != nil {
		queryDB = tx
	} else {
		queryDB = r.db
	}

	query := "SELECT COUNT(*) FROM orders WHERE id = ?"
	var count int
	err := queryDB.QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, errors.Wrap(err, "failed to check order existence")
	}

	return count > 0, nil
}

// createOrder - создает новый заказ в базе данных
func (r *orderRepository) createOrder(tx *sql.Tx, order *model.Order) error {
	query := "INSERT INTO orders (id, customer_id, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?)"
	_, err := tx.Exec(query, order.ID, order.CustomerID, order.Status.String(), order.CreatedAt, order.UpdatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert order")
	}

	return nil
}

// updateOrder - обновляет существующий заказ в базе данных
func (r *orderRepository) updateOrder(tx *sql.Tx, order *model.Order) error {
	query := "UPDATE orders SET customer_id = ?, status = ?, updated_at = ? WHERE id = ?"
	_, err := tx.Exec(query, order.CustomerID, order.Status.String(), order.UpdatedAt, order.ID)
	if err != nil {
		return errors.Wrap(err, "failed to update order")
	}

	return nil
}

// updateOrderItems - обновляет товары в заказе
func (r *orderRepository) updateOrderItems(tx *sql.Tx, order *model.Order) error {
	// Удаляем все существующие товары в заказе
	deleteQuery := "DELETE FROM order_items WHERE order_id = ?"
	_, err := tx.Exec(deleteQuery, order.ID)
	if err != nil {
		return errors.Wrap(err, "failed to delete existing order items")
	}

	// Добавляем новые товары
	for _, item := range order.Items {
		insertQuery := "INSERT INTO order_items (id, order_id, product_id, price, quantity, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
		_, err := tx.Exec(insertQuery, item.ID, order.ID, item.ProductID, item.Price, item.Quantity, time.Now(), time.Now())
		if err != nil {
			return errors.Wrap(err, "failed to insert order item")
		}
	}

	return nil
}

// getOrder - получает основную информацию о заказе
func (r *orderRepository) getOrder(id uuid.UUID) (*model.Order, error) {
	query := "SELECT id, customer_id, status, created_at, updated_at, deleted_at FROM orders WHERE id = ? AND deleted_at IS NULL"
	row := r.db.QueryRow(query, id)

	var order model.Order
	var statusStr string
	var deletedAt *time.Time

	err := row.Scan(&order.ID, &order.CustomerID, &statusStr, &order.CreatedAt, &order.UpdatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrOrderNotFound
		}
		return nil, errors.Wrap(err, "failed to scan order")
	}

	// Преобразуем строковый статус в тип OrderStatus
	order.Status = stringToOrderStatus(statusStr)

	return &order, nil
}

// getOrderItems - получает товары в заказе
func (r *orderRepository) getOrderItems(orderID uuid.UUID) ([]model.Item, error) {
	query := "SELECT id, product_id, price, quantity FROM order_items WHERE order_id = ?"
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query order items")
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item model.Item
		err := rows.Scan(&item.ID, &item.ProductID, &item.Price, &item.Quantity)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan order item")
		}
		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate over order items")
	}

	return items, nil
}

// stringToOrderStatus - преобразует строку в тип OrderStatus
func stringToOrderStatus(statusStr string) model.OrderStatus {
	switch statusStr {
	case "open":
		return model.Open
	case "pending":
		return model.Pending
	case "paid":
		return model.Paid
	case "cancelled":
		return model.Cancelled
	default:
		return model.Open
	}
}