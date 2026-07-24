package domain

import (
	"errors"
	"testing"
)

func TestNewOrderItem(t *testing.T) {
	cases := []struct {
		name      string
		quantity  int
		price     int64
		wantErr   error
	}{
		{"valid item", 2, 1599, nil},
		{"zero quantity", 0, 1599, ErrInvalidQuantity},
		{"negative quantity", -1, 1599, ErrInvalidQuantity},
		{"negative price", 2, -100, ErrInvalidPrice},
		{"zero price allowed (promo item)", 1, 0, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewOrderItem("prod-1", "Widget", tc.quantity, tc.price)
			if tc.wantErr == nil && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestOrderTotalCents(t *testing.T) {
	items := []OrderItem{
		{Quantity: 2, UnitPriceCents: 1599},
		{Quantity: 1, UnitPriceCents: 2500},
		{Quantity: 3, UnitPriceCents: 333},
	}
	got := OrderTotalCents(items)
	want := int64(2*1599 + 1*2500 + 3*333)
	if got != want {
		t.Fatalf("expected %d, got %d", want, got)
	}
}

func TestOrderTotalCentsEmpty(t *testing.T) {
	if got := OrderTotalCents(nil); got != 0 {
		t.Fatalf("expected 0 for empty items, got %d", got)
	}
}
