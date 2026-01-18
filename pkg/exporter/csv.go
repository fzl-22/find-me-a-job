package exporter

import (
	"encoding/csv"
	"fmt"
	"os"
)

func sanitizeCell(cell string) string {
	if len(cell) > 0 && (cell[0] == '=' || cell[0] == '+' || cell[0] == '-' || cell[0] == '@') {
		return "'" + cell
	}
	return cell
}

func sanitizeRecord(record []string) []string {
	for i := range record {
		record[i] = sanitizeCell(record[i])
	}
	return record
}

func ToCSV[T any](filename string, headers []string, data []T, mapper func(T) []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create csv file: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("failed to close file: %w", closeErr)
		}
	}()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("failed to write headers: %w", err)
	}

	for _, item := range data {
		record := sanitizeRecord(mapper(item))
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}
