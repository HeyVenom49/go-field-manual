// End to end: a client with a deadline calls a slow HTTP handler. The client
// gives up, the server notices through r.Context(), and stops its work.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	handlerResult := make(chan string, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond): // a slow report query
			fmt.Fprintln(w, "report ready")
			handlerResult <- "handler finished the work"
		case <-r.Context().Done(): // cancelled when the client disconnects
			handlerResult <- "handler stopped early: " + r.Context().Err().Error()
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/report", nil)

	_, err := http.DefaultClient.Do(req)
	fmt.Println("client error is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))

	select {
	case msg := <-handlerResult:
		fmt.Println(msg)
	case <-time.After(2 * time.Second):
		fmt.Println("handler never reported")
	}
}
