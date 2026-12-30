package httpapi

import (
	"encoding/json"
	"net/http"
)

// problem is an error response in the standard "problem details" shape
// (RFC 9457), so every client can read every error the same way.
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// writeProblem sends an error. detail is shown to the caller, so it must
// never contain internal details such as SQL or stack traces.
func writeProblem(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(problem{
		Type:   "about:blank", // "nothing more to say than the status code"
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
}
