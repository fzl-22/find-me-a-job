package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
)

func ToCSV[T any](filename string, data []T, headers []string, mapper func(T) []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create csv file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("failed to write headers: %w", err)
	}

	for _, item := range data {
		record := mapper(item)
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}
