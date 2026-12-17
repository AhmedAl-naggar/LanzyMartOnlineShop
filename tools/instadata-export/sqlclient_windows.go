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
		failures = append(failures, err.Error())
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
function Write-Err($record) {
  $parts = New-Object System.Collections.Generic.List[string]
  $current = $record.Exception
  while ($null -ne $current) {
    $text = ([string]$current.Message).Trim()
    if ($text -ne '' -and -not $parts.Contains($text)) { $parts.Add($text) }
    $current = $current.InnerException
  }
  if ($parts.Count -eq 0) { $parts.Add([string]$record) }
  [IO.File]::WriteAllText($env:LANZY_SQL_ERR, ($parts -join ' '), [Text.UTF8Encoding]::new($false))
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
  # Property assignment on this builder is sent through the connection-string
  # indexer. Windows PowerShell loads the .NET Framework client, and that
  # client spells the trust-server-certificate keyword without spaces. Call the
  # property setters so the builder writes keywords it actually accepts.
  $builder = New-Object System.Data.SqlClient.SqlConnectionStringBuilder
  $builder.set_DataSource([string]$env:LANZY_SQL_SERVER)
  $builder.set_InitialCatalog([string]$env:LANZY_SQL_DATABASE)
  $builder.set_Encrypt($false)
  $builder.set_ConnectTimeout(30)
  $builder.set_Pooling($false)
  $builder.set_ApplicationName('LanzyMart Export')
  $trust = $builder.GetType().GetMethod('set_TrustServerCertificate')
  if ($null -ne $trust) { [void]$trust.Invoke($builder, @($true)) }
  if ([string]::IsNullOrWhiteSpace($env:LANZY_SQL_USER)) {
    $builder.set_IntegratedSecurity($true)
  } else {
    $builder.set_UserID([string]$env:LANZY_SQL_USER)
    $builder.set_Password([string]$env:LANZY_SQL_PASSWORD)
  }
  $conn = New-Object System.Data.SqlClient.SqlConnection ($builder.ToString())
  try { $conn.Open() } catch { Write-Err $_; exit 1 }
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
    Write-Err $_
    exit 2
  } finally {
    $conn.Close()
  }
} catch {
  Write-Err $_
  exit 1
}
`
