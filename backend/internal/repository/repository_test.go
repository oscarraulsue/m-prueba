package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
)

func TestListBySellerFiltersByStatusAndBuyer(t *testing.T) {
	repo := NewMemoryRepository()
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)

	repo.SeedOrder(domain.Order{ID: "o1", SellerID: "seller-A", Status: domain.StatusPending, Buyer: domain.BuyerInfo{Name: "Camila Rojas"}, CreatedAt: now})
	repo.SeedOrder(domain.Order{ID: "o2", SellerID: "seller-A", Status: domain.StatusShipped, Buyer: domain.BuyerInfo{Name: "Juan Perez"}, CreatedAt: now})
	repo.SeedOrder(domain.Order{ID: "o3", SellerID: "seller-B", Status: domain.StatusPending, Buyer: domain.BuyerInfo{Name: "Camila Rojas"}, CreatedAt: now})

	result, err := repo.ListBySeller("seller-A", OrderFilter{Status: domain.StatusPending})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 || result[0].ID != "o1" {
		t.Fatalf("expected only o1 for seller-A/pending, got %+v", result)
	}

	byBuyer, err := repo.ListBySeller("seller-A", OrderFilter{Buyer: "camila"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(byBuyer) != 1 || byBuyer[0].ID != "o1" {
		t.Fatalf("expected case-insensitive buyer match to find o1, got %+v", byBuyer)
	}
}

func TestGetOrderByIDNotFound(t *testing.T) {
	repo := NewMemoryRepository()
	_, err := repo.GetOrderByID("missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

// Returned orders must be deep copies: mutating the result must never
// affect what the repository has stored.
func TestGetOrderByIDReturnsDefensiveCopy(t *testing.T) {
	repo := NewMemoryRepository()
	repo.SeedOrder(domain.Order{
		ID: "o1", SellerID: "seller-A",
		Items: []domain.OrderItem{{ProductID: "p1", Quantity: 1, UnitPriceCents: 100}},
	})

	got, err := repo.GetOrderByID("o1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got.Items[0].Quantity = 999

	again, err := repo.GetOrderByID("o1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if again.Items[0].Quantity != 1 {
		t.Fatalf("expected stored order to be unaffected by caller mutation, got quantity %d", again.Items[0].Quantity)
	}
}

func TestCreateQuestionRejectsDuplicateID(t *testing.T) {
	repo := NewMemoryRepository()
	q := domain.Question{ID: "q-1"}
	if err := repo.CreateQuestion(q); err != nil {
		t.Fatalf("unexpected error on first create: %v", err)
	}
	if err := repo.CreateQuestion(q); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists on duplicate ID, got %v", err)
	}
}

func TestAddReplyAndResolveQuestion(t *testing.T) {
	repo := NewMemoryRepository()
	repo.CreateQuestion(domain.Question{ID: "q-1", Status: domain.QuestionOpen})

	updated, err := repo.AddReply("q-1", domain.Reply{ID: "r-1", Body: "gracias"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(updated.Replies) != 1 {
		t.Fatalf("expected 1 reply, got %d", len(updated.Replies))
	}

	resolved, err := repo.Resolve("q-1", time.Now().Format(time.RFC3339))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved.Status != domain.QuestionResolved {
		t.Fatalf("expected resolved status, got %v", resolved.Status)
	}
}

func TestListUnresolvedExcludesResolved(t *testing.T) {
	repo := NewMemoryRepository()
	repo.CreateQuestion(domain.Question{ID: "q-open", Status: domain.QuestionOpen})
	repo.CreateQuestion(domain.Question{ID: "q-resolved", Status: domain.QuestionResolved})

	result, err := repo.ListUnresolved()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 || result[0].ID != "q-open" {
		t.Fatalf("expected only q-open in unresolved list, got %+v", result)
	}
}
