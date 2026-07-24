package domain

import (
	"errors"
	"fmt"
)

var ErrInvalidOrderTransition = errors.New("illegal order status transition")

// ValidOrderTransitions is the explicit state machine for order status.
// Terminal states (delivered, cancelled) have no outgoing transitions.
var ValidOrderTransitions = map[OrderStatus][]OrderStatus{
	StatusPending:   {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusDelivered},
	StatusDelivered: {},
	StatusCancelled: {},
}

// ValidateOrderStatusTransition checks whether moving from `current` to
// `next` is allowed. It performs no I/O: services call this before ever
// touching the repository, so an illegal transition never writes.
func ValidateOrderStatusTransition(current, next OrderStatus) error {
	allowed, ok := ValidOrderTransitions[current]
	if !ok {
		return fmt.Errorf("%w: unknown current status %q", ErrInvalidOrderTransition, current)
	}
	for _, candidate := range allowed {
		if candidate == next {
			return nil
		}
	}
	return fmt.Errorf("%w: cannot move from %q to %q", ErrInvalidOrderTransition, current, next)
}
