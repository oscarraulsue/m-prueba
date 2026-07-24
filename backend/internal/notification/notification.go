package notification

import (
	"log"

	"github.com/hackerrank/challenge/internal/domain"
)

// Notifier is the Strategy interface for reaching a seller about a
// high-priority question. EmailNotifier is the only implementation today;
// Slack/SMS notifiers drop in behind this same interface without any
// change to the services that call it.
type Notifier interface {
	NotifySeller(sellerID string, question domain.Question, importance domain.ImportanceScore) error
}

type EmailNotifier struct{}

func NewEmailNotifier() *EmailNotifier { return &EmailNotifier{} }

func (EmailNotifier) NotifySeller(sellerID string, question domain.Question, importance domain.ImportanceScore) error {
	log.Printf(
		"[email-notifier] seller=%s question=%s level=%s score=%.1f body=%q",
		sellerID, question.ID, importance.Level, importance.Score, question.Body,
	)
	return nil
}

// FailureAuditor records a notification failure so it is visible without
// ever blocking the operation that triggered the notification attempt.
// Question creation must succeed even when notifying the seller fails —
// persisting the buyer's question is the primary concern.
type FailureAuditor interface {
	RecordNotificationFailure(sellerID string, question domain.Question, err error)
}

type LogFailureAuditor struct{}

func NewLogFailureAuditor() *LogFailureAuditor { return &LogFailureAuditor{} }

func (LogFailureAuditor) RecordNotificationFailure(sellerID string, question domain.Question, err error) {
	log.Printf(
		"[notification-failure] seller=%s question=%s error=%v",
		sellerID, question.ID, err,
	)
}
