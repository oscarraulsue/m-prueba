package service

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/notification"
	"github.com/hackerrank/challenge/internal/repository"
)

var ErrSellerMismatch = errors.New("seller does not own order")

type QuestionService struct {
	orders    repository.OrderRepository
	questions repository.QuestionRepository
	notifier  notification.Notifier
	auditor   notification.FailureAuditor
	clock     domain.Clock
}

func NewQuestionService(
	orders repository.OrderRepository,
	questions repository.QuestionRepository,
	notifier notification.Notifier,
	auditor notification.FailureAuditor,
	clock domain.Clock,
) *QuestionService {
	return &QuestionService{
		orders:    orders,
		questions: questions,
		notifier:  notifier,
		auditor:   auditor,
		clock:     clock,
	}
}

// CreateQuestion validates seller ownership, scores the question, persists
// it, and — if the score is High or Critical — attempts to notify the
// seller. A notification failure is recorded via the FailureAuditor and
// never blocks question creation: persisting the buyer's question is
// always the primary outcome.
func (s *QuestionService) CreateQuestion(orderID, sellerID, productID, body string) (domain.Question, domain.ImportanceScore, error) {
	order, err := s.orders.GetOrderByID(orderID)
	if err != nil {
		return domain.Question{}, domain.ImportanceScore{}, err
	}

	trimmedSellerID := strings.TrimSpace(sellerID)
	if trimmedSellerID == "" {
		trimmedSellerID = order.SellerID
	}
	if trimmedSellerID != order.SellerID {
		return domain.Question{}, domain.ImportanceScore{}, fmt.Errorf("%w", ErrSellerMismatch)
	}

	now := s.clock.Now()
	question := domain.Question{
		ID:        generatedID("q", now),
		OrderID:   orderID,
		SellerID:  trimmedSellerID,
		Body:      body,
		Status:    domain.QuestionOpen,
		CreatedAt: now,
	}
	if productID != "" {
		question.ProductID = &productID
	}

	importance := domain.ScoreQuestion(question, order, s.clock)

	if err := s.questions.CreateQuestion(question); err != nil {
		return domain.Question{}, domain.ImportanceScore{}, err
	}

	if shouldNotify(importance.Level) {
		if err := s.notifier.NotifySeller(trimmedSellerID, question, importance); err != nil {
			s.auditor.RecordNotificationFailure(trimmedSellerID, question, err)
		}
	}

	return question, importance, nil
}

func (s *QuestionService) ListQuestionsByOrder(orderID string) ([]domain.Question, error) {
	return s.questions.ListByOrder(orderID)
}

func (s *QuestionService) ReplyQuestion(questionID, sellerID, body string) (domain.Question, error) {
	now := s.clock.Now()
	reply := domain.Reply{
		ID:         generatedID("rep", now),
		QuestionID: questionID,
		SellerID:   sellerID,
		Body:       body,
		CreatedAt:  now,
	}
	return s.questions.AddReply(questionID, reply)
}

func (s *QuestionService) ResolveQuestion(questionID string) (domain.Question, error) {
	now := s.clock.Now()
	return s.questions.Resolve(questionID, now.Format(time.RFC3339))
}

// ListUnresolvedQuestions ranks open questions by importance, descending,
// with ties broken by CreatedAt ascending (oldest first — fairness).
// Orders are cached per call to avoid an N+1 lookup pattern.
func (s *QuestionService) ListUnresolvedQuestions() ([]domain.ScoredQuestionResult, error) {
	questions, err := s.questions.ListUnresolved()
	if err != nil {
		return nil, err
	}

	orderCache := make(map[string]domain.Order)
	results := make([]domain.ScoredQuestionResult, 0, len(questions))

	for _, question := range questions {
		order, ok := orderCache[question.OrderID]
		if !ok {
			fetched, err := s.orders.GetOrderByID(question.OrderID)
			if err != nil {
				continue
			}
			order = fetched
			orderCache[question.OrderID] = order
		}
		importance := domain.ScoreQuestion(question, order, s.clock)
		results = append(results, domain.ScoredQuestionResult{
			Question:   question,
			Order:      order,
			Importance: importance,
		})
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Importance.Score != results[j].Importance.Score {
			return results[i].Importance.Score > results[j].Importance.Score
		}
		return results[i].Question.CreatedAt.Before(results[j].Question.CreatedAt)
	})

	return results, nil
}

func shouldNotify(level domain.ImportanceLevel) bool {
	return level == domain.LevelHigh || level == domain.LevelCritical
}

func generatedID(prefix string, now time.Time) string {
	return fmt.Sprintf("%s-%d", prefix, now.UnixNano())
}
