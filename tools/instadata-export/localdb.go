package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func localDBInstanceName(server string) (string, bool) {
	s := strings.TrimSpace(server)
	if len(s) < len("(localdb)") || !strings.EqualFold(s[:len("(localdb)")], "(localdb)") {
		return "", false
	}
	rest := strings.TrimSpace(s[len("(localdb)"):])
	rest = strings.TrimPrefix(rest, `\`)
	rest = strings.TrimPrefix(rest, "/")
	rest = strings.TrimSpace(rest)
	if rest == "" {
		rest = "MSSQLLocalDB"
	}
	return rest, true
}

func parseInstancePipe(text string) string {
	var fallback string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		pipe := pipePath(line)
		if pipe == "" {
			continue
		}
		// Prefer the English label when it is present. A translated
		// SqlLocalDB.exe still prints the same \\.\pipe\ path.
		const label = "instance pipe name:"
		if len(line) >= len(label) && strings.EqualFold(line[:len(label)], label) {
			return pipe
		}
		if fallback == "" {
			fallback = pipe
		}
	}
	return fallback
}

func pipePath(line string) string {
	lower := strings.ToLower(line)
	idx := strings.Index(lower, `\\.\pipe\`)
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(line[idx:])
}

func findSqlLocalDB() (string, error) {
	if path, err := exec.LookPath("sqllocaldb"); err == nil {
		return path, nil
	}
	if path, err := exec.LookPath("SqlLocalDB.exe"); err == nil {
		return path, nil
	}
	roots := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramW6432")}
	versions := []string{"170", "160", "150", "140", "130", "120", "110"}
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		for _, version := range versions {
			path := filepath.Join(root, "Microsoft SQL Server", version, "Tools", "Binn", "SqlLocalDB.exe")
			info, err := os.Stat(path)
			if err == nil && !info.IsDir() {
				return path, nil
			}
		}
	}
	return "", fmt.Errorf("SqlLocalDB.exe was not found. Install SQL Server LocalDB, or set \"server\" in export-settings.json to the instance name from SSMS (for example .\\SPAXET)")
}

// resolveServer turns (localdb)\Instance into the named pipe LocalDB is actually listening on.
// Other server names are returned unchanged.
func resolveServer(ctx context.Context, server string) (string, error) {
	instance, ok := localDBInstanceName(server)
	if !ok {
		return server, nil
	}
	exe, err := findSqlLocalDB()
	if err != nil {
		return "", err
	}
	startCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	start := exec.CommandContext(startCtx, exe, "start", instance)
	_, _ = start.CombinedOutput()

	info := exec.CommandContext(startCtx, exe, "info", instance)
	out, err := info.CombinedOutput()
	pipe := parseInstancePipe(string(out))
	if pipe == "" {
		detail := strings.TrimSpace(string(out))
		if err != nil && detail == "" {
			detail = err.Error()
		}
		if detail == "" {
			detail = "no pipe name"
		}
		return "", fmt.Errorf("LocalDB instance %s is not running (%s)", instance, detail)
	}
	return pipe, nil
}
