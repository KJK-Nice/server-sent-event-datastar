package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)

		for {
			select {
			case <-r.Context().Done():
				return
			default:
			}

			fmt.Fprintf(w, "data: ping\n\n")

			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}

			time.Sleep(10 * time.Second)
		}
	})

	http.ListenAndServe(":8080", nil)
}
