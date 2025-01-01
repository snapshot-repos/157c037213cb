// Tiny HTTP server. The actual response is irrelevant — what matters is
// the multi-stage Dockerfile shape that builds it.

package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok\n"))
	})

	log.Printf("fixture server listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
