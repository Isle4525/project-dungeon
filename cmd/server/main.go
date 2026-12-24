package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

func main() {

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	fmt.Println("Server start on port 8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		os.Exit(1)
	}

}
