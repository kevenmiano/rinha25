package model

import (
	"time"
)

type Payment struct {
	correlationID string
	amount        float64
	requestedAt   time.Time
}

func NewPayment(correlationID string, amount float64, requestedAt time.Time) *Payment {
	return &Payment{
		correlationID: correlationID,
		amount:        amount,
		requestedAt:   requestedAt,
	}
}

func (s *Payment) SetRequestedAt(requestedAt time.Time) {
	s.requestedAt = requestedAt
}

func (s *Payment) SetAmount(amount float64) {
	s.amount = amount
}

func (s *Payment) CorrelationID() string {
	return s.correlationID
}

func (s *Payment) Amount() float64 {
	return s.amount
}

func (s *Payment) RequestedAt() time.Time {
	return s.requestedAt
}
