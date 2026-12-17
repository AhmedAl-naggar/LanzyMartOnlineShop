package main

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

type catalogProduct struct {
	ID             string  `json:"id"`
	Barcode        string  `json:"barcode"`
	Sku            string  `json:"sku"`
	NameAr         string  `json:"nameAr"`
	NameEn         string  `json:"nameEn"`
	Category       string  `json:"category"`
	SalePrice      float64 `json:"salePrice"`
	PurchasePrice  float64 `json:"purchasePrice"`
	WholesalePrice float64 `json:"wholesalePrice"`
	TaxPercent     float64 `json:"taxPercent"`
	IsWeighted     bool    `json:"isWeighted"`
	IsFavorite     bool    `json:"isFavorite"`
	IsActive       bool    `json:"isActive"`
}

func columnValue(row []string, name string) string {
	for i, header := range csvHeaders {
		if strings.EqualFold(header, name) && i < len(row) {
			return strings.TrimSpace(row[i])
		}
	}
	return ""
}

func parseAmount(value string) float64 {
	n, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || n != n { // NaN is not a price
		return 0
	}
	return n
}

// productsJSON is the catalog the online shop loads after GitHub Pages rebuilds.
func productsJSON(rows [][]string) ([]byte, error) {
	products := make([]catalogProduct, 0, len(rows))
	for i, row := range rows {
		barcode := columnValue(row, "Barcode")
		sku := columnValue(row, "Sku")
		id := barcode
		if id == "" {
			id = sku
		}
		if id == "" {
			id = "row-" + strconv.Itoa(i+1)
		}
		active := !strings.EqualFold(columnValue(row, "IsActive"), "false")
		products = append(products, catalogProduct{
			ID:             id,
			Barcode:        barcode,
			Sku:            sku,
			NameAr:         columnValue(row, "NameAr"),
			NameEn:         columnValue(row, "NameEn"),
			Category:       columnValue(row, "CategoryName"),
			SalePrice:      parseAmount(columnValue(row, "SalePrice")),
			PurchasePrice:  parseAmount(columnValue(row, "PurchasePrice")),
			WholesalePrice: parseAmount(columnValue(row, "WholesalePrice")),
			TaxPercent:     parseAmount(columnValue(row, "TaxPercent")),
			IsWeighted:     strings.EqualFold(columnValue(row, "IsWeighted"), "true"),
			IsFavorite:     strings.EqualFold(columnValue(row, "IsFavorite"), "true"),
			IsActive:       active,
		})
	}
	body, err := json.Marshal(products)
	if err != nil {
		return nil, err
	}
	return append(body, '\n'), nil
}

func catalogCSV(rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	if err := writeCSV(&buf, rows); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
