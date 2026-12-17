package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
)

type Settings struct {
	Server             string `json:"server"`
	Database           string `json:"database"`
	OutputFile         string `json:"outputFile"`
	QueryFile          string `json:"queryFile"`
	User               string `json:"user"`
	Password           string `json:"password"`
	SearchOtherServers bool   `json:"searchOtherServers"`
	GitHubToken        string `json:"githubToken"`
	GitHubOwner        string `json:"githubOwner"`
	GitHubRepo         string `json:"githubRepo"`
	GitHubBranch       string `json:"githubBranch"`
	GitHubCsvPath      string `json:"githubCsvPath"`
	GitHubProductsPath string `json:"githubProductsPath"`
}

func defaultSettings() Settings {
	return Settings{
		Server:             `(localdb)\MSSQLLocalDB`,
		Database:           "InstaData",
		OutputFile:         "lanzy-products-IMPORT-READY.csv",
		QueryFile:          "export-query.sql",
		SearchOtherServers: true,
		GitHubOwner:        "AhmedAl-naggar",
		GitHubRepo:         "LanzyMartOnlineShop",
		GitHubBranch:       "main",
		GitHubCsvPath:      "lanzy-products-IMPORT-READY.csv",
		GitHubProductsPath: "public/products.json",
	}
}

// fallbackServers are tried only when searchOtherServers is on and the
// configured server cannot be read. (localdb) is the instance used in SSMS
// on the store PC; SPAXET is the usual Insta Soft instance name.
var fallbackServers = []string{
	`(localdb)\MSSQLLocalDB`,
	`.\SPAXET`,
	`localhost\SPAXET`,
	`.\SQLEXPRESS`,
	`localhost\SQLEXPRESS`,
	`(local)`,
	`localhost`,
}

func loadSettings(path string) (Settings, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultSettings(), false, nil
		}
		return Settings{}, false, err
	}
	settings := defaultSettings()
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if err := json.Unmarshal(data, &settings); err != nil {
		return Settings{}, true, err
	}
	if strings.TrimSpace(settings.Server) == "" {
		settings.Server = defaultSettings().Server
	}
	if strings.TrimSpace(settings.Database) == "" {
		settings.Database = "InstaData"
	}
	if strings.TrimSpace(settings.OutputFile) == "" {
		settings.OutputFile = defaultSettings().OutputFile
	}
	if strings.TrimSpace(settings.QueryFile) == "" {
		settings.QueryFile = defaultSettings().QueryFile
	}
	defaults := defaultSettings()
	if strings.TrimSpace(settings.GitHubOwner) == "" {
		settings.GitHubOwner = defaults.GitHubOwner
	}
	if strings.TrimSpace(settings.GitHubRepo) == "" {
		settings.GitHubRepo = defaults.GitHubRepo
	}
	if strings.TrimSpace(settings.GitHubBranch) == "" {
		settings.GitHubBranch = defaults.GitHubBranch
	}
	if strings.TrimSpace(settings.GitHubCsvPath) == "" {
		settings.GitHubCsvPath = defaults.GitHubCsvPath
	}
	if strings.TrimSpace(settings.GitHubProductsPath) == "" {
		settings.GitHubProductsPath = defaults.GitHubProductsPath
	}
	return settings, true, nil
}

func saveSettings(path string, settings Settings) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func candidateServers(settings Settings) []string {
	var out []string
	add := func(server string) {
		server = strings.TrimSpace(server)
		if server == "" {
			return
		}
		for _, existing := range out {
			if strings.EqualFold(existing, server) {
				return
			}
		}
		out = append(out, server)
	}
	add(settings.Server)
	if settings.SearchOtherServers {
		for _, server := range fallbackServers {
			add(server)
		}
	}
	return out
}
