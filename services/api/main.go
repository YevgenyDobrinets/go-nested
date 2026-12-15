package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type apiResponse struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse{Service: "api", Status: "ok"})
	})

	log.Printf("api listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("api server error: %v", err)
	}
}
