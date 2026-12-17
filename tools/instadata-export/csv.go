package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// csvHeaders is the column order Admin → Import CSV expects.
var csvHeaders = []string{
	"Barcode",
	"Sku",
	"NameAr",
	"NameEn",
	"CategoryName",
	"SupplierName",
	"PurchasePrice",
	"SalePrice",
	"WholesalePrice",
	"UnitsPerPacket",
	"TaxPercent",
	"InitialQuantity",
	"ReorderLevel",
	"IsWeighted",
	"IsFavorite",
	"TrackExpiry",
	"ExpiryDate",
	"ExpiryWarningDays",
	"IsActive",
}

func formatCell(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []byte:
		return string(t)
	case time.Time:
		if t.IsZero() {
			return ""
		}
		return t.Format("2006-01-02")
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprint(t)
	}
}

func writeCSV(w io.Writer, rows [][]string) error {
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.UseCRLF = true
	if err := cw.Write(csvHeaders); err != nil {
		return err
	}
	for _, row := range rows {
		record := make([]string, len(csvHeaders))
		for i := range record {
			if i < len(row) {
				record[i] = row[i]
			}
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// stampedOutputPath adds the export time to the file name.
// lanzy-products-IMPORT-READY.csv at 13 Dec 2026 20:53:12
// becomes lanzy-products-IMPORT-READY-2026-12-13_205312.csv.
func stampedOutputPath(path string, when time.Time) string {
	dir := filepath.Dir(path)
	name := filepath.Base(path)
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if ext == "" {
		ext = ".csv"
	}
	stamped := base + "-" + when.Format("2006-01-02_150405") + ext
	if dir == "" || dir == "." {
		return stamped
	}
	return filepath.Join(dir, stamped)
}

func writeProductsCSV(path string, rows [][]string) error {
	dir := filepath.Dir(path)
	if dir == "" {
		dir = "."
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".lanzy-export-*.csv")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	success := false
	defer func() {
		if !success {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()
	if err := writeCSV(tmp, rows); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := replaceFile(tmpName, path); err != nil {
		return err
	}
	success = true
	return nil
}

// replaceFile puts tmpName at path. The previous file is moved aside first
// and restored if the new name cannot be taken, so a failed replace does not
// delete the last good CSV. Windows cannot rename onto an existing file.
func replaceFile(tmpName, path string) error {
	backup := path + ".bak"
	_ = os.Remove(backup)
	hadOriginal := true
	if err := os.Rename(path, backup); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		hadOriginal = false
	}
	if err := os.Rename(tmpName, path); err != nil {
		if hadOriginal {
			_ = os.Rename(backup, path)
		}
		return err
	}
	if hadOriginal {
		_ = os.Remove(backup)
	}
	return nil
}
