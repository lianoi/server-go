package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lianoi/server-go/internal/models"
)

const defaultStorageFile = "file_store/item_objects.csv"

var csvHeader = []string{"itemId", "name", "price", "available", "description"}

// FilePath returns the configured storage file path.
func FilePath() string {
	if path := os.Getenv("STORAGE_FILE_NAME"); path != "" {
		return path
	}
	return defaultStorageFile
}

// GetItems reads all items from the CSV storage file.
func GetItems() ([]models.Item, error) {
	path := FilePath()
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Item{}, nil
		}
		return nil, fmt.Errorf("open storage file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read storage file: %w", err)
	}

	if len(records) == 0 {
		return []models.Item{}, nil
	}

	start := 0
	if len(records) > 0 && isHeaderRow(records[0]) {
		start = 1
	}

	items := make([]models.Item, 0, len(records)-start)
	for _, record := range records[start:] {
		if len(record) == 0 || strings.TrimSpace(record[0]) == "" {
			continue
		}
		item, err := recordToItem(record)
		if err != nil {
			return nil, fmt.Errorf("parse item row: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// AppendItem appends a new item to the CSV storage file.
func AppendItem(item models.Item) error {
	path := FilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}

	needsHeader := false
	if info, err := os.Stat(path); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("stat storage file: %w", err)
		}
		needsHeader = true
	} else if info.Size() == 0 {
		needsHeader = true
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open storage file for append: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if needsHeader {
		if err := writer.Write(csvHeader); err != nil {
			return fmt.Errorf("write csv header: %w", err)
		}
	}

	if err := writer.Write(itemToRecord(item)); err != nil {
		return fmt.Errorf("write item row: %w", err)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush csv writer: %w", err)
	}

	return nil
}

func isHeaderRow(record []string) bool {
	if len(record) < len(csvHeader) {
		return false
	}
	for i, col := range csvHeader {
		if !strings.EqualFold(strings.TrimSpace(record[i]), col) {
			return false
		}
	}
	return true
}

func recordToItem(record []string) (models.Item, error) {
	if len(record) < 4 {
		return models.Item{}, fmt.Errorf("expected at least 4 columns, got %d", len(record))
	}

	price, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
	if err != nil {
		return models.Item{}, fmt.Errorf("parse price %q: %w", record[2], err)
	}

	available, err := strconv.ParseBool(strings.TrimSpace(record[3]))
	if err != nil {
		return models.Item{}, fmt.Errorf("parse available %q: %w", record[3], err)
	}

	item := models.Item{
		ItemID:    strings.TrimSpace(record[0]),
		Name:      strings.TrimSpace(record[1]),
		Price:     price,
		Available: available,
	}
	if len(record) > 4 {
		item.Description = strings.TrimSpace(record[4])
	}

	return item, nil
}

func itemToRecord(item models.Item) []string {
	return []string{
		item.ItemID,
		item.Name,
		strconv.FormatFloat(item.Price, 'f', -1, 64),
		strconv.FormatBool(item.Available),
		item.Description,
	}
}
