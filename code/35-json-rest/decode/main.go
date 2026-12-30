// A reusable, strict JSON request decoder that turns decode errors into
// messages a client can act on.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

type createOrder struct {
	Customer string `json:"customer_id"`
	Qty      int    `json:"qty"`
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		var tooBig *http.MaxBytesError
		switch {
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("malformed JSON at byte %d", syntaxErr.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("malformed JSON")
		case errors.As(err, &typeErr):
			return fmt.Errorf("field %q has the wrong type (want %v)", typeErr.Field, typeErr.Type)
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			return fmt.Errorf("unknown field %s", strings.TrimPrefix(err.Error(), "json: unknown field "))
		case errors.Is(err, io.EOF):
			return errors.New("body must not be empty")
		case errors.As(err, &tooBig):
			return fmt.Errorf("body must be at most %d bytes", tooBig.Limit)
		default:
			return err
		}
	}
	if dec.More() { // a second JSON value after the first: "{...}{...}"
		return errors.New("body must contain a single JSON object")
	}
	return nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	var req createOrder
	if err := decodeJSON(w, r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "ok: %+v", req)
}

func main() {
	for _, body := range []string{
		`{"customer_id":"c-1","qty":2}`,
		`{"customer_id":"c-1","qty":"two"}`,
		`{"customer_id":"c-1",}`,
		`{"customer_id":"c-1","qty":2,"admin":true}`,
		`{"customer_id":"c-1"`,
		``,
		`{"qty":1}{"qty":2}`,
	} {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest("POST", "/orders", strings.NewReader(body)))
		fmt.Printf("%-44s → %d %s\n", body, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
