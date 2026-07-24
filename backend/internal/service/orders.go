package service

import (
	"fmt"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/repository"
)

type OrderService struct {
	repo repository.OrderRepository
}

func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) ListSellerOrders(sellerID string, filter repository.OrderFilter) ([]domain.Order, error) {
	return s.repo.ListBySeller(sellerID, filter)
}

func (s *OrderService) GetOrder(orderID string) (domain.Order, error) {
	return s.repo.GetOrderByID(orderID)
}

// UpdateOrderStatus validates the requested transition against the state
// machine BEFORE calling the repository. An illegal transition therefore
// never reaches storage — this is what the write-counting fake in
// orders_test.go proves.
func (s *OrderService) UpdateOrderStatus(orderID string, next domain.OrderStatus) (domain.Order, error) {
	current, err := s.repo.GetOrderByID(orderID)
	if err != nil {
		return domain.Order{}, err
	}
	if err := domain.ValidateOrderStatusTransition(current.Status, next); err != nil {
		return domain.Order{}, fmt.Errorf("%w", err)
	}
	return s.repo.UpdateStatus(orderID, next)
}
