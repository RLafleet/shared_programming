package repository

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"payment/pkg/domain/model"
)

// MySQLPaymentRepository implements PaymentRepository interface
type MySQLPaymentRepository struct {
	db *sql.DB
}

// NewMySQLPaymentRepository creates a new MySQL payment repository
func NewMySQLPaymentRepository(db *sql.DB) *MySQLPaymentRepository {
	return &MySQLPaymentRepository{
		db: db,
	}
}

// Create inserts a new payment into the database
func (r *MySQLPaymentRepository) Create(payment *model.Payment) error {
	query := `
		INSERT INTO payments (id, order_id, amount, currency, status, method, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, payment.ID, payment.OrderID, payment.Amount, payment.Currency, payment.Status, payment.Method, payment.CreatedAt, payment.UpdatedAt)
	return err
}

// GetByID retrieves a payment by its ID
func (r *MySQLPaymentRepository) GetByID(id string) (*model.Payment, error) {
	query := `
		SELECT id, order_id, amount, currency, status, method, created_at, updated_at
		FROM payments
		WHERE id = ?
	`
	row := r.db.QueryRow(query, id)

	payment := &model.Payment{}
	err := row.Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Currency, &payment.Status, &payment.Method, &payment.CreatedAt, &payment.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment not found")
		}
		return nil, err
	}

	return payment, nil
}

// GetByOrderID retrieves payments by order ID
func (r *MySQLPaymentRepository) GetByOrderID(orderID string) ([]*model.Payment, error) {
	query := `
		SELECT id, order_id, amount, currency, status, method, created_at, updated_at
		FROM payments
		WHERE order_id = ?
	`
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*model.Payment
	for rows.Next() {
		payment := &model.Payment{}
		err := rows.Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Currency, &payment.Status, &payment.Method, &payment.CreatedAt, &payment.UpdatedAt)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// Update updates a payment in the database
func (r *MySQLPaymentRepository) Update(payment *model.Payment) error {
	query := `
		UPDATE payments
		SET order_id = ?, amount = ?, currency = ?, status = ?, method = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.Exec(query, payment.OrderID, payment.Amount, payment.Currency, payment.Status, payment.Method, payment.UpdatedAt, payment.ID)
	return err
}

// List retrieves a list of payments with pagination
func (r *MySQLPaymentRepository) List(limit, offset int) ([]*model.Payment, error) {
	query := `
		SELECT id, order_id, amount, currency, status, method, created_at, updated_at
		FROM payments
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*model.Payment
	for rows.Next() {
		payment := &model.Payment{}
		err := rows.Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Currency, &payment.Status, &payment.Method, &payment.CreatedAt, &payment.UpdatedAt)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}