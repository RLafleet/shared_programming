package integrationevent

import (
	"context"
)

type EventPublisher struct {
	exchange    string
	routingKey  string
	contentType string
}

func NewEventPublisher(exchange, routingKey string) *EventPublisher {
	return &EventPublisher{
		exchange:    exchange,
		routingKey:  routingKey,
		contentType: "application/json",
	}
}

func (p *EventPublisher) Publish(ctx context.Context, event interface{}) error {
	//TODO если надо, добавить publish
	return nil
}