# Export products from InstaData → LanzyMart Online Shop

## Export without SSMS

`LanzyMart-Export.exe` runs the query in `export-query.sql` and writes a CSV next to the program. The file name includes the export date and time, for example `lanzy-products-IMPORT-READY-2026-12-13_205312.csv`. SSMS is not required.

Edit `export-query.sql` to change what is exported. Keep the same column names (`Barcode`, `Sku`, `NameAr`, and the rest of the shop import columns). `USE` and `GO` lines are ignored. Set `"queryFile"` in `export-settings.json` if the script has another name.

1. Copy `LanzyMart-Export.exe` and `export-settings.json` onto the store PC (the same computer that has InstaData).
2. Double-click `LanzyMart-Export.exe`.
3. When the window says how many products were exported, import that CSV in the shop: **Admin → Import CSV → Publish**.

The program signs in with Windows login and tries `(localdb)\MSSQLLocalDB` first (the instance in SSMS), then `.\SPAXET` and `.\SQLEXPRESS` if that one cannot be opened. To force one server, edit `export-settings.json` and set `"searchOtherServers"` to `false`. Fill `"user"` and `"password"` only when the database does not accept Windows login.

## Update the online store without Admin

The phones load the catalog from GitHub Pages. A push of `lanzy-products-IMPORT-READY.csv` to `main` starts that rebuild. `prebuild` turns the CSV into `products.json`.

1. Create a fine-grained GitHub token with **Contents: Read and write** on this repository. This is the same token the Admin screen uses.
2. On the store PC only, paste it into `export-settings.json` as `"githubToken"`. Leave that copy on the store PC. Do not commit the token.
3. Double-click `LanzyMart-Export.exe`.

The dated CSV stays next to the program. The repository files `lanzy-products-IMPORT-READY.csv` and `public/products.json` are updated on `main`. When the Pages deploy finishes, the shop shows the new products. Admin → Import CSV is not required.

If Windows SmartScreen appears, choose **More info → Run anyway**. The program is not code-signed.

Rebuild from `tools/instadata-export` with:

```
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o ../../scripts/instadata-export/LanzyMart-Export.exe .
```

## Files

| File | When to use |
| --- | --- |
| `LanzyMart-Export.exe` | Double-click export to the shop CSV |
| `export-query.sql` | The SQL statement the program runs. Edit this to change the export |
| `export-settings.json` | SQL Server instance, database, query file, and output file name |
| `Export-LanzyMartOnlineShop-From-InstaData.sql` | Same export in SSMS when `inv.Item` exists (weighted items) |
| `Export-LanzyMartOnlineShop-From-InstaData-NoInv.sql` | Same export in SSMS if `inv.Item` is missing |

Both queries return the exact columns expected by `lanzy-products-IMPORT-READY.csv`.

When the same barcode has more than one default-sale unit in InstaData, the export keeps the row with the **highest `price1` (SalePrice)** among units that still have a non-empty Arabic name. Equal prices keep the newest unit.

## Quick steps (SSMS)

1. Open the `.sql` file in SQL Server Management Studio.
2. Connect to the store instance (often `.\SPAXET` or `.\SQLEXPRESS`).
3. Set `USE [InstaData];` (or `InstaData_Legacy`).
4. Run the script.
5. Export results to **CSV UTF-8** (Arabic names break if saved as ANSI).
6. In the online shop **Admin → Import CSV**, then **Publish CSV to GitHub** to update all devices.

## Tip for Excel / Arabic

If you paste into Excel first, use **Save As → CSV UTF-8 (Comma delimited) (*.csv)** before importing into Admin.

Do **not** open a UTF-8 CSV in Excel and save it again as “CSV” — on Arabic Windows that often rewrites names as garbled text (`ط§ظ„…`). Prefer:

1. SSMS → **Results to File** as UTF-8, or
2. Excel → **Data → From Text/CSV** → File Origin **65001: Unicode (UTF-8)** → then **Save As → CSV UTF-8**.

The online shop Admin import also auto-repairs common Arabic encoding mistakes.
