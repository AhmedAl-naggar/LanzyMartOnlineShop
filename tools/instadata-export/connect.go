package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/microsoft/go-mssqldb/namedpipe"
	_ "github.com/microsoft/go-mssqldb/sharedmemory"
)

func connectionString(server, database, user, password string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "server=%s;database=%s;encrypt=disable;disableretry=true;connection timeout=12;dial timeout=12;app name=LanzyMart Export", server, database)
	// A LocalDB pipe is already the exact named-pipe path. Skip TCP and SQL Browser.
	if strings.HasPrefix(server, `\\`) {
		b.WriteString(";protocol=np")
	}
	if strings.TrimSpace(user) != "" {
		fmt.Fprintf(&b, ";user id=%s;password=%s", user, password)
	}
	return b.String()
}

func openDB(ctx context.Context, server, database, user, password string) (*sql.DB, error) {
	resolved, err := resolveServer(ctx, server)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlserver", connectionString(resolved, database, user, password))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
