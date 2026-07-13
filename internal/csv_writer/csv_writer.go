package csvwriter

import (
	"encoding/csv"
	"health_checker/internal/model"
	"os"
	"strconv"
	"time"
)

type CSVWriter struct {
	writer *csv.Writer
	file   *os.File
}

func NewCSVWriter(path string) (*CSVWriter, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	writer := csv.NewWriter(file)

	writer.Write([]string{
		"Timestamp",
		"url",
		"status_code",
		"latency_ms",
		"error",
	})
	return &CSVWriter{
		writer: writer,
		file:   file,
	}, nil
}

func (c *CSVWriter) Write(r model.Result) {
	c.writer.Write([]string{
		r.TimeStamp.Format(time.RFC3339),
		r.URL,
		strconv.Itoa(r.StatusCode),
		strconv.FormatInt(int64(r.LatencyMS), 10),
		r.Error,
	})

	c.writer.Flush()
}

func (c *CSVWriter) Close() error {
	return c.file.Close()
}
