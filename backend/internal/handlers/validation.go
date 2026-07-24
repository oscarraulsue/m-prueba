package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/hackerrank/challenge/internal/domain"
	"github.com/hackerrank/challenge/internal/repository"
)

var errInvalidDateFormat = errors.New("dates must be RFC3339 or YYYY-MM-DD")
var errFromAfterTo = errors.New("from must not be after to")
var errInvalidStatus = errors.New("invalid order status")

var validStatuses = map[string]domain.OrderStatus{
	"pending":   domain.StatusPending,
	"shipped":   domain.StatusShipped,
	"delivered": domain.StatusDelivered,
	"cancelled": domain.StatusCancelled,
}

func parseFlexibleDate(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", value); err == nil {
		return t, nil
	}
	return time.Time{}, errInvalidDateFormat
}

func parseOrderFilters(r *http.Request) (repository.OrderFilter, error) {
	var filter repository.OrderFilter
	q := r.URL.Query()

	if statusRaw := q.Get("status"); statusRaw != "" {
		status, ok := validStatuses[statusRaw]
		if !ok {
			return filter, errInvalidStatus
		}
		filter.Status = status
	}

	filter.Buyer = q.Get("buyer")

	if fromRaw := q.Get("from"); fromRaw != "" {
		from, err := parseFlexibleDate(fromRaw)
		if err != nil {
			return filter, err
		}
		filter.From = &from
	}

	if toRaw := q.Get("to"); toRaw != "" {
		to, err := parseFlexibleDate(toRaw)
		if err != nil {
			return filter, err
		}
		filter.To = &to
	}

	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return filter, errFromAfterTo
	}

	return filter, nil
}

func parseOrderStatus(raw string) (domain.OrderStatus, error) {
	status, ok := validStatuses[raw]
	if !ok {
		return "", errInvalidStatus
	}
	return status, nil
}
