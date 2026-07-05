package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/lianoi/server-go/internal/models"
	"github.com/lianoi/server-go/internal/storage"
)

var getItems = storage.GetItems

func decodeCreateItemRequest(r *http.Request) (models.CreateItemRequest, error) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var request models.CreateItemRequest
	if err := dec.Decode(&request); err != nil {
		return models.CreateItemRequest{}, fmt.Errorf("decode request body: %w", err)
	}
	if dec.More() {
		return models.CreateItemRequest{}, fmt.Errorf("unexpected data after request body")
	}

	// Required fields: a nil pointer means the key was absent from the body.
	if request.Name == nil {
		return models.CreateItemRequest{}, fmt.Errorf("missing required field: name")
	}
	if request.Price == nil {
		return models.CreateItemRequest{}, fmt.Errorf("missing required field: price")
	}
	if request.Available == nil {
		return models.CreateItemRequest{}, fmt.Errorf("missing required field: available")
	}

	if strings.TrimSpace(*request.Name) == "" {
		return models.CreateItemRequest{}, fmt.Errorf("name must not be empty")
	}
	if *request.Price < 0 {
		return models.CreateItemRequest{}, fmt.Errorf("price must not be negative")
	}

	return request, nil
}

func createItem(request models.CreateItemRequest) (string, error) {
	itemID := uuid.New().String()
	item := models.Item{
		ItemID:      itemID,
		Name:        *request.Name,
		Price:       *request.Price,
		Available:   *request.Available,
		Description: request.Description,
	}

	if err := storage.AppendItem(item); err != nil {
		return "", err
	}

	return itemID, nil
}
