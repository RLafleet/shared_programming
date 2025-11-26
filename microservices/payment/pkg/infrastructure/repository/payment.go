package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"payment/pkg/domain/model"
)

type paymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) model.PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) NextID(ctx context.Context) (uuid.UUID, error) {
	return uuid.NewV7()
}

func (r *paymentRepository) StorePayment(ctx context.Context, payment *model.Payment) error {
	query := `
		INSERT INTO payments (id, order_id, user_id, amount, status, failure_reason, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			order_id = VALUES(order_id),
			user_id = VALUES(user_id),
			amount = VALUES(amount),
			status = VALUES(status),
			failure_reason = VALUES(failure_reason),
			updated_at = VALUES(updated_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		payment.ID,
		payment.OrderID,
		payment.UserID,
		payment.Amount,
		int(payment.Status),
		payment.FailureReason,
		payment.CreatedAt,
		payment.UpdatedAt,
	)

	return errors.Wrap(err, "failed to store payment")
}

func (r *paymentRepository) FindPayment(ctx context.Context, id uuid.UUID) (*model.Payment, error) {
	query := `
		SELECT id, order_id, user_id, amount, status, failure_reason, created_at, updated_at
		FROM payments
		WHERE id = ?
	`

	var payment struct {
		ID            string         `db:"id"`
		OrderID       string         `db:"order_id"`
		UserID        string         `db:"user_id"`
		Amount        float64        `db:"amount"`
		Status        int            `db:"status"`
		FailureReason sql.NullString `db:"failure_reason"`
		CreatedAt     time.Time      `db:"created_at"`
		UpdatedAt     time.Time      `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &payment, query, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrPaymentNotFound
		}
		return nil, errors.Wrap(err, "failed to find payment by id")
	}

	paymentID, err := uuid.Parse(payment.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse payment id")
	}

	orderID, err := uuid.Parse(payment.OrderID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse order id")
	}

	userID, err := uuid.Parse(payment.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse user id")
	}

	return &model.Payment{
		ID:            paymentID,
		OrderID:       orderID,
		UserID:        userID,
		Amount:        payment.Amount,
		Status:        model.PaymentStatus(payment.Status),
		FailureReason: nullStringToPtr(payment.FailureReason),
		CreatedAt:     payment.CreatedAt,
		UpdatedAt:     payment.UpdatedAt,
	}, nil
}

func (r *paymentRepository) StoreWallet(ctx context.Context, wallet *model.Wallet) error {
	query := `
		INSERT INTO wallets (id, user_id, balance, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			user_id = VALUES(user_id),
			balance = VALUES(balance),
			updated_at = VALUES(updated_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		wallet.ID,
		wallet.UserID,
		wallet.Balance,
		wallet.CreatedAt,
		wallet.UpdatedAt,
	)

	return errors.Wrap(err, "failed to store wallet")
}

func (r *paymentRepository) FindWalletByUserID(ctx context.Context, userID uuid.UUID) (*model.Wallet, error) {
	query := `
		SELECT id, user_id, balance, created_at, updated_at
		FROM wallets
		WHERE user_id = ?
	`

	var wallet struct {
		ID        string    `db:"id"`
		UserID    string    `db:"user_id"`
		Balance   float64   `db:"balance"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &wallet, query, userID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrWalletNotFound
		}
		return nil, errors.Wrap(err, "failed to find wallet by user id")
	}

	walletID, err := uuid.Parse(wallet.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse wallet id")
	}

	walletUserID, err := uuid.Parse(wallet.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse wallet user id")
	}

	return &model.Wallet{
		ID:        walletID,
		UserID:    walletUserID,
		Balance:   wallet.Balance,
		CreatedAt: wallet.CreatedAt,
		UpdatedAt: wallet.UpdatedAt,
	}, nil
}

func nullStringToPtr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}