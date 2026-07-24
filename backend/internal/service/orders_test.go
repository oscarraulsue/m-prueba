package service

import (
	"errors"
	"testing"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/repository"
)

func TestUpdateOrderStatusValidTransition(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", Status: domain.StatusPending}
	svc := NewOrderService(repo)

	updated, err := svc.UpdateOrderStatus("ord-1", domain.StatusShipped)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if updated.Status != domain.StatusShipped {
		t.Fatalf("expected status shipped, got %v", updated.Status)
	}
	if repo.updateOrderStatusCalls != 1 {
		t.Fatalf("expected exactly 1 write, got %d", repo.updateOrderStatusCalls)
	}
}

// This is the test that matters most for the state machine: an illegal
// transition must be rejected BEFORE the repository is ever called.
func TestUpdateOrderStatusIllegalTransitionNeverWrites(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", Status: domain.StatusDelivered}
	svc := NewOrderService(repo)

	_, err := svc.UpdateOrderStatus("ord-1", domain.StatusPending)
	if !errors.Is(err, domain.ErrInvalidOrderTransition) {
		t.Fatalf("expected ErrInvalidOrderTransition, got %v", err)
	}
	if repo.updateOrderStatusCalls != 0 {
		t.Fatalf("expected 0 writes for an illegal transition, got %d", repo.updateOrderStatusCalls)
	}
}

func TestUpdateOrderStatusUnknownOrder(t *testing.T) {
	repo := newFakeRepository()
	svc := NewOrderService(repo)

	_, err := svc.UpdateOrderStatus("missing", domain.StatusShipped)
	if err == nil {
		t.Fatal("expected an error for an unknown order")
	}
	if repo.updateOrderStatusCalls != 0 {
		t.Fatalf("expected 0 writes when the order lookup fails, got %d", repo.updateOrderStatusCalls)
	}
}

func TestListSellerOrdersFiltersBySeller(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-A", CreatedAt: time.Now()}
	repo.orders["ord-2"] = domain.Order{ID: "ord-2", SellerID: "seller-B", CreatedAt: time.Now()}
	svc := NewOrderService(repo)

	orders, err := svc.ListSellerOrders("seller-A", repository.OrderFilter{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(orders) != 1 || orders[0].ID != "ord-1" {
		t.Fatalf("expected only seller-A's order, got %+v", orders)
	}
}
