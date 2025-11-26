package integrationevent

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"payment/pkg/domain/model"
)

func TestEventPublisher_PublishPaymentInitiated(t *testing.T) {
	publisher := NewEventPublisher("test_exchange", "test_routing_key")

	event := model.PaymentInitiated{
		PaymentID: uuid.Must(uuid.NewV7()),
		OrderID:   uuid.Must(uuid.NewV7()),
		UserID:    uuid.Must(uuid.NewV7()),
		Amount:    99.99,
	}

	err := publisher.Publish(context.Background(), event)

	require.NoError(t, err)
}

func TestEventPublisher_PublishPaymentCompleted(t *testing.T) {
	publisher := NewEventPublisher("test_exchange", "test_routing_key")

	event := model.PaymentCompleted{
		PaymentID: uuid.Must(uuid.NewV7()),
		OrderID:   uuid.Must(uuid.NewV7()),
		UserID:    uuid.Must(uuid.NewV7()),
	}

	err := publisher.Publish(context.Background(), event)

	require.NoError(t, err)
}

func TestEventPublisher_PublishPaymentFailed(t *testing.T) {
	publisher := NewEventPublisher("test_exchange", "test_routing_key")

	event := model.PaymentFailed{
		PaymentID:     uuid.Must(uuid.NewV7()),
		OrderID:       uuid.Must(uuid.NewV7()),
		UserID:        uuid.Must(uuid.NewV7()),
		FailureReason: "insufficient funds",
	}

	err := publisher.Publish(context.Background(), event)

	require.NoError(t, err)
}