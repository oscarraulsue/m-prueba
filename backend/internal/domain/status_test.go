package domain

import (
	"errors"
	"testing"
)

func TestValidateOrderStatusTransition(t *testing.T) {
	cases := []struct {
		name    string
		from    OrderStatus
		to      OrderStatus
		wantErr bool
	}{
		{"pending to shipped", StatusPending, StatusShipped, false},
		{"pending to cancelled", StatusPending, StatusCancelled, false},
		{"shipped to delivered", StatusShipped, StatusDelivered, false},
		{"pending to delivered directly", StatusPending, StatusDelivered, true},
		{"delivered is terminal", StatusDelivered, StatusPending, true},
		{"cancelled is terminal", StatusCancelled, StatusShipped, true},
		{"shipped back to pending", StatusShipped, StatusPending, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateOrderStatusTransition(tc.from, tc.to)
			if tc.wantErr && !errors.Is(err, ErrInvalidOrderTransition) {
				t.Fatalf("expected ErrInvalidOrderTransition, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
