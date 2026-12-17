package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(run(filepath.Dir(exe)))
}

func run(dir string) int {
	fmt.Println("LanzyMart — export products from InstaData")
	settingsPath := filepath.Join(dir, "export-settings.json")
	settings, existed, err := loadSettings(settingsPath)
	if err != nil {
		fail(fmt.Sprintf("Could not read %s\n\n%v", settingsPath, err))
		return 1
	}

	query, queryPath, err := loadQuery(dir, settings)
	if err != nil {
		fail(fmt.Sprintf("Could not read the export query.\n\n%v\n\nEdit export-query.sql next to this program. It must return the shop CSV columns.", err))
		return 1
	}
	fmt.Printf("Query file: %s\n", queryPath)

	var (
		lastErr error
		used    string
		rows    [][]string
	)
	for _, server := range candidateServers(settings) {
		fmt.Printf("Connecting to %s / %s ...\n", server, settings.Database)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		db, openErr := openDB(ctx, server, settings.Database, settings.User, settings.Password)
		if openErr != nil {
			lastErr = openErr
			fmt.Printf("  %v\n", openErr)
			cancel()
			continue
		}
		rows, err = readProducts(ctx, db, query)
		_ = db.Close()
		cancel()
		if err != nil {
			// The instance opened. Another local SQL Server must not replace it.
			lastErr = fmt.Errorf("%s: %w", server, err)
			fmt.Printf("  %v\n", lastErr)
			break
		}
		used = server
		break
	}

	if used == "" {
		if !existed {
			_ = saveSettings(settingsPath, settings)
		}
		detail := "no server responded"
		if lastErr != nil {
			detail = lastErr.Error()
		}
		fail(fmt.Sprintf("Could not export products from %s.\n\n%s\n\nEdit export-settings.json next to this program. Set \"server\" to the name shown in SSMS, for example (localdb)\\MSSQLLocalDB or .\\SPAXET. Leave \"user\" empty to use Windows login.", settings.Database, detail))
		return 1
	}

	out := settings.OutputFile
	if !filepath.IsAbs(out) {
		out = filepath.Join(dir, out)
	}
	out = stampedOutputPath(out, time.Now())
	if err := writeProductsCSV(out, rows); err != nil {
		fail(fmt.Sprintf("Could not write the CSV file.\n\n%v", err))
		return 1
	}
	if !existed {
		settings.Server = used
		_ = saveSettings(settingsPath, settings)
	}

	message := fmt.Sprintf("Exported %d products from %s.\n\n%s\n\nIn the shop: Admin → Import CSV → Publish.\n\nتم تصدير %d منتجاً. استورد الملف من شاشة الأدمن ثم انشره.", len(rows), used, out, len(rows))
	fmt.Println(message)
	notify("LanzyMart export", message, false)
	return 0
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	notify("LanzyMart export", message, true)
}
