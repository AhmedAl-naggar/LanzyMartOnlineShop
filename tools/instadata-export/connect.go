package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/microsoft/go-mssqldb/namedpipe"
	_ "github.com/microsoft/go-mssqldb/sharedmemory"
)

func connectionString(server, database, user, password, protocol string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "server=%s;database=%s;encrypt=disable;disableretry=true;connection timeout=8;dial timeout=8;app name=LanzyMart Export", server, database)
	if protocol != "" {
		fmt.Fprintf(&b, ";protocol=%s", protocol)
	}
	if strings.TrimSpace(user) != "" {
		fmt.Fprintf(&b, ";user id=%s;password=%s", user, password)
	}
	return b.String()
}

// normalizeServer turns the names people type into the form SQL Server expects.
// .\\SQLEXPRESS and \\SQLEXPRESS both mean the local SQLEXPRESS instance.
// A LocalDB pipe path is left unchanged.
func normalizeServer(server string) string {
	server = strings.TrimSpace(server)
	if server == "" || isNamedPipe(server) {
		return server
	}
	for strings.Contains(server, `\\`) {
		server = strings.ReplaceAll(server, `\\`, `\`)
	}
	if strings.HasPrefix(server, `\.\`) {
		server = server[1:]
	}
	if strings.HasPrefix(server, `\`) {
		server = `.` + server
	}
	return server
}

func isNamedPipe(server string) bool {
	return strings.Contains(strings.ToLower(server), `\pipe\`)
}

// dialStrings lists connection strings for one server. A LocalDB pipe is
// addressed with the driver's np: prefix so the full pipe path is used.
// A local named instance such as .\SQLEXPRESS is opened on the pipes SSMS
// uses. The driver's shared-memory protocol opens \\.\pipe\SQLLocal\SQLEXPRESS,
// and that pipe accepts the connection and then waits until it times out.
func dialStrings(server, database, user, password string) []string {
	server = normalizeServer(server)
	if isNamedPipe(server) {
		return []string{connectionString("np:"+server, database, user, password, "")}
	}
	host, instance := splitSQLServer(server)
	if instance != "" && isLocalSQLHost(host) {
		return []string{
			connectionString(`np:\\.\pipe\SQLLocal\MSSQL$`+instance, database, user, password, ""),
			connectionString(`np:\\.\pipe\MSSQL$`+instance+`\sql\query`, database, user, password, ""),
			connectionString(server, database, user, password, "tcp"),
		}
	}
	protocols := []string{"lpc", "np", "tcp"}
	if !isLocalSQLHost(host) {
		protocols = []string{"tcp"}
	}
	out := make([]string, len(protocols))
	for i, protocol := range protocols {
		out[i] = connectionString(server, database, user, password, protocol)
	}
	return out
}

func splitSQLServer(server string) (host, instance string) {
	host, instance, _ = strings.Cut(server, `\`)
	return host, instance
}

func isLocalSQLHost(host string) bool {
	switch strings.ToLower(strings.TrimSpace(host)) {
	case ".", "(local)", "localhost", "127.0.0.1", "::1":
		return true
	}
	name, err := os.Hostname()
	return err == nil && name != "" && strings.EqualFold(host, name)
}

func openDB(ctx context.Context, server, database, user, password string) (*sql.DB, error) {
	server = normalizeServer(server)
	resolved, err := resolveServer(ctx, server)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, dsn := range dialStrings(resolved, database, user, password) {
		db, openErr := sql.Open("sqlserver", dsn)
		if openErr != nil {
			lastErr = openErr
			continue
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		pingErr := db.PingContext(pingCtx)
		cancel()
		if pingErr == nil {
			return db, nil
		}
		_ = db.Close()
		lastErr = pingErr
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("could not connect to %s", server)
	}
	return nil, lastErr
}
