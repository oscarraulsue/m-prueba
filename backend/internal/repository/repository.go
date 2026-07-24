package repository

import (
	"errors"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
)

var (
	ErrNotFound      = errors.New("resource not found")
	ErrAlreadyExists = errors.New("resource already exists")
)

// OrderFilter narrows a seller's order list. Zero values mean "no filter".
// Buyer matching is case-insensitive substring on the buyer's name.
type OrderFilter struct {
	Status domain.OrderStatus
	Buyer  string
	From   *time.Time
	To     *time.Time
}

// OrderRepository and QuestionRepository are the seams between services
// and storage. The in-memory implementation below is one adapter; a SQL
// adapter would satisfy the same interfaces without touching services.
type OrderRepository interface {
	ListBySeller(sellerID string, filter OrderFilter) ([]domain.Order, error)
	GetOrderByID(orderID string) (domain.Order, error)
	UpdateStatus(orderID string, status domain.OrderStatus) (domain.Order, error)
}

type QuestionRepository interface {
	CreateQuestion(question domain.Question) error
	GetQuestionByID(questionID string) (domain.Question, error)
	AddReply(questionID string, reply domain.Reply) (domain.Question, error)
	Resolve(questionID string, resolvedAt string) (domain.Question, error)
	ListByOrder(orderID string) ([]domain.Question, error)
	ListUnresolved() ([]domain.Question, error)
}
