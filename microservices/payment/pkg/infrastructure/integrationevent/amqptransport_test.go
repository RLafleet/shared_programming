package integrationevent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/amqp"
)

type mockPaymentService struct {
	initiatePaymentFunc func(orderID, userID uuid.UUID, amount float64) (uuid.UUID, error)
}

func (m *mockPaymentService) CreateWallet(userID uuid.UUID, initialBalance float64) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (m *mockPaymentService) InitiatePayment(orderID, userID uuid.UUID, amount float64) (uuid.UUID, error) {
	if m.initiatePaymentFunc != nil {
		return m.initiatePaymentFunc(orderID, userID, amount)
	}
	return uuid.New(), nil
}

func (m *mockPaymentService) ProcessPayment(paymentID uuid.UUID) error {
	return nil
}

func TestAMQPTransport_HandleOrderCreatedEvent(t *testing.T) {
	orderID := uuid.Must(uuid.NewV7())
	userID := uuid.Must(uuid.NewV7())
	amount := 99.99

	var capturedOrderID, capturedUserID uuid.UUID
	var capturedAmount float64

	mockService := &mockPaymentService{
		initiatePaymentFunc: func(orderID, userID uuid.UUID, amount float64) (uuid.UUID, error) {
			capturedOrderID = orderID
			capturedUserID = userID
			capturedAmount = amount
			return uuid.New(), nil
		},
	}

	transport := NewAMQPTransport(mockService)

	event := OrderCreatedEvent{
		OrderID: orderID.String(),
		UserID:  userID.String(),
		Amount:  amount,
	}

	eventBytes, err := json.Marshal(event)
	require.NoError(t, err)

	delivery := amqp.Delivery{
		Type:        "OrderCreated",
		Body:        eventBytes,
		ContentType: "application/json",
	}

	err = transport.Handler()(context.Background(), delivery)

	require.NoError(t, err)
	require.Equal(t, orderID, capturedOrderID)
	require.Equal(t, userID, capturedUserID)
	require.Equal(t, amount, capturedAmount)
}

func TestAMQPTransport_HandleUnhandledEvent(t *testing.T) {
	mockService := &mockPaymentService{}
	transport := NewAMQPTransport(mockService)

	eventBytes, err := json.Marshal(map[string]string{"test": "data"})
	require.NoError(t, err)

	delivery := amqp.Delivery{
		Type:        "UnknownEvent",
		Body:        eventBytes,
		ContentType: "application/json",
	}

	err = transport.Handler()(context.Background(), delivery)

	require.Error(t, err)
	require.Contains(t, err.Error(), "unhandled delivery")
}