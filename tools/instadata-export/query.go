package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"
)

//go:embed query.sql
var productSelect string

var errNoProducts = errors.New("the query returned no products")

func productQuery() string {
	return "SET NOCOUNT ON;\n" + productSelect
}

func readProducts(ctx context.Context, db *sql.DB) ([][]string, error) {
	rows, err := db.QueryContext(ctx, productQuery())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if len(cols) != len(csvHeaders) {
		return nil, fmt.Errorf("expected %d columns, got %d (%s)", len(csvHeaders), len(cols), strings.Join(cols, ", "))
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
