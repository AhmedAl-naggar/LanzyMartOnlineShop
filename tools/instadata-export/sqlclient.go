package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// queryError means the server accepted the connection and the query failed.
type queryError struct {
	err error
}

func (e queryError) Error() string { return e.err.Error() }
func (e queryError) Unwrap() error { return e.err }

func fetchProductsDriver(ctx context.Context, server, database, user, password, query string) ([][]string, error) {
	db, err := openDB(ctx, server, database, user, password)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := readProducts(ctx, db, query)
	if err != nil {
		return nil, queryError{err: err}
	}
	return rows, nil
}

// sqlClientSources are the names the Windows SQL client should try.
// lpc: forces the shared-memory path SSMS uses. TCP 1433 is not one of them.
func sqlClientSources(server string) []string {
	server = normalizeServer(server)
	if _, ok := localDBInstanceName(server); ok {
		return []string{server}
	}
	host, instance := splitSQLServer(server)
	out := []string{server}
	if instance != "" && isLocalSQLHost(host) {
		out = append(out,
			"lpc:"+server,
			`np:\\.\pipe\MSSQL$`+instance+`\sql\query`,
			`np:\\.\pipe\SQLLocal\MSSQL$`+instance,
		)
	}
	return out
}

func parseProductPayload(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	var payload struct {
		Columns []string   `json:"columns"`
		Rows    [][]string `json:"rows"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("could not read the SQL result: %w", err)
	}
	if err := checkExportColumns(payload.Columns); err != nil {
		return nil, queryError{err: err}
	}
	if len(payload.Rows) == 0 {
		return nil, queryError{err: errNoProducts}
	}
	rows := make([][]string, 0, len(payload.Rows))
	for _, row := range payload.Rows {
		record := make([]string, len(csvHeaders))
		for i := range record {
			if i < len(row) && row[i] != "" {
				record[i] = strings.TrimSpace(row[i])
			}
		}
		rows = append(rows, record)
	}
	return rows, nil
}
