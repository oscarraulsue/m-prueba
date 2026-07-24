package main

import (
	"log"
	"net/http"
	"time"

	"github.com/hackerrank/challenge/internal/handlers"
	"github.com/hackerrank/challenge/internal/notification"
	"github.com/hackerrank/challenge/internal/repository"
	"github.com/hackerrank/challenge/internal/service"
)

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	clock := realClock{}

	repo := repository.NewMemoryRepository()
	repository.SeedDemoData(repo, clock.Now())

	notifier := notification.NewEmailNotifier()
	auditor := notification.NewLogFailureAuditor()

	orderSvc := service.NewOrderService(repo)
	questionSvc := service.NewQuestionService(repo, repo, notifier, auditor, clock)

	mux := http.NewServeMux()
	h := handlers.New(orderSvc, questionSvc)
	h.Register(mux)

	addr := ":8080"
	log.Printf("seller dashboard backend listening on %s", addr)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
