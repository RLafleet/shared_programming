package integrationevent

import (
	"context"
	"encoding/json"
	"errors"

	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/amqp"
	"github.com/google/uuid"

	"payment/pkg/domain/service"
)

var errUnhandledDelivery = errors.New("unhandled delivery")

const ContentType = "application/json"

func NewAMQPTransport(paymentService service.Payment) AMQPTransport {
	return &amqpTransport{
		paymentService: paymentService,
	}
}

type AMQPTransport interface {
	Handler() amqp.Handler
}

type amqpTransport struct {
	paymentService service.Payment
}

func (t *amqpTransport) Handler() amqp.Handler {
	return t.handle
}

func (t *amqpTransport) handle(ctx context.Context, delivery amqp.Delivery) error {
	switch delivery.Type {
	case "OrderCreated":
		var e OrderCreatedEvent
		err := json.Unmarshal(delivery.Body, &e)
		if err != nil {
			return err
		}
		
		_, err = t.paymentService.InitiatePayment(
			uuid.MustParse(e.OrderID),
			uuid.MustParse(e.UserID),
			e.Amount,
		)
		return err
	default:
		return errUnhandledDelivery
	}
}

type OrderCreatedEvent struct {
	OrderID string  `json:"order_id"`
	UserID  string  `json:"user_id"`
	Amount  float64 `json:"amount"`
}