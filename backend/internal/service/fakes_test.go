package service

import (
	"errors"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/repository"
)

var errFakeNotifyFailure = errors.New("fake notifier: delivery failed")

// fakeRepository implements both repository interfaces in-memory, with an
// explicit write counter on UpdateStatus so tests can prove an illegal
// transition never reaches storage.
type fakeRepository struct {
	orders                  map[string]domain.Order
	questions               map[string]domain.Question
	updateOrderStatusCalls  int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		orders:    make(map[string]domain.Order),
		questions: make(map[string]domain.Question),
	}
}

func (f *fakeRepository) ListBySeller(sellerID string, filter repository.OrderFilter) ([]domain.Order, error) {
	var result []domain.Order
	for _, o := range f.orders {
		if o.SellerID == sellerID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (f *fakeRepository) GetOrderByID(orderID string) (domain.Order, error) {
	o, ok := f.orders[orderID]
	if !ok {
		return domain.Order{}, repository.ErrNotFound
	}
	return o, nil
}

func (f *fakeRepository) UpdateStatus(orderID string, status domain.OrderStatus) (domain.Order, error) {
	f.updateOrderStatusCalls++
	o, ok := f.orders[orderID]
	if !ok {
		return domain.Order{}, repository.ErrNotFound
	}
	o.Status = status
	f.orders[orderID] = o
	return o, nil
}

func (f *fakeRepository) CreateQuestion(q domain.Question) error {
	if _, exists := f.questions[q.ID]; exists {
		return repository.ErrAlreadyExists
	}
	f.questions[q.ID] = q
	return nil
}

func (f *fakeRepository) GetQuestionByID(id string) (domain.Question, error) {
	q, ok := f.questions[id]
	if !ok {
		return domain.Question{}, repository.ErrNotFound
	}
	return q, nil
}

func (f *fakeRepository) AddReply(questionID string, reply domain.Reply) (domain.Question, error) {
	q, ok := f.questions[questionID]
	if !ok {
		return domain.Question{}, repository.ErrNotFound
	}
	q.Replies = append(q.Replies, reply)
	f.questions[questionID] = q
	return q, nil
}

func (f *fakeRepository) Resolve(questionID, resolvedAt string) (domain.Question, error) {
	q, ok := f.questions[questionID]
	if !ok {
		return domain.Question{}, repository.ErrNotFound
	}
	q.Status = domain.QuestionResolved
	f.questions[questionID] = q
	return q, nil
}

func (f *fakeRepository) ListByOrder(orderID string) ([]domain.Question, error) {
	var result []domain.Question
	for _, q := range f.questions {
		if q.OrderID == orderID {
			result = append(result, q)
		}
	}
	return result, nil
}

func (f *fakeRepository) ListUnresolved() ([]domain.Question, error) {
	var result []domain.Question
	for _, q := range f.questions {
		if q.Status == domain.QuestionOpen {
			result = append(result, q)
		}
	}
	return result, nil
}

type fakeNotifier struct {
	calls     int
	failNext  bool
	lastLevel domain.ImportanceLevel
}

func (f *fakeNotifier) NotifySeller(sellerID string, question domain.Question, importance domain.ImportanceScore) error {
	f.calls++
	f.lastLevel = importance.Level
	if f.failNext {
		f.failNext = false
		return errFakeNotifyFailure
	}
	return nil
}

type fakeFailureAuditor struct {
	recordedCalls int
}

func (f *fakeFailureAuditor) RecordNotificationFailure(sellerID string, question domain.Question, err error) {
	f.recordedCalls++
}

// fixedClock implements domain.Clock so all service tests run against a
// deterministic instant instead of racing time.Now().
type fixedClock struct {
	t time.Time
}

func (c fixedClock) Now() time.Time { return c.t }
