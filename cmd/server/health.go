package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// healthResponse is the JSON body returned by the /health endpoint.
type healthResponse struct {
	Status string `json:"status"`
}

// healthHandler reports that the server process is up and able to respond.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(healthResponse{Status: "healthy"}); err != nil {
		log.Printf("health: failed to write response: %v", err)
	}
}
