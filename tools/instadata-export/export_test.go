package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFormatCellKeepsBarcodeText(t *testing.T) {
	got := formatCell([]byte("6224011823340"))
	if got != "6224011823340" {
		t.Fatalf("barcode = %q", got)
	}
	if formatCell(nil) != "" {
		t.Fatal("nil should be empty")
	}
	if formatCell("سنيكرز") != "سنيكرز" {
		t.Fatal("arabic name was changed")
	}
}

func TestWriteCSVQuotesAndBOM(t *testing.T) {
	rows := [][]string{{
		"6224011823340",
		"6224011823340",
		`سنيكرز, "350" جرام`,
		"",
		"",
		"",
		"8.0000",
		"11.0000",
		"0.0000",
		"",
		"0",
		"0",
		"0.0000",
		"false",
		"false",
		"false",
		"",
		"0",
		"true",
	}}
	var buf bytes.Buffer
	if err := writeCSV(&buf, rows); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	if !bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("missing UTF-8 BOM")
	}
	reader := csv.NewReader(bytes.NewReader(raw[3:]))
	reader.FieldsPerRecord = len(csvHeaders)
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %d", len(records))
	}
	for i, header := range csvHeaders {
		if records[0][i] != header {
			t.Fatalf("header[%d] = %q", i, records[0][i])
		}
	}
	if records[1][0] != "6224011823340" {
		t.Fatalf("barcode = %q", records[1][0])
	}
	if records[1][2] != `سنيكرز, "350" جرام` {
		t.Fatalf("name = %q", records[1][2])
	}
	if records[1][7] != "11.0000" {
		t.Fatalf("price = %q", records[1][7])
	}
	if !strings.Contains(buf.String(), "\r\n") {
		t.Fatal("expected CRLF line endings")
	}
}

func TestStampedOutputPath(t *testing.T) {
	when := time.Date(2026, 12, 13, 20, 53, 12, 0, time.Local)
	got := stampedOutputPath(`lanzy-products-IMPORT-READY.csv`, when)
	if got != `lanzy-products-IMPORT-READY-2026-12-13_205312.csv` {
		t.Fatalf("name = %s", got)
	}
	withDir := stampedOutputPath(filepath.Join("C:", "exports", "lanzy-products-IMPORT-READY.csv"), when)
	if filepath.Base(withDir) != `lanzy-products-IMPORT-READY-2026-12-13_205312.csv` {
		t.Fatalf("base = %s", withDir)
	}
	if !strings.Contains(withDir, filepath.Join("C:", "exports")) {
		t.Fatalf("dir dropped: %s", withDir)
	}
}

func TestWriteProductsCSVReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lanzy-products-IMPORT-READY.csv")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows := [][]string{{"6224011823340", "6224011823340", "اسم"}}
	if err := writeProductsCSV(path, rows); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("old")) {
		t.Fatal("old file contents were kept")
	}
	if !bytes.Contains(data, []byte("6224011823340")) {
		t.Fatal("barcode missing from written file")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".lanzy-export-*.csv"))
	if len(matches) != 0 {
		t.Fatalf("temp file left behind: %v", matches)
	}
	if _, err := os.Stat(path + ".bak"); !os.IsNotExist(err) {
		t.Fatal("backup file was left behind")
	}
}

func TestCandidateServers(t *testing.T) {
	pinned := defaultSettings()
	pinned.Server = `.\SPAXET`
	pinned.SearchOtherServers = false
	got := candidateServers(pinned)
	if len(got) != 1 || got[0] != `.\SPAXET` {
		t.Fatalf("pinned = %#v", got)
	}

	weird := defaultSettings()
	weird.Server = `\\SQLEXPRESS`
	weird.SearchOtherServers = false
	got = candidateServers(weird)
	if len(got) != 1 || got[0] != `.\SQLEXPRESS` {
		t.Fatalf("normalized = %#v", got)
	}

	search := defaultSettings()
	got = candidateServers(search)
	if got[0] != `(localdb)\MSSQLLocalDB` {
		t.Fatalf("first = %s", got[0])
	}
	if len(got) < 2 {
		t.Fatal("expected fallbacks")
	}
	seen := map[string]int{}
	for _, server := range got {
		seen[strings.ToLower(server)]++
	}
	if seen[`(localdb)\mssqllocaldb`] != 1 {
		t.Fatalf("localdb duplicated: %#v", got)
	}
	if seen["localhost"] != 0 || seen["(local)"] != 0 {
		t.Fatalf("default TCP instance is still tried: %#v", got)
	}
}

func TestSQLClientUsesTheSSMSServerName(t *testing.T) {
	localdb := sqlClientSources(`(localdb)\MSSQLLocalDB`)
	if len(localdb) != 1 || localdb[0] != `(localdb)\MSSQLLocalDB` {
		t.Fatalf("localdb = %#v", localdb)
	}
	express := sqlClientSources(`.\SQLEXPRESS`)
	if len(express) != 1 || express[0] != `.\SQLEXPRESS` {
		t.Fatalf("express = %#v", express)
	}
	if strings.Contains(express[0], "lpc:") || strings.Contains(express[0], `pipe`) {
		t.Fatalf("protocol prefix was added: %#v", express)
	}
}

func TestSQLClientScriptUsesPropertySetters(t *testing.T) {
	script, err := os.ReadFile("sqlclient_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(script)
	if strings.Contains(text, "$builder.DataSource") || strings.Contains(text, "$builder.ConnectionString") || strings.Contains(text, "Trust Server Certificate") {
		t.Fatal("the .NET Framework SQL client rejects those connection keywords")
	}
	if strings.Contains(text, "New-Object System.Web.Script.Serialization.JavaScriptSerializer") || strings.Contains(text, "New-Object 'System.Collections.Generic.Dictionary[string,object]'") {
		t.Fatal("PowerShell wraps those values and the serializer reports a circular reference")
	}
	for _, call := range []string{
		"$builder.set_DataSource(",
		"$builder.set_InitialCatalog(",
		"$builder.set_IntegratedSecurity(",
		"set_TrustServerCertificate",
		"$builder.ToString()",
		"class LanzyExport",
		"[LanzyExport]::Run(",
	} {
		if !strings.Contains(text, call) {
			t.Fatalf("missing %s", call)
		}
	}
}

func TestServerFailureDoesNotRepeatTheName(t *testing.T) {
	once := serverFailure(`(localdb)\MSSQLLocalDB`, errors.New("login failed"))
	if once != `(localdb)\MSSQLLocalDB: login failed` {
		t.Fatalf("once = %q", once)
	}
	already := serverFailure(`(localdb)\MSSQLLocalDB`, errors.New("(localdb)\\MSSQLLocalDB: login failed"))
	if already != `(localdb)\MSSQLLocalDB: login failed` {
		t.Fatalf("already = %q", already)
	}
}

func TestParseProductPayload(t *testing.T) {
	columns, _ := json.Marshal(csvHeaders)
	body := []byte(`{"columns":` + string(columns) + `,"rows":[["6224011823340","6224011823340","سنيكرز"]]}`)
	rows, err := parseProductPayload(body)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0][0] != "6224011823340" || rows[0][2] != "سنيكرز" {
		t.Fatalf("%#v", rows)
	}
	if _, err := parseProductPayload([]byte(`{"columns":["Barcode"],"rows":[]}`)); err == nil {
		t.Fatal("expected a column error")
	}
}

func TestLocalDBInstanceAndPipe(t *testing.T) {
	name, ok := localDBInstanceName(`(localdb)\MSSQLLocalDB`)
	if !ok || name != "MSSQLLocalDB" {
		t.Fatalf("name=%q ok=%v", name, ok)
	}
	if _, ok := localDBInstanceName(`.\SPAXET`); ok {
		t.Fatal("SPAXET is not LocalDB")
	}
	text := "State: Running\r\nInstance pipe name: np:\\\\.\\pipe\\LOCALDB#ABC\\tsql\\query\r\n"
	pipe := parseInstancePipe(text)
	if pipe != `\\.\pipe\LOCALDB#ABC\tsql\query` {
		t.Fatalf("pipe = %q", pipe)
	}
	translated := "الحالة: Running\r\nاسم الأنبوب: np:\\\\.\\pipe\\LOCALDB#XYZ\\tsql\\query\r\n"
	pipe = parseInstancePipe(translated)
	if pipe != `\\.\pipe\LOCALDB#XYZ\tsql\query` {
		t.Fatalf("translated pipe = %q", pipe)
	}
}

func TestLoadSettingsStripsBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "export-settings.json")
	body := append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"server":".\\SPAXET","database":"InstaData","outputFile":"out.csv","user":"","password":"","searchOtherServers":false}`)...)
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	settings, existed, err := loadSettings(path)
	if err != nil || !existed {
		t.Fatalf("existed=%v err=%v", existed, err)
	}
	if settings.Server != `.\SPAXET` || settings.OutputFile != "out.csv" || settings.SearchOtherServers {
		t.Fatalf("%+v", settings)
	}
}

func TestConnectionStringUsesWindowsAuth(t *testing.T) {
	cs := connectionString(`.\SPAXET`, "InstaData", "", "", "lpc")
	if strings.Contains(strings.ToLower(cs), "user id=") {
		t.Fatalf("blank user should use Windows auth: %s", cs)
	}
	if !strings.Contains(cs, "encrypt=disable") || !strings.Contains(cs, "protocol=lpc") {
		t.Fatalf("connection string = %s", cs)
	}
	withUser := connectionString("localhost", "InstaData", "sa", "secret", "tcp")
	if !strings.Contains(withUser, "user id=sa;password=secret") {
		t.Fatalf("sql auth = %s", withUser)
	}
}

func TestDialStringsPreferLocalTransports(t *testing.T) {
	pipe := `\\.\pipe\LOCALDB#ABC\tsql\query`
	got := dialStrings(pipe, "InstaData", "", "")
	if len(got) != 1 || !strings.Contains(got[0], `server=np:`+pipe) {
		t.Fatalf("localdb = %#v", got)
	}
	if strings.Contains(got[0], "protocol=") {
		t.Fatalf("np: prefix already selects the pipe: %s", got[0])
	}

	if got := normalizeServer(`\\SQLEXPRESS`); got != `.\SQLEXPRESS` {
		t.Fatalf("double slash = %q", got)
	}
	if got := normalizeServer(`.\SQLEXPRESS`); got != `.\SQLEXPRESS` {
		t.Fatalf("already normal = %q", got)
	}
	if got := normalizeServer(`.\\SQLEXPRESS`); got != `.\SQLEXPRESS` {
		t.Fatalf("dot and extra slash = %q", got)
	}
	if got := normalizeServer(`\SQLEXPRESS`); got != `.\SQLEXPRESS` {
		t.Fatalf("leading slash = %q", got)
	}
	if got := normalizeServer(`(localdb)\MSSQLLocalDB`); got != `(localdb)\MSSQLLocalDB` {
		t.Fatalf("localdb = %q", got)
	}
	if got := normalizeServer(`(localdb)\\MSSQLLocalDB`); got != `(localdb)\MSSQLLocalDB` {
		t.Fatalf("localdb extra slash = %q", got)
	}
	if got := normalizeServer(`localhost\\SQLEXPRESS`); got != `localhost\SQLEXPRESS` {
		t.Fatalf("host extra slash = %q", got)
	}
	if got := normalizeServer(pipe); got != pipe {
		t.Fatalf("pipe changed: %q", got)
	}
	express := dialStrings(`\\SQLEXPRESS`, "InstaData", "", "")
	if len(express) != 3 {
		t.Fatalf("express attempts = %#v", express)
	}
	if !strings.Contains(express[0], `np:\\.\pipe\SQLLocal\MSSQL$SQLEXPRESS`) {
		t.Fatalf("shared memory = %s", express[0])
	}
	if !strings.Contains(express[1], `np:\\.\pipe\MSSQL$SQLEXPRESS\sql\query`) {
		t.Fatalf("named pipe = %s", express[1])
	}
	if !strings.Contains(express[2], "protocol=tcp") {
		t.Fatalf("tcp = %s", express[2])
	}
	for _, attempt := range express {
		if strings.Contains(attempt, `protocol=lpc`) || strings.Contains(attempt, `SQLLocal\SQLEXPRESS;`) {
			t.Fatalf("express used the timing-out pipe: %s", attempt)
		}
	}
	local := dialStrings(`(local)\SQLEXPRESS`, "InstaData", "", "")
	if !strings.Contains(local[0], `MSSQL$SQLEXPRESS`) {
		t.Fatalf("(local) = %#v", local)
	}

	servers := dialStrings(`.\SPAXET`, "InstaData", "", "")
	if len(servers) != 3 || !strings.Contains(servers[0], `MSSQL$SPAXET`) || !strings.Contains(servers[2], "protocol=tcp") {
		t.Fatalf("attempts = %#v", servers)
	}
}

func TestAgreedQueryIsEmbedded(t *testing.T) {
	sqlText := productQuery()
	for _, needle := range []string{
		"AS Barcode",
		"AS SalePrice",
		"AS NameAr",
		"u.defult_sale = 1",
		"ORDER BY ISNULL(u2.price1, 0) DESC, u2.id DESC",
		"ISNULL(a2.item_ar, N'') <> N''",
		"NULLIF(LTRIM(RTRIM(u.barcode)), N'') IS NOT NULL",
	} {
		if !strings.Contains(sqlText, needle) {
			t.Fatalf("query missing %s", needle)
		}
	}
	for _, header := range csvHeaders {
		if !strings.Contains(productSelect, "AS "+header) {
			t.Fatalf("query missing column alias %s", header)
		}
	}
	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "instadata-export", "Export-LanzyMartOnlineShop-From-InstaData-NoInv.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(normalizeSQL(string(script)), normalizeSQL(productSelect)) {
		t.Fatal("embedded query drifted from the NoInv export script")
	}
}

func TestLoadSettingsMissingFile(t *testing.T) {
	settings, existed, err := loadSettings(filepath.Join(t.TempDir(), "export-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if existed {
		t.Fatal("expected missing file")
	}
	if settings.Database != "InstaData" || settings.OutputFile != "lanzy-products-IMPORT-READY.csv" || settings.QueryFile != "export-query.sql" {
		t.Fatalf("%+v", settings)
	}
}

func TestPrepareQueryStripsUseAndGo(t *testing.T) {
	raw := "USE [InstaData];\r\nGO\r\nSELECT 1 AS Barcode\r\nGO\r\n"
	got, err := prepareQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToUpper(got), "USE ") || strings.Contains(strings.ToUpper(got), "\nGO") {
		t.Fatalf("batch commands kept: %s", got)
	}
	if !strings.Contains(got, "SET NOCOUNT ON") || !strings.Contains(got, "SELECT 1 AS Barcode") {
		t.Fatalf("query = %s", got)
	}
	if _, err := prepareQuery("USE [InstaData];\nGO\n"); err == nil {
		t.Fatal("empty script should fail")
	}
}

func TestLoadQueryUsesEditedFile(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	query, path, err := loadQuery(dir, settings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "AS Barcode") {
		t.Fatal("default query was not loaded")
	}
	custom := "SELECT N'1' AS Barcode\n"
	if err := os.WriteFile(path, []byte("\uFEFF"+custom), 0o644); err != nil {
		t.Fatal(err)
	}
	query, _, err = loadQuery(dir, settings)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "SELECT N'1' AS Barcode") {
		t.Fatalf("edited query ignored: %s", query)
	}
}

func TestProductsJSONMatchesShopShape(t *testing.T) {
	row := make([]string, len(csvHeaders))
	row[0] = "6224011823340"
	row[1] = "6224011823340"
	row[2] = "سنيكرز"
	row[6] = "8.0000"
	row[7] = "11.0000"
	body, err := productsJSON([][]string{row})
	if err != nil {
		t.Fatal(err)
	}
	var products []catalogProduct
	if err := json.Unmarshal(body, &products); err != nil {
		t.Fatal(err)
	}
	if len(products) != 1 || products[0].ID != "6224011823340" || products[0].SalePrice != 11 || products[0].NameAr != "سنيكرز" {
		t.Fatalf("%+v", products)
	}
	if products[0].IsActive != true {
		t.Fatal("missing active flag")
	}
}

func TestPublishCatalogSendsCsvAndProducts(t *testing.T) {
	var puts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("auth = %s", r.Header.Get("Authorization"))
		}
		if r.Method == http.MethodGet {
			fmt.Fprintf(w, `{"sha":"abc123"}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		puts = append(puts, r.URL.Path+" "+string(body))
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"content":{"sha":"def"}}`)
	}))
	defer server.Close()

	row := make([]string, len(csvHeaders))
	row[0], row[1], row[2], row[7] = "6224011823340", "6224011823340", "اسم", "11"
	settings := defaultSettings()
	settings.GitHubToken = "test-token"
	pub := publisherFrom(settings)
	pub.base = server.URL
	pub.client = server.Client()
	csvBody, err := catalogCSV([][]string{row})
	if err != nil {
		t.Fatal(err)
	}
	jsonBody, err := productsJSON([][]string{row})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := pub.putFile(ctx, settings.GitHubCsvPath, csvBody, "catalog"); err != nil {
		t.Fatal(err)
	}
	if err := pub.putFile(ctx, settings.GitHubProductsPath, jsonBody, "products"); err != nil {
		t.Fatal(err)
	}
	if len(puts) != 2 {
		t.Fatalf("puts = %d", len(puts))
	}
	if !strings.Contains(puts[0], "/contents/lanzy-products-IMPORT-READY.csv") || !strings.Contains(puts[0], `"sha":"abc123"`) {
		t.Fatalf("csv put = %s", puts[0])
	}
	if !strings.Contains(puts[1], "/contents/public/products.json") || !strings.Contains(puts[1], `"sha":"abc123"`) {
		t.Fatalf("json put = %s", puts[1])
	}
	var sent struct {
		Content string `json:"content"`
	}
	start := strings.Index(puts[1], "{")
	if err := json.Unmarshal([]byte(puts[1][start:]), &sent); err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(sent.Content)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(decoded, []byte("6224011823340")) {
		t.Fatalf("products = %s", decoded)
	}
}

func TestCheckExportColumns(t *testing.T) {
	if err := checkExportColumns(append([]string(nil), csvHeaders...)); err != nil {
		t.Fatal(err)
	}
	wrong := append([]string(nil), csvHeaders...)
	wrong[0] = "Code"
	if err := checkExportColumns(wrong); err == nil {
		t.Fatal("expected a column name error")
	}
}

func normalizeSQL(value string) string {
	fields := strings.Fields(value)
	return strings.Join(fields, " ")
}
