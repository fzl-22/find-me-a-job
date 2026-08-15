package ports

// Exporter is the contract for persisting job analysis results.
type Exporter interface {
	ExportCSV(filename string, headers []string, rows [][]string) error
}
