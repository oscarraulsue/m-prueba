package service

import (
	"errors"
	"testing"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
)

func newTestQuestionService(repo *fakeRepository, notifier *fakeNotifier, auditor *fakeFailureAuditor, now time.Time) *QuestionService {
	return NewQuestionService(repo, repo, notifier, auditor, fixedClock{t: now})
}

func TestCreateQuestionDefaultsSellerIDFromOrder(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-001"}
	notifier := &fakeNotifier{}
	auditor := &fakeFailureAuditor{}
	svc := newTestQuestionService(repo, notifier, auditor, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))

	question, _, err := svc.CreateQuestion("ord-1", "", "", "hola")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if question.SellerID != "seller-001" {
		t.Fatalf("expected sellerID to default to order.SellerID, got %q", question.SellerID)
	}
}

func TestCreateQuestionSellerMismatchRejected(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-001"}
	notifier := &fakeNotifier{}
	auditor := &fakeFailureAuditor{}
	svc := newTestQuestionService(repo, notifier, auditor, time.Now())

	_, _, err := svc.CreateQuestion("ord-1", "seller-999", "", "hola")
	if !errors.Is(err, ErrSellerMismatch) {
		t.Fatalf("expected ErrSellerMismatch, got %v", err)
	}
	if len(repo.questions) != 0 {
		t.Fatalf("expected no question to be created on mismatch, got %d", len(repo.questions))
	}
}

func TestCreateQuestionHighImportanceTriggersNotification(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{
		ID: "ord-1", SellerID: "seller-001",
		Items: []domain.OrderItem{{Quantity: 1, UnitPriceCents: 999999}},
	}
	notifier := &fakeNotifier{}
	auditor := &fakeFailureAuditor{}
	svc := newTestQuestionService(repo, notifier, auditor, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))

	_, importance, err := svc.CreateQuestion("ord-1", "seller-001", "", "urgente, roto, reembolso")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if importance.Level != domain.LevelCritical && importance.Level != domain.LevelHigh {
		t.Fatalf("expected High or Critical for this body, got %v", importance.Level)
	}
	if notifier.calls != 1 {
		t.Fatalf("expected exactly 1 notification call, got %d", notifier.calls)
	}
}

func TestCreateQuestionLowImportanceDoesNotNotify(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-001"}
	notifier := &fakeNotifier{}
	auditor := &fakeFailureAuditor{}
	svc := newTestQuestionService(repo, notifier, auditor, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))

	_, importance, err := svc.CreateQuestion("ord-1", "seller-001", "", "hola, buenos días")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if importance.Level == domain.LevelCritical || importance.Level == domain.LevelHigh {
		t.Fatalf("expected Low/Medium for a plain greeting, got %v", importance.Level)
	}
	if notifier.calls != 0 {
		t.Fatalf("expected no notification for low importance, got %d calls", notifier.calls)
	}
}

// A notification failure must never prevent the question from being
// created — persisting the buyer's question is the primary outcome.
func TestCreateQuestionNotificationFailureIsAuditedNotFatal(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{
		ID: "ord-1", SellerID: "seller-001",
		Items: []domain.OrderItem{{Quantity: 1, UnitPriceCents: 999999}},
	}
	notifier := &fakeNotifier{failNext: true}
	auditor := &fakeFailureAuditor{}
	svc := newTestQuestionService(repo, notifier, auditor, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))

	question, importance, err := svc.CreateQuestion("ord-1", "seller-001", "", "urgente, roto, reembolso")
	if err != nil {
		t.Fatalf("expected question creation to succeed despite notify failure, got %v", err)
	}
	if _, exists := repo.questions[question.ID]; !exists {
		t.Fatal("expected the question to be persisted even though notification failed")
	}
	if auditor.recordedCalls != 1 {
		t.Fatalf("expected the failure to be recorded exactly once, got %d", auditor.recordedCalls)
	}
	_ = importance
}

func TestListUnresolvedQuestionsRanksDescendingByScore(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	repo := newFakeRepository()
	repo.orders["ord-low"] = domain.Order{ID: "ord-low", SellerID: "seller-001"}
	repo.orders["ord-high"] = domain.Order{
		ID: "ord-high", SellerID: "seller-001",
		Items: []domain.OrderItem{{Quantity: 1, UnitPriceCents: 999999}},
	}
	repo.questions["q-low"] = domain.Question{
		ID: "q-low", OrderID: "ord-low", Status: domain.QuestionOpen,
		Body: "hola", CreatedAt: now.Add(-1 * time.Hour),
	}
	repo.questions["q-high"] = domain.Question{
		ID: "q-high", OrderID: "ord-high", Status: domain.QuestionOpen,
		Body: "urgente roto reembolso", CreatedAt: now.Add(-2 * time.Hour),
	}

	svc := newTestQuestionService(repo, &fakeNotifier{}, &fakeFailureAuditor{}, now)
	results, err := svc.ListUnresolvedQuestions()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Question.ID != "q-high" {
		t.Fatalf("expected q-high ranked first (higher score), got %s", results[0].Question.ID)
	}
}

func TestListUnresolvedQuestionsTieBreaksByCreatedAtAscending(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-001"}
	repo.questions["q-older"] = domain.Question{
		ID: "q-older", OrderID: "ord-1", Status: domain.QuestionOpen,
		Body: "hola", CreatedAt: now.Add(-10 * time.Hour),
	}
	repo.questions["q-newer"] = domain.Question{
		ID: "q-newer", OrderID: "ord-1", Status: domain.QuestionOpen,
		Body: "hola", CreatedAt: now.Add(-1 * time.Hour),
	}

	svc := newTestQuestionService(repo, &fakeNotifier{}, &fakeFailureAuditor{}, now)
	results, err := svc.ListUnresolvedQuestions()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if results[0].Question.ID != "q-older" {
		t.Fatalf("expected the older question first on a score tie, got %s", results[0].Question.ID)
	}
}

func TestReplyAndResolveQuestion(t *testing.T) {
	repo := newFakeRepository()
	repo.orders["ord-1"] = domain.Order{ID: "ord-1", SellerID: "seller-001"}
	repo.questions["q-1"] = domain.Question{ID: "q-1", OrderID: "ord-1", Status: domain.QuestionOpen}
	svc := newTestQuestionService(repo, &fakeNotifier{}, &fakeFailureAuditor{}, time.Now())

	replied, err := svc.ReplyQuestion("q-1", "seller-001", "gracias por escribir")
	if err != nil {
		t.Fatalf("expected no error replying, got %v", err)
	}
	if len(replied.Replies) != 1 {
		t.Fatalf("expected 1 reply, got %d", len(replied.Replies))
	}

	resolved, err := svc.ResolveQuestion("q-1")
	if err != nil {
		t.Fatalf("expected no error resolving, got %v", err)
	}
	if resolved.Status != domain.QuestionResolved {
		t.Fatalf("expected status resolved, got %v", resolved.Status)
	}
}
