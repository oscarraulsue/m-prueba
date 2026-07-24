package handlers

import (
	"errors"
	"net/http"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/repository"
	"github.com/hackerrank/challenge/internal/service"
)

type Handlers struct {
	orders    *service.OrderService
	questions *service.QuestionService
}

func New(orders *service.OrderService, questions *service.QuestionService) *Handlers {
	return &Handlers{orders: orders, questions: questions}
}

// Register wires every route onto mux using Go 1.22's method+path pattern
// syntax on ServeMux — no external router dependency required.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.healthCheck)
	mux.HandleFunc("GET /api/health", h.healthCheck)

	mux.HandleFunc("GET /api/sellers/{sellerId}/orders", h.listSellerOrders)
	mux.HandleFunc("GET /api/orders/{orderId}", h.getOrder)
	mux.HandleFunc("PATCH /api/orders/{orderId}/status", h.updateOrderStatus)

	mux.HandleFunc("POST /api/orders/{orderId}/questions", h.createQuestion)
	mux.HandleFunc("POST /api/questions/{questionId}/replies", h.replyQuestion)
	mux.HandleFunc("PATCH /api/questions/{questionId}/resolve", h.resolveQuestion)
	mux.HandleFunc("GET /api/questions/unresolved", h.listUnresolvedQuestions)
}

func (h *Handlers) healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleServiceError maps domain/service errors to HTTP status codes:
// 400 malformed input, 404 not found, 422 business-rule violation, 500 unexpected.
func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "resource not found")
	case errors.Is(err, service.ErrSellerMismatch):
		writeError(w, http.StatusUnprocessableEntity, "seller does not own order")
	case errors.Is(err, domain.ErrInvalidOrderTransition):
		writeError(w, http.StatusUnprocessableEntity, "illegal order status transition")
	default:
		writeError(w, http.StatusInternalServerError, "unexpected error")
	}
}
