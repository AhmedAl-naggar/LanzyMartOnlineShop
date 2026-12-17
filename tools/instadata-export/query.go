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

func queryPath(dir string, settings Settings) string {
	path := settings.QueryFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return path
}

// loadQuery reads the SQL file named in settings. A missing file is created
// from the built-in query so it can be edited beside the program.
func loadQuery(dir string, settings Settings) (string, string, error) {
	text, path, err := readQuerySource(dir, settings)
	if err != nil {
		return "", path, err
	}
	query, err := prepareQuery(text)
	if err != nil {
		return "", path, fmt.Errorf("%s: %w", path, err)
	}
	return query, path, nil
}

// readQuerySource returns the query file as the person edited it.
func readQuerySource(dir string, settings Settings) (string, string, error) {
	path := queryPath(dir, settings)
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return "", path, err
		}
		if writeErr := os.WriteFile(path, []byte(productSelect), 0o644); writeErr != nil {
			return "", path, writeErr
		}
		return productSelect, path, nil
	}
	return decodeQueryText(data), path, nil
}

func writeQuerySource(dir string, settings Settings, text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("the query file is empty")
	}
	if len(text) > 512*1024 {
		return "", errors.New("the query file is too large")
	}
	path := queryPath(dir, settings)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".lanzy-query-*.sql")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	if _, err := tmp.WriteString(text); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	if err := replaceFile(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return "", err
	}
	return path, nil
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
