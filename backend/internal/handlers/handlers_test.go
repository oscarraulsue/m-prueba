// Package handlers_test is intentionally black-box: it exercises the API
// exactly as an external client would, discovering seed data through the
// endpoints themselves rather than importing internal seed constants.
package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/handlers"
	"github.com/hackerrank/challenge/internal/notification"
	"github.com/hackerrank/challenge/internal/repository"
	"github.com/hackerrank/challenge/internal/service"
)

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	clock := fixedClock{t: time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)}
	repo := repository.NewMemoryRepository()
	repository.SeedDemoData(repo, clock.Now())

	orderSvc := service.NewOrderService(repo)
	questionSvc := service.NewQuestionService(repo, repo, notification.NewEmailNotifier(), notification.NewLogFailureAuditor(), clock)

	mux := http.NewServeMux()
	h := handlers.New(orderSvc, questionSvc)
	h.Register(mux)

	return httptest.NewServer(mux)
}

func TestHealthCheck(t *testing.T) {
	server := newTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/health")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestListSellerOrdersDiscoversSeedData(t *testing.T) {
	server := newTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/sellers/seller-001/orders")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var orders []domain.Order
	if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(orders) == 0 {
		t.Fatal("expected seeded orders for seller-001, got none")
	}
}

func TestUpdateOrderStatusIllegalTransitionReturns422(t *testing.T) {
	server := newTestServer(t)
	defer server.Close()

	// Find a seeded delivered order for seller-001 by listing and filtering client-side,
	// keeping the test black-box.
	resp, err := http.Get(server.URL + "/api/sellers/seller-001/orders?status=delivered")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var orders []domain.Order
	if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(orders) == 0 {
		t.Fatal("expected at least one delivered order in seed data")
	}
	orderID := orders[0].ID

	body, _ := json.Marshal(map[string]string{"status": "pending"})
	req, _ := http.NewRequest(http.MethodPatch, server.URL+"/api/orders/"+orderID+"/status", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	patchResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("patch failed: %v", err)
	}
	defer patchResp.Body.Close()

	if patchResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for illegal transition from delivered, got %d", patchResp.StatusCode)
	}
}

func TestCreateQuestionSellerMismatchReturns422(t *testing.T) {
	server := newTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/sellers/seller-001/orders")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var orders []domain.Order
	if err := json.NewDecoder(resp.Body).Decode(&orders); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if len(orders) == 0 {
		t.Fatal("expected seeded orders for seller-001")
	}
	orderID := orders[0].ID

	body, _ := json.Marshal(map[string]string{
		"sellerId": "seller-999",
		"body":     "hola",
	})
	postResp, err := http.Post(server.URL+"/api/orders/"+orderID+"/questions", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post failed: %v", err)
	}
	defer postResp.Body.Close()

	if postResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for seller mismatch, got %d", postResp.StatusCode)
	}
}

func TestListUnresolvedQuestionsIsRanked(t *testing.T) {
	server := newTestServer(t)
	defer server.Close()

	resp, err := http.Get(server.URL + "/api/questions/unresolved")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var results []domain.ScoredQuestionResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	for i := 1; i < len(results); i++ {
		if results[i].Importance.Score > results[i-1].Importance.Score {
			t.Fatalf("expected descending score order, found %v after %v", results[i].Importance.Score, results[i-1].Importance.Score)
		}
	}
}
