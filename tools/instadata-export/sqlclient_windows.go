//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func fetchProducts(ctx context.Context, server, database, user, password, query string) ([][]string, error) {
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		return fetchProductsDriver(ctx, server, database, user, password, query)
	}
	var failures []string
	for _, source := range sqlClientSources(server) {
		rows, err := queryWithSqlClient(ctx, powershell, source, database, user, password, query)
		if err == nil {
			return rows, nil
		}
		var opened queryError
		if errors.As(err, &opened) {
			return nil, err
		}
		failures = append(failures, source+": "+err.Error())
	}
	if len(failures) == 0 {
		return nil, fmt.Errorf("could not connect to %s", server)
	}
	return nil, errors.New(strings.Join(failures, "\n"))
}

func queryWithSqlClient(ctx context.Context, powershell, server, database, user, password, query string) ([][]string, error) {
	dir, err := os.MkdirTemp("", "lanzy-sql-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	queryPath := filepath.Join(dir, "query.sql")
	outPath := filepath.Join(dir, "result.json")
	errPath := filepath.Join(dir, "error.txt")
	scriptPath := filepath.Join(dir, "query.ps1")
	if err := os.WriteFile(queryPath, []byte(query), 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(scriptPath, []byte(sqlClientScript), 0o600); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	cmd.Env = append(os.Environ(),
		"LANZY_SQL_SERVER="+server,
		"LANZY_SQL_DATABASE="+database,
		"LANZY_SQL_USER="+user,
		"LANZY_SQL_PASSWORD="+password,
		"LANZY_SQL_FILE="+queryPath,
		"LANZY_SQL_OUT="+outPath,
		"LANZY_SQL_ERR="+errPath,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	output, runErr := cmd.CombinedOutput()
	if runErr == nil {
		data, err := os.ReadFile(outPath)
		if err != nil {
			return nil, err
		}
		return parseProductPayload(data)
	}
	detail := strings.TrimSpace(string(output))
	if data, err := os.ReadFile(errPath); err == nil && strings.TrimSpace(string(data)) != "" {
		detail = strings.TrimSpace(string(data))
	}
	if detail == "" {
		detail = runErr.Error()
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) && exitErr.ExitCode() == 2 {
		return nil, queryError{err: errors.New(detail)}
	}
	return nil, errors.New(detail)
}

const sqlClientScript = `
$ErrorActionPreference = 'Stop'
function Write-Err($message) {
  [IO.File]::WriteAllText($env:LANZY_SQL_ERR, [string]$message, [Text.UTF8Encoding]::new($false))
}
function Cell($value) {
  if ($null -eq $value -or $value -is [DBNull]) { return '' }
  if ($value -is [datetime]) { return $value.ToString('yyyy-MM-dd', [Globalization.CultureInfo]::InvariantCulture) }
  if ($value -is [bool]) { if ($value) { return 'true' }; return 'false' }
  return $value.ToString([Globalization.CultureInfo]::InvariantCulture)
}
try {
  Add-Type -AssemblyName System.Data
  Add-Type -AssemblyName System.Web.Extensions
  $builder = New-Object System.Data.SqlClient.SqlConnectionStringBuilder
  $builder.DataSource = $env:LANZY_SQL_SERVER
  $builder.InitialCatalog = $env:LANZY_SQL_DATABASE
  $builder.Encrypt = $false
  $builder.TrustServerCertificate = $true
  $builder.ConnectTimeout = 20
  $builder.Pooling = $false
  $builder.ApplicationName = 'LanzyMart Export'
  if ([string]::IsNullOrWhiteSpace($env:LANZY_SQL_USER)) {
    $builder.IntegratedSecurity = $true
  } else {
    $builder.UserID = $env:LANZY_SQL_USER
    $builder.Password = $env:LANZY_SQL_PASSWORD
  }
  $conn = New-Object System.Data.SqlClient.SqlConnection $builder.ConnectionString
  try { $conn.Open() } catch { Write-Err $_.Exception.Message; exit 1 }
  try {
    $cmd = $conn.CreateCommand()
    $cmd.CommandTimeout = 180
    $cmd.CommandText = [IO.File]::ReadAllText($env:LANZY_SQL_FILE, [Text.UTF8Encoding]::new($false))
    $reader = $cmd.ExecuteReader()
    $columns = New-Object System.Collections.Generic.List[string]
    for ($i = 0; $i -lt $reader.FieldCount; $i++) { $columns.Add($reader.GetName($i)) }
    $rows = New-Object System.Collections.Generic.List[object]
    while ($reader.Read()) {
      $vals = New-Object object[] $reader.FieldCount
      for ($i = 0; $i -lt $reader.FieldCount; $i++) {
        if ($reader.IsDBNull($i)) { $vals[$i] = '' } else { $vals[$i] = Cell $reader.GetValue($i) }
      }
      $rows.Add($vals)
    }
    $reader.Close()
    $serializer = New-Object System.Web.Script.Serialization.JavaScriptSerializer
    $serializer.MaxJsonLength = 67108864
    $payload = New-Object 'System.Collections.Generic.Dictionary[string,object]'
    $payload['columns'] = $columns
    $payload['rows'] = $rows
    $json = $serializer.Serialize($payload)
    [IO.File]::WriteAllText($env:LANZY_SQL_OUT, $json, [Text.UTF8Encoding]::new($false))
  } catch {
    Write-Err $_.Exception.Message
    exit 2
  } finally {
    $conn.Close()
  }
} catch {
  Write-Err $_.Exception.Message
  exit 1
}
`
