package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

// maxBody is the biggest request body the shop reads: 1 MiB is far more
// than any real cart, and stops one caller filling the server's memory.
const maxBody = 1 << 20

// decodeJSON reads exactly one JSON object into v, strictly: unknown
// fields and anything after the object are errors. On failure it has
// already sent the error response, so the handler just returns.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields() // a typo like "qtty" is an error, not silently ignored
	err := dec.Decode(v)
	if err == nil && dec.Decode(&struct{}{}) != io.EOF {
		err = errors.New("body must hold a single JSON object")
	}
	if err == nil {
		return true
	}
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		writeProblem(w, http.StatusRequestEntityTooLarge, "body is larger than 1 MiB")
	} else {
		writeProblem(w, http.StatusBadRequest, "bad JSON: "+err.Error())
	}
	return false
}
