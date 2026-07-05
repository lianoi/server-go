package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/lianoi/server-go/internal/models"
)

func HealthCheckHandlerFunc(w http.ResponseWriter, _ *http.Request) {
	response := models.HealthCheckResponse{Status: "OK"}
	writeJSON(w, http.StatusOK, response)
}

func GetItemsHandlerFunc(w http.ResponseWriter, _ *http.Request) {
	items, err := getItems()
	if err != nil {
		log.Printf("get items: %v", err)
		writeJSON(w, http.StatusOK, models.GetItemResponse{
			Success: false,
			Items:   []models.Item{},
		})
		return
	}

	writeJSON(w, http.StatusOK, models.GetItemResponse{
		Success: true,
		Items:   items,
	})
}

func CreateItemHandlerFunc(w http.ResponseWriter, r *http.Request) {
	request, err := decodeCreateItemRequest(r)
	if err != nil {
		log.Printf("validate create item request: %v", err)
		writeJSON(w, http.StatusBadRequest, models.CreateItemResponse{Success: false})
		return
	}

	itemID, err := createItem(request)
	if err != nil {
		log.Printf("create item: %v", err)
		writeJSON(w, http.StatusInternalServerError, models.CreateItemResponse{Success: false})
		return
	}

	writeJSON(w, http.StatusCreated, models.CreateItemResponse{
		Success: true,
		ItemID:  itemID,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("encode json response: %v", err)
	}
}
