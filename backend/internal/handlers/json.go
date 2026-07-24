package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

var errMultipleJSONValues = errors.New("request body must contain exactly one JSON value")

// decodeStrictJSON enforces DisallowUnknownFields and rejects any body
// that contains more than a single JSON value (e.g. two concatenated
// objects), which a naive json.Unmarshal would otherwise accept silently.
func decodeStrictJSON(r *http.Request, dst interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errMultipleJSONValues
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}
