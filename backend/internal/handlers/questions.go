package handlers

import (
	"net/http"
)

type createQuestionBody struct {
	SellerID  string `json:"sellerId"`
	ProductID string `json:"productId,omitempty"`
	Body      string `json:"body"`
}

type replyQuestionBody struct {
	SellerID string `json:"sellerId"`
	Body     string `json:"body"`
}

func (h *Handlers) createQuestion(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderId")

	var body createQuestionBody
	if err := decodeStrictJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Body == "" {
		writeError(w, http.StatusBadRequest, "body is required")
		return
	}

	question, importance, err := h.questions.CreateQuestion(orderID, body.SellerID, body.ProductID, body.Body)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"question":   question,
		"importance": importance,
	})
}

func (h *Handlers) replyQuestion(w http.ResponseWriter, r *http.Request) {
	questionID := r.PathValue("questionId")

	var body replyQuestionBody
	if err := decodeStrictJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Body == "" {
		writeError(w, http.StatusBadRequest, "body is required")
		return
	}

	question, err := h.questions.ReplyQuestion(questionID, body.SellerID, body.Body)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, question)
}

func (h *Handlers) resolveQuestion(w http.ResponseWriter, r *http.Request) {
	questionID := r.PathValue("questionId")

	question, err := h.questions.ResolveQuestion(questionID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, question)
}

func (h *Handlers) listUnresolvedQuestions(w http.ResponseWriter, r *http.Request) {
	results, err := h.questions.ListUnresolvedQuestions()
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, results)
}
