package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func localJSON(t *testing.T, app *uiApp, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != "" {
		reader = bytes.NewReader([]byte(body))
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:9"
	req.Host = "127.0.0.1:48721"
	if method == http.MethodPost || method == http.MethodPut {
		req.Header.Set("X-Lanzy-Export", "1")
	}
	rec := httptest.NewRecorder()
	app.handler().ServeHTTP(rec, req)
	return rec
}

func TestUIPageAndLocalOnly(t *testing.T) {
	app := newUIApp(t.TempDir())
	page := localJSON(t, app, http.MethodGet, "/", "")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Export now") || !strings.Contains(page.Body.String(), "تصدير الآن") {
		t.Fatalf("page = %d %s", page.Code, page.Body.String()[:80])
	}

	remote := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	remote.RemoteAddr = "8.8.8.8:9"
	remote.Host = "127.0.0.1:48721"
	rec := httptest.NewRecorder()
	app.handler().ServeHTTP(rec, remote)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("remote = %d", rec.Code)
	}

	cross := httptest.NewRequest(http.MethodPost, "/api/export", strings.NewReader(`{"publish":false}`))
	cross.RemoteAddr = "127.0.0.1:9"
	cross.Host = "127.0.0.1:48721"
	cross.Header.Set("Origin", "https://evil.example")
	cross.Header.Set("X-Lanzy-Export", "1")
	rec = httptest.NewRecorder()
	app.handler().ServeHTTP(rec, cross)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site = %d", rec.Code)
	}

	missing := localJSON(t, app, http.MethodPost, "/api/quit", "")
	req := httptest.NewRequest(http.MethodPost, "/api/quit", nil)
	req.RemoteAddr = "127.0.0.1:9"
	req.Host = "127.0.0.1:48721"
	rec = httptest.NewRecorder()
	app.handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing header = %d", rec.Code)
	}
	if missing.Code != http.StatusOK {
		t.Fatalf("quit = %d %s", missing.Code, missing.Body)
	}
}

func TestUISettingsHideSecrets(t *testing.T) {
	dir := t.TempDir()
	app := newUIApp(dir)
	settings := defaultSettings()
	settings.Server = `.\SPAXET`
	settings.User = "sa"
	settings.Password = "sql-secret-value"
	settings.GitHubToken = "ghp_test_secret_value"
	if err := saveSettings(filepath.Join(dir, "export-settings.json"), settings); err != nil {
		t.Fatal(err)
	}

	rec := localJSON(t, app, http.MethodGet, "/api/settings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "sql-secret-value") || strings.Contains(rec.Body.String(), "ghp_test_secret_value") {
		t.Fatalf("secrets leaked: %s", rec.Body)
	}
	var view settingsView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.WindowsLogin || !view.PasswordSet || !view.GitHubTokenSet || view.Server != `.\SPAXET` {
		t.Fatalf("%+v", view)
	}

	rec = localJSON(t, app, http.MethodPut, "/api/settings", `{
		"server":".\\SPAXET",
		"database":"InstaData",
		"outputFile":"lanzy-products-IMPORT-READY.csv",
		"queryFile":"export-query.sql",
		"user":"sa",
		"password":"",
		"windowsLogin":false,
		"clearPassword":false,
		"searchOtherServers":false,
		"githubToken":"",
		"clearToken":false,
		"githubOwner":"AhmedAl-naggar",
		"githubRepo":"LanzyMartOnlineShop",
		"githubBranch":"main",
		"githubCsvPath":"lanzy-products-IMPORT-READY.csv",
		"githubProductsPath":"public/products.json"
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("put = %d %s", rec.Code, rec.Body)
	}
	kept, _, err := loadSettings(filepath.Join(dir, "export-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if kept.Password != "sql-secret-value" || kept.GitHubToken != "ghp_test_secret_value" || kept.SearchOtherServers {
		t.Fatalf("blank fields replaced secrets: %+v", kept)
	}

	rec = localJSON(t, app, http.MethodPut, "/api/settings", `{
		"server":"(localdb)\\MSSQLLocalDB",
		"database":"InstaData",
		"outputFile":"lanzy-products-IMPORT-READY.csv",
		"queryFile":"custom.sql",
		"user":"",
		"password":"",
		"windowsLogin":true,
		"clearPassword":false,
		"searchOtherServers":true,
		"githubToken":"ghp_new_token",
		"clearToken":false,
		"githubOwner":"",
		"githubRepo":"",
		"githubBranch":"",
		"githubCsvPath":"",
		"githubProductsPath":""
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("replace = %d %s", rec.Code, rec.Body)
	}
	replaced, _, err := loadSettings(filepath.Join(dir, "export-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if replaced.User != "" || replaced.Password != "" || replaced.GitHubToken != "ghp_new_token" {
		t.Fatalf("windows login or token = %+v", replaced)
	}
	if replaced.GitHubOwner != "AhmedAl-naggar" || replaced.QueryFile != "custom.sql" {
		t.Fatalf("defaults or query file = %+v", replaced)
	}

	rec = localJSON(t, app, http.MethodPut, "/api/settings", `{
		"server":".\\\\SQLEXPRESS",
		"database":"InstaData",
		"outputFile":"lanzy-products-IMPORT-READY.csv",
		"queryFile":"export-query.sql",
		"user":"",
		"password":"",
		"windowsLogin":true,
		"clearPassword":false,
		"searchOtherServers":false,
		"githubToken":"",
		"clearToken":true,
		"githubOwner":"AhmedAl-naggar",
		"githubRepo":"LanzyMartOnlineShop",
		"githubBranch":"main",
		"githubCsvPath":"lanzy-products-IMPORT-READY.csv",
		"githubProductsPath":"public/products.json"
	}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("normalize = %d %s", rec.Code, rec.Body)
	}
	normalized, _, err := loadSettings(filepath.Join(dir, "export-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if normalized.Server != `.\SQLEXPRESS` {
		t.Fatalf("server = %q", normalized.Server)
	}
}

func TestUIQueryRoundTrip(t *testing.T) {
	dir := t.TempDir()
	app := newUIApp(dir)
	rec := localJSON(t, app, http.MethodPut, "/api/query", `{"text":"SELECT N'1' AS Barcode\r\nGO\r\n"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("put = %d %s", rec.Code, rec.Body)
	}
	rec = localJSON(t, app, http.MethodGet, "/api/query", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get = %d %s", rec.Code, rec.Body)
	}
	var payload struct {
		Text    string   `json:"text"`
		Columns []string `json:"columns"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload.Text, "SELECT N'1' AS Barcode") || len(payload.Columns) != len(csvHeaders) {
		t.Fatalf("%+v", payload)
	}
	if _, err := os.Stat(filepath.Join(dir, ".lanzy-query-temp")); err == nil {
		t.Fatal("query temp file left behind")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".lanzy-query-*.sql"))
	if len(matches) != 0 {
		t.Fatalf("temp query left behind: %v", matches)
	}
}

func TestUIExportPublishesOnlyWhenAsked(t *testing.T) {
	dir := t.TempDir()
	app := newUIApp(dir)
	started := make(chan publishMode, 1)
	release := make(chan struct{})
	app.export = func(gotDir string, mode publishMode, logf func(string)) (string, error) {
		if gotDir != dir {
			t.Errorf("dir = %s", gotDir)
		}
		logf("Connecting to test")
		started <- mode
		<-release
		return "Exported 3 products", nil
	}

	rec := localJSON(t, app, http.MethodPost, "/api/export", `{"publish":false}`)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start = %d %s", rec.Code, rec.Body)
	}
	select {
	case mode := <-started:
		if mode != publishSkip {
			t.Fatalf("mode = %d", mode)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("export did not start")
	}

	rec = localJSON(t, app, http.MethodGet, "/api/export", "")
	var status struct {
		Running bool     `json:"running"`
		Lines   []string `json:"lines"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Running || len(status.Lines) != 1 || status.Lines[0] != "Connecting to test" {
		t.Fatalf("status = %+v", status)
	}

	again := localJSON(t, app, http.MethodPost, "/api/export", `{"publish":true}`)
	if again.Code != http.StatusConflict {
		t.Fatalf("second = %d %s", again.Code, again.Body)
	}
	close(release)

	deadline := time.Now().Add(2 * time.Second)
	var finished struct {
		Running bool   `json:"running"`
		Done    bool   `json:"done"`
		Failed  bool   `json:"failed"`
		Message string `json:"message"`
	}
	for time.Now().Before(deadline) {
		rec = localJSON(t, app, http.MethodGet, "/api/export", "")
		if err := json.Unmarshal(rec.Body.Bytes(), &finished); err != nil {
			t.Fatal(err)
		}
		if finished.Done {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !finished.Done || finished.Failed || finished.Running || finished.Message != "Exported 3 products" {
		t.Fatalf("finished = %+v", finished)
	}
}
