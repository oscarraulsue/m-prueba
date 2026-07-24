package repository

import (
	"strings"
	"sync"

	"github.com/hackerrank/challenge/internal/domain"
)

// MemoryRepository is an in-memory implementation of both OrderRepository
// and QuestionRepository. It exists for a zero-setup, honestly concurrent
// review: every read and write takes a deep defensive copy so a caller can
// never mutate stored state through a returned pointer or slice.
type MemoryRepository struct {
	mu        sync.RWMutex
	orders    map[string]domain.Order
	questions map[string]domain.Question
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		orders:    make(map[string]domain.Order),
		questions: make(map[string]domain.Question),
	}
}

// --- Orders ---

func (r *MemoryRepository) SeedOrder(order domain.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[order.ID] = cloneOrder(order)
}

func (r *MemoryRepository) ListBySeller(sellerID string, filter OrderFilter) ([]domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []domain.Order
	for _, order := range r.orders {
		if order.SellerID != sellerID {
			continue
		}
		if filter.Status != "" && order.Status != filter.Status {
			continue
		}
		if filter.Buyer != "" && !buyerMatches(order.Buyer.Name, filter.Buyer) {
			continue
		}
		if filter.From != nil && order.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && order.CreatedAt.After(*filter.To) {
			continue
		}
		result = append(result, cloneOrder(order))
	}

	// Newest first.
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].CreatedAt.After(result[i].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result, nil
}

func (r *MemoryRepository) GetOrderByID(orderID string) (domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order, ok := r.orders[orderID]
	if !ok {
		return domain.Order{}, ErrNotFound
	}
	return cloneOrder(order), nil
}

func (r *MemoryRepository) UpdateStatus(orderID string, status domain.OrderStatus) (domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	order, ok := r.orders[orderID]
	if !ok {
		return domain.Order{}, ErrNotFound
	}
	order.Status = status
	r.orders[orderID] = order
	return cloneOrder(order), nil
}

func buyerMatches(buyerName, query string) bool {
	return strings.Contains(strings.ToLower(buyerName), strings.ToLower(query))
}

func cloneOrder(order domain.Order) domain.Order {
	clone := order
	clone.Items = append([]domain.OrderItem(nil), order.Items...)
	return clone
}

// --- Questions ---

func (r *MemoryRepository) CreateQuestion(question domain.Question) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.questions[question.ID]; exists {
		return ErrAlreadyExists
	}
	r.questions[question.ID] = cloneQuestion(question)
	return nil
}

func (r *MemoryRepository) GetQuestionByID(questionID string) (domain.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	question, ok := r.questions[questionID]
	if !ok {
		return domain.Question{}, ErrNotFound
	}
	return cloneQuestion(question), nil
}

func (r *MemoryRepository) AddReply(questionID string, reply domain.Reply) (domain.Question, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	question, ok := r.questions[questionID]
	if !ok {
		return domain.Question{}, ErrNotFound
	}
	question.Replies = append(question.Replies, reply)
	r.questions[questionID] = question
	return cloneQuestion(question), nil
}

func (r *MemoryRepository) Resolve(questionID string, resolvedAt string) (domain.Question, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	question, ok := r.questions[questionID]
	if !ok {
		return domain.Question{}, ErrNotFound
	}
	question.Status = domain.QuestionResolved
	r.questions[questionID] = question
	return cloneQuestion(question), nil
}

func (r *MemoryRepository) ListByOrder(orderID string) ([]domain.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.Question
	for _, q := range r.questions {
		if q.OrderID == orderID {
			result = append(result, cloneQuestion(q))
		}
	}
	return result, nil
}

func (r *MemoryRepository) ListUnresolved() ([]domain.Question, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []domain.Question
	for _, q := range r.questions {
		if q.Status == domain.QuestionOpen {
			result = append(result, cloneQuestion(q))
		}
	}
	return result, nil
}

func cloneQuestion(question domain.Question) domain.Question {
	clone := question
	clone.Replies = append([]domain.Reply(nil), question.Replies...)
	if question.ProductID != nil {
		id := *question.ProductID
		clone.ProductID = &id
	}
	if question.ResolvedAt != nil {
		t := *question.ResolvedAt
		clone.ResolvedAt = &t
	}
	return clone
}
