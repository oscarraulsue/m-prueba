package notification

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/hackerrank/challenge/internal/domain"
)

func captureLogOutput(fn func()) string {
	var buf bytes.Buffer
	original := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(original)
	fn()
	return buf.String()
}

func TestEmailNotifierLogsQuestionDetails(t *testing.T) {
	notifier := NewEmailNotifier()
	question := domain.Question{ID: "q-1", Body: "urgente!"}
	importance := domain.ImportanceScore{Score: 90, Level: domain.LevelCritical}

	output := captureLogOutput(func() {
		if err := notifier.NotifySeller("seller-001", question, importance); err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	if !strings.Contains(output, "seller-001") || !strings.Contains(output, "q-1") || !strings.Contains(output, "Critical") {
		t.Fatalf("expected log to contain seller, question id and level, got: %s", output)
	}
}

func TestLogFailureAuditorRecordsError(t *testing.T) {
	auditor := NewLogFailureAuditor()
	question := domain.Question{ID: "q-2"}
	failure := errors.New("smtp unavailable")

	output := captureLogOutput(func() {
		auditor.RecordNotificationFailure("seller-002", question, failure)
	})

	if !strings.Contains(output, "seller-002") || !strings.Contains(output, "q-2") || !strings.Contains(output, "smtp unavailable") {
		t.Fatalf("expected log to contain seller, question id and error, got: %s", output)
	}
}
