package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var uiPage []byte

const (
	uiPortFirst = 48721
	uiPortLast  = 48730
)

type exportFunc func(dir string, mode publishMode, logf func(string)) (string, error)

type uiApp struct {
	dir    string
	export exportFunc
	srv    *http.Server

	mu      sync.Mutex
	running bool
	done    bool
	failed  bool
	lines   []string
	message string
}

type settingsForm struct {
	Server             string `json:"server"`
	Database           string `json:"database"`
	OutputFile         string `json:"outputFile"`
	QueryFile          string `json:"queryFile"`
	User               string `json:"user"`
	Password           string `json:"password"`
	WindowsLogin       bool   `json:"windowsLogin"`
	ClearPassword      bool   `json:"clearPassword"`
	SearchOtherServers bool   `json:"searchOtherServers"`
	GitHubToken        string `json:"githubToken"`
	ClearToken         bool   `json:"clearToken"`
	GitHubOwner        string `json:"githubOwner"`
	GitHubRepo         string `json:"githubRepo"`
	GitHubBranch       string `json:"githubBranch"`
	GitHubCsvPath      string `json:"githubCsvPath"`
	GitHubProductsPath string `json:"githubProductsPath"`
}

type settingsView struct {
	Server             string `json:"server"`
	Database           string `json:"database"`
	OutputFile         string `json:"outputFile"`
	QueryFile          string `json:"queryFile"`
	User               string `json:"user"`
	WindowsLogin       bool   `json:"windowsLogin"`
	PasswordSet        bool   `json:"passwordSet"`
	SearchOtherServers bool   `json:"searchOtherServers"`
	GitHubTokenSet     bool   `json:"githubTokenSet"`
	GitHubOwner        string `json:"githubOwner"`
	GitHubRepo         string `json:"githubRepo"`
	GitHubBranch       string `json:"githubBranch"`
	GitHubCsvPath      string `json:"githubCsvPath"`
	GitHubProductsPath string `json:"githubProductsPath"`
}

func newUIApp(dir string) *uiApp {
	return &uiApp{dir: dir, export: exportCatalog}
}

func serveUI(dir string) int {
	if page := runningUIURL(dir); page != "" {
		if err := openBrowser(page); err != nil {
			fail(fmt.Sprintf("The export window is already open.\n\n%s", page))
			return 1
		}
		return 0
	}

	ln, port, err := listenUI()
	if err != nil {
		fail(fmt.Sprintf("Could not open the export window.\n\n%v", err))
		return 1
	}

	app := newUIApp(dir)
	srv := &http.Server{
		Handler:           app.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	app.srv = srv
	if err := os.WriteFile(uiPortPath(dir), []byte(strconv.Itoa(port)), 0o644); err != nil {
		_ = ln.Close()
		fail(fmt.Sprintf("Could not open the export window.\n\n%v", err))
		return 1
	}
	defer os.Remove(uiPortPath(dir))

	page := fmt.Sprintf("http://127.0.0.1:%d/", port)
	go func() {
		time.Sleep(150 * time.Millisecond)
		if err := openBrowser(page); err != nil {
			notify("LanzyMart export", "Open this address in your browser:\n\n"+page, false)
		}
	}()

	err = srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		return 0
	}
	if err != nil {
		fail(err.Error())
		return 1
	}
	return 0
}

func (a *uiApp) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/api/health", a.handleHealth)
	mux.HandleFunc("/api/settings", a.handleSettings)
	mux.HandleFunc("/api/query", a.handleQuery)
	mux.HandleFunc("/api/export", a.handleExport)
	mux.HandleFunc("/api/quit", a.handleQuit)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'")
		if !loopbackRequest(r) || !allowedOrigin(r) {
			writeError(w, http.StatusForbidden, "This export window is only available on this computer.")
			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			if r.Header.Get("X-Lanzy-Export") != "1" {
				writeError(w, http.StatusForbidden, "This export window is only available on this computer.")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *uiApp) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Use GET.")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(uiPage)
}

func (a *uiApp) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Use GET.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *uiApp) handleSettings(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(a.dir, "export-settings.json")
	switch r.Method {
	case http.MethodGet:
		settings, _, err := loadSettings(path)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, viewSettings(settings))
	case http.MethodPut:
		var form settingsForm
		if err := decodeJSON(w, r, &form); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		current, _, err := loadSettings(path)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		next, err := applySettingsForm(current, form)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := saveSettings(path, next); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, viewSettings(next))
	default:
		writeError(w, http.StatusMethodNotAllowed, "Use GET or PUT.")
	}
}

func (a *uiApp) handleQuery(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(a.dir, "export-settings.json")
	settings, _, err := loadSettings(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	switch r.Method {
	case http.MethodGet:
		text, queryPath, err := readQuerySource(a.dir, settings)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"path":    queryPath,
			"text":    text,
			"columns": csvHeaders,
		})
	case http.MethodPut:
		var body struct {
			Text string `json:"text"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		queryPath, err := writeQuerySource(a.dir, settings, body.Text)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"path": queryPath})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Use GET or PUT.")
	}
}

func (a *uiApp) handleExport(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.snapshot())
	case http.MethodPost:
		var body struct {
			Publish bool `json:"publish"`
		}
		if err := decodeJSON(w, r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if !a.startExport(body.Publish) {
			writeError(w, http.StatusConflict, "An export is already running.")
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "Use GET or POST.")
	}
}

func (a *uiApp) handleQuit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Use POST.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closing": true})
	if a.srv == nil {
		return
	}
	go func() {
		time.Sleep(150 * time.Millisecond)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = a.srv.Shutdown(ctx)
	}()
}

func (a *uiApp) startExport(publish bool) bool {
	a.mu.Lock()
	if a.running {
		a.mu.Unlock()
		return false
	}
	a.running = true
	a.done = false
	a.failed = false
	a.lines = nil
	a.message = ""
	a.mu.Unlock()

	mode := publishWhenToken
	if !publish {
		mode = publishSkip
	}
	go func() {
		message, err := a.export(a.dir, mode, a.appendLog)
		a.mu.Lock()
		a.running = false
		a.done = true
		if err != nil {
			a.failed = true
			a.message = err.Error()
		} else {
			a.message = message
		}
		a.mu.Unlock()
	}()
	return true
}

func (a *uiApp) appendLog(line string) {
	if len(line) > 2000 {
		line = line[:2000] + "…"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.lines) >= 200 {
		a.lines = a.lines[1:]
	}
	a.lines = append(a.lines, line)
}

func (a *uiApp) snapshot() map[string]any {
	a.mu.Lock()
	defer a.mu.Unlock()
	lines := make([]string, len(a.lines))
	copy(lines, a.lines)
	return map[string]any{
		"running": a.running,
		"done":    a.done,
		"failed":  a.failed,
		"lines":   lines,
		"message": a.message,
	}
}

func applySettingsForm(current Settings, form settingsForm) (Settings, error) {
	next := current
	next.Server = strings.TrimSpace(form.Server)
	next.Database = strings.TrimSpace(form.Database)
	next.OutputFile = strings.TrimSpace(form.OutputFile)
	next.QueryFile = strings.TrimSpace(form.QueryFile)
	if next.Server == "" || next.Database == "" || next.OutputFile == "" || next.QueryFile == "" {
		return Settings{}, errors.New("server, database, output file, and query file are required")
	}
	next.SearchOtherServers = form.SearchOtherServers
	if form.WindowsLogin {
		next.User = ""
		next.Password = ""
	} else {
		next.User = strings.TrimSpace(form.User)
		if next.User == "" {
			return Settings{}, errors.New("enter a SQL user or choose Windows login")
		}
		if form.ClearPassword {
			next.Password = ""
		} else if form.Password != "" {
			next.Password = form.Password
		}
	}
	if form.ClearToken {
		next.GitHubToken = ""
	} else if strings.TrimSpace(form.GitHubToken) != "" {
		next.GitHubToken = strings.TrimSpace(form.GitHubToken)
	}
	defaults := defaultSettings()
	next.GitHubOwner = strings.TrimSpace(form.GitHubOwner)
	if next.GitHubOwner == "" {
		next.GitHubOwner = defaults.GitHubOwner
	}
	next.GitHubRepo = strings.TrimSpace(form.GitHubRepo)
	if next.GitHubRepo == "" {
		next.GitHubRepo = defaults.GitHubRepo
	}
	next.GitHubBranch = strings.TrimSpace(form.GitHubBranch)
	if next.GitHubBranch == "" {
		next.GitHubBranch = defaults.GitHubBranch
	}
	next.GitHubCsvPath = strings.TrimSpace(form.GitHubCsvPath)
	if next.GitHubCsvPath == "" {
		next.GitHubCsvPath = defaults.GitHubCsvPath
	}
	next.GitHubProductsPath = strings.TrimSpace(form.GitHubProductsPath)
	if next.GitHubProductsPath == "" {
		next.GitHubProductsPath = defaults.GitHubProductsPath
	}
	return next, nil
}

func viewSettings(settings Settings) settingsView {
	return settingsView{
		Server:             settings.Server,
		Database:           settings.Database,
		OutputFile:         settings.OutputFile,
		QueryFile:          settings.QueryFile,
		User:               settings.User,
		WindowsLogin:       strings.TrimSpace(settings.User) == "",
		PasswordSet:        settings.Password != "",
		SearchOtherServers: settings.SearchOtherServers,
		GitHubTokenSet:     strings.TrimSpace(settings.GitHubToken) != "",
		GitHubOwner:        settings.GitHubOwner,
		GitHubRepo:         settings.GitHubRepo,
		GitHubBranch:       settings.GitHubBranch,
		GitHubCsvPath:      settings.GitHubCsvPath,
		GitHubProductsPath: settings.GitHubProductsPath,
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dest any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		return errors.New("could not read the form")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func loopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return false
	}
	requestHost := r.Host
	if h, _, err := net.SplitHostPort(requestHost); err == nil {
		requestHost = h
	}
	requestHost = strings.Trim(requestHost, "[]")
	return requestHost == "127.0.0.1" || requestHost == "localhost" || requestHost == "::1"
}

func allowedOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	host := parsed.Hostname()
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func listenUI() (net.Listener, int, error) {
	var last error
	for port := uiPortFirst; port <= uiPortLast; port++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			return ln, port, nil
		}
		last = err
	}
	if last == nil {
		last = errors.New("no local port available")
	}
	return nil, 0, last
}

func uiPortPath(dir string) string {
	return filepath.Join(dir, "export-ui.port")
}

func runningUIURL(dir string) string {
	data, err := os.ReadFile(uiPortPath(dir))
	if err != nil {
		return ""
	}
	port := strings.TrimSpace(string(data))
	if port == "" {
		return ""
	}
	for _, c := range port {
		if c < '0' || c > '9' {
			return ""
		}
	}
	page := "http://127.0.0.1:" + port + "/"
	client := &http.Client{Timeout: 400 * time.Millisecond}
	resp, err := client.Get(page + "api/health")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	return page
}
