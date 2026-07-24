package domain

import "errors"

var (
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrInvalidPrice    = errors.New("unit price must be zero or greater")
	ErrMoneyOverflow   = errors.New("order total overflows supported range")
)

// maxSafeCents bounds line-item totals well under int64 max so that
// summing many items across an order can never silently wrap around.
const maxSafeCents = int64(1) << 53

// NewOrderItem validates and constructs an OrderItem. Prices are frozen
// in integer cents at order creation time and never recomputed from a
// live catalog, so a later price change never mutates past orders.
func NewOrderItem(productID, name string, quantity int, unitPriceCents int64) (OrderItem, error) {
	if quantity <= 0 {
		return OrderItem{}, ErrInvalidQuantity
	}
	if unitPriceCents < 0 {
		return OrderItem{}, ErrInvalidPrice
	}
	lineTotal := int64(quantity) * unitPriceCents
	if lineTotal > maxSafeCents || lineTotal < 0 {
		return OrderItem{}, ErrMoneyOverflow
	}
	return OrderItem{
		ProductID:      productID,
		Name:           name,
		Quantity:       quantity,
		UnitPriceCents: unitPriceCents,
	}, nil
}

// OrderTotalCents sums all line items in integer cents. No floats are
// ever used in a money path.
func OrderTotalCents(items []OrderItem) int64 {
	var total int64
	for _, item := range items {
		total += int64(item.Quantity) * item.UnitPriceCents
	}
	return total
}
