package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/devtools-invoice/internal/invoice"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	service := invoice.Service{PDF: invoice.PDFClient{APIKey: key, MaxRetries: 3}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /invoice", func(w http.ResponseWriter, r *http.Request) {
		var order invoice.DeveloperOrder
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&order); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid order: " + err.Error()})
			return
		}
		result, err := service.Create(r.Context(), order)
		if err != nil {
			var apiErr *invoice.APIError
			if errors.As(err, &apiErr) {
				status := apiErr.HTTPStatus
				if status < 400 || status >= 500 {
					status = http.StatusBadGateway
				}
				writeJSON(w, status, map[string]string{"error": apiErr.Message, "code": apiErr.Code})
				return
			}
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, result)
	})

	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("invoice service listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}
