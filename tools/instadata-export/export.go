package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// publishMode chooses whether a finished export is pushed to GitHub.
type publishMode int

const (
	// publishWhenToken updates the online shop when githubToken is set.
	publishWhenToken publishMode = iota
	// publishSkip writes the CSV on this computer and leaves GitHub unchanged.
	publishSkip
)

// exportCatalog reads InstaData and writes the shop CSV beside the program.
// The returned text is the message for the person running the export.
func exportCatalog(dir string, mode publishMode, logf func(string)) (string, error) {
	log := func(line string) {
		if logf != nil {
			logf(line)
		}
	}

	settingsPath := filepath.Join(dir, "export-settings.json")
	settings, existed, err := loadSettings(settingsPath)
	if err != nil {
		return "", fmt.Errorf("Could not read %s\n\n%w", settingsPath, err)
	}

	query, queryPath, err := loadQuery(dir, settings)
	if err != nil {
		return "", fmt.Errorf("Could not read the export query.\n\n%w\n\nEdit export-query.sql next to this program. It must return the shop CSV columns.", err)
	}
	log(fmt.Sprintf("Query file: %s", queryPath))

	var (
		used     string
		rows     [][]string
		failures []string
	)
	for _, server := range candidateServers(settings) {
		log(fmt.Sprintf("Connecting to %s / %s ...", server, settings.Database))
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		rows, err = fetchProducts(ctx, server, settings.Database, settings.User, settings.Password, query)
		cancel()
		if err != nil {
			var opened queryError
			if errors.As(err, &opened) {
				// The instance opened. Another local SQL Server must not replace it.
				err = fmt.Errorf("%s", serverFailure(server, err))
				log("  " + err.Error())
				failures = []string{err.Error()}
				break
			}
			line := serverFailure(server, err)
			failures = append(failures, line)
			log("  " + line)
			continue
		}
		used = server
		break
	}

	if used == "" {
		if !existed {
			_ = saveSettings(settingsPath, settings)
		}
		detail := "no server responded"
		if len(failures) > 0 {
			detail = strings.Join(failures, "\n")
		}
		return "", fmt.Errorf("Could not export products from %s on %s.\n\n%s\n\nUse the server name shown in SSMS, such as .\\SQLEXPRESS or (localdb)\\MSSQLLocalDB. One backslash. Leave the user empty to use Windows login.", settings.Database, normalizeServer(settings.Server), detail)
	}

	out := settings.OutputFile
	if !filepath.IsAbs(out) {
		out = filepath.Join(dir, out)
	}
	out = stampedOutputPath(out, time.Now())
	if err := writeProductsCSV(out, rows); err != nil {
		return "", fmt.Errorf("Could not write the CSV file.\n\n%w", err)
	}
	if !existed {
		settings.Server = used
		_ = saveSettings(settingsPath, settings)
	}

	message := fmt.Sprintf("Exported %d products from %s.\n\n%s", len(rows), used, out)
	if mode == publishSkip {
		message += "\n\nSaved on this computer only. The online store was not changed.\n\nتم حفظ الملف على هذا الجهاز فقط. المتجر الإلكتروني لم يتغير."
		return message, nil
	}
	if strings.TrimSpace(settings.GitHubToken) == "" {
		message += "\n\nThe online store was not updated. Put a GitHub token in the export window, then export again. The store updates by itself after that. No Admin upload is required.\n\nتم حفظ الملف. أضف رمز GitHub في النافذة ليصل الكتالوج للمتجر بدون شاشة الأدمن."
		return message, nil
	}

	log("Publishing catalog to GitHub...")
	pubCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	pubErr := publishCatalog(pubCtx, settings, rows)
	cancel()
	if pubErr != nil {
		return "", fmt.Errorf("%s\n\nGitHub was not updated.\n\n%w\n\nThe token needs Contents: Read and write on %s/%s.", message, pubErr, settings.GitHubOwner, settings.GitHubRepo)
	}
	message += fmt.Sprintf("\n\nPublished to %s/%s on branch %s.\nThe online store updates when GitHub Pages finishes, usually within a few minutes. Admin upload is not required.\n\nتم النشر على GitHub. المتجر يتحدث بعد انتهاء صفحات GitHub.", settings.GitHubOwner, settings.GitHubRepo, settings.GitHubBranch)
	return message, nil
}

// serverFailure names the instance once. SqlClient errors already include it.
func serverFailure(server string, err error) string {
	detail := strings.TrimSpace(err.Error())
	if detail == "" {
		return server
	}
	if strings.HasPrefix(detail, server+":") || strings.HasPrefix(detail, server+" ") {
		return detail
	}
	return server + ": " + detail
}
