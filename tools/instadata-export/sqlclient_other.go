//go:build !windows

package main

import "context"

func fetchProducts(ctx context.Context, server, database, user, password, query string) ([][]string, error) {
	return fetchProductsDriver(ctx, server, database, user, password, query)
}
