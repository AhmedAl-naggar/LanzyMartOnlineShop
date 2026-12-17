package main

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

//go:embed query.sql
var productSelect string

var errNoProducts = errors.New("the query returned no products")

func productQuery() string {
	query, err := prepareQuery(productSelect)
	if err != nil {
		return "SET NOCOUNT ON;\n" + productSelect
	}
	return query
}

// loadQuery reads the SQL file named in settings. A missing file is created
// from the built-in query so it can be edited beside the program.
func loadQuery(dir string, settings Settings) (string, string, error) {
	path := settings.QueryFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", path, err
		}
		if writeErr := os.WriteFile(path, []byte(productSelect), 0o644); writeErr != nil {
			return "", path, writeErr
		}
		data = []byte(productSelect)
	}
	query, err := prepareQuery(decodeQueryText(data))
	if err != nil {
		return "", path, fmt.Errorf("%s: %w", path, err)
	}
	return query, path, nil
}

func decodeQueryText(data []byte) string {
	if bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}) {
		return string(data[3:])
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xFE}) && len(data) >= 4 {
		raw := data[2:]
		if len(raw)%2 == 1 {
			raw = raw[:len(raw)-1]
		}
		units := make([]uint16, len(raw)/2)
		for i := range units {
			units[i] = uint16(raw[i*2]) | uint16(raw[i*2+1])<<8
		}
		return string(utf16.Decode(units))
	}
	return string(data)
}

// prepareQuery turns an SSMS script into one statement the exporter can run.
// USE and GO are removed because the database is already selected.
func prepareQuery(raw string) (string, error) {
	var b strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(line, "\r"))
		upper := strings.ToUpper(trimmed)
		if upper == "GO" || strings.HasPrefix(upper, "USE ") || strings.HasPrefix(upper, "USE\t") {
			continue
		}
		b.WriteString(line)
		if !strings.HasSuffix(line, "\n") {
			b.WriteByte('\n')
		}
	}
	query := strings.TrimSpace(b.String())
	if query == "" {
		return "", errors.New("the query file is empty")
	}
	if !strings.Contains(strings.ToUpper(query), "SET NOCOUNT ON") {
		query = "SET NOCOUNT ON;\n" + query
	}
	return query, nil
}

func readProducts(ctx context.Context, db *sql.DB, query string) ([][]string, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if err := checkExportColumns(cols); err != nil {
		return nil, err
	}

	var out [][]string
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		record := make([]string, len(cols))
		for i, v := range vals {
			record[i] = formatCell(v)
		}
		out = append(out, record)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errNoProducts
	}
	return out, nil
}

func checkExportColumns(cols []string) error {
	if len(cols) != len(csvHeaders) {
		return fmt.Errorf("the query returned %d columns, expected %d (%s)", len(cols), len(csvHeaders), strings.Join(csvHeaders, ", "))
	}
	for i, header := range csvHeaders {
		if !strings.EqualFold(strings.TrimSpace(cols[i]), header) {
			return fmt.Errorf("column %d is %q, expected %q. The query must return: %s", i+1, cols[i], header, strings.Join(csvHeaders, ", "))
		}
	}
	return nil
}
