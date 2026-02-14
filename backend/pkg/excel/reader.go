package excel

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

type StreamReader struct {
	file   *excelize.File
	rows   *excelize.Rows
	closed bool
}

func NewStreamReader(filePath string) (*StreamReader, error) {
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open excel file: %w", err)
	}

	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		file.Close()
		return nil, fmt.Errorf("no sheets found in excel file")
	}

	rows, err := file.Rows(sheets[0])
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to get rows iterator: %w", err)
	}

	return &StreamReader{
		file:   file,
		rows:   rows,
		closed: false,
	}, nil
}

func (r *StreamReader) ReadHeader() ([]string, error) {
	if !r.rows.Next() {
		return nil, fmt.Errorf("no header row found")
	}

	columns, err := r.rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	return columns, nil
}

func (r *StreamReader) ReadRow(headers []string) (map[string]string, error) {
	if !r.rows.Next() {
		return nil, io.EOF
	}

	columns, err := r.rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to read row: %w", err)
	}

	row := make(map[string]string)
	for i, header := range headers {
		if i < len(columns) {
			row[header] = columns[i]
		} else {
			row[header] = ""
		}
	}

	return row, nil
}

func (r *StreamReader) Close() error {
	if r.closed {
		return nil
	}

	r.closed = true

	if r.rows != nil {
		if err := r.rows.Close(); err != nil {
			return fmt.Errorf("failed to close rows iterator: %w", err)
		}
	}

	if r.file != nil {
		if err := r.file.Close(); err != nil {
			return fmt.Errorf("failed to close excel file: %w", err)
		}
	}

	return nil
}
