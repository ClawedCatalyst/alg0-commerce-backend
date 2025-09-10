package main

import (
	"encoding/json"
	"net/http"
	"fmt"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	// set content-type to JSON
	w.Header().Set("Content-Type", "application/json")
	
	// create response struct
	resp := HealthResponse{Status: "healthy"}
	
	// encode as JSON
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
