package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/lianoi/server-go/internal/models"
	"github.com/lianoi/server-go/internal/storage"
)

var getItems = storage.GetItems

func decodeCreateItemRequest(r *http.Request) (models.CreateItemRequest, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return models.CreateItemRequest{}, fmt.Errorf("read request body: %w", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		return models.CreateItemRequest{}, fmt.Errorf("decode request body: %w", err)
	}

	requiredFields := []string{"name", "price", "available"}
	for _, field := range requiredFields {
		if _, ok := raw[field]; !ok {
			return models.CreateItemRequest{}, fmt.Errorf("missing required field: %s", field)
		}
	}

	var request models.CreateItemRequest
	if err := json.Unmarshal(body, &request); err != nil {
		return models.CreateItemRequest{}, fmt.Errorf("unmarshal request body: %w", err)
	}

	if request.Name == "" {
		return models.CreateItemRequest{}, fmt.Errorf("name must not be empty")
	}

	return request, nil
}

func createItem(request models.CreateItemRequest) (string, error) {
	itemID := uuid.New().String()
	item := models.Item{
		ItemID:      itemID,
		Name:        request.Name,
		Price:       request.Price,
		Available:   request.Available,
		Description: request.Description,
	}

	if err := storage.AppendItem(item); err != nil {
		return "", err
	}

	return itemID, nil
}
