package handlers

import (
	"net/http"
)

type updateOrderStatusBody struct {
	Status string `json:"status"`
}

func (h *Handlers) listSellerOrders(w http.ResponseWriter, r *http.Request) {
	sellerID := r.PathValue("sellerId")

	filter, err := parseOrderFilters(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	orders, err := h.orders.ListSellerOrders(sellerID, filter)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (h *Handlers) getOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderId")

	order, err := h.orders.GetOrder(orderID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	questions, err := h.questions.ListQuestionsByOrder(orderID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"order":     order,
		"questions": questions,
	})
}

func (h *Handlers) updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("orderId")

	var body updateOrderStatusBody
	if err := decodeStrictJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status, err := parseOrderStatus(body.Status)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	updated, err := h.orders.UpdateOrderStatus(orderID, status)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
