# Export products from InstaData → LanzyMart Online Shop

## Export without SSMS

`LanzyMart-Export.exe` opens a local page in the browser on the store PC. That page runs the query in `export-query.sql` and writes a CSV next to the program. The file name includes the export date and time, for example `lanzy-products-IMPORT-READY-2026-12-13_205312.csv`. SSMS is not required.

The page can edit the SQL, the server name, and the GitHub token. `USE` and `GO` lines are ignored. The query must keep the shop column names (`Barcode`, `Sku`, `NameAr`, and the rest).

1. Copy `LanzyMart-Export.exe`, `export-settings.json`, and `export-query.sql` onto the store PC (the same computer that has InstaData).
2. Double-click `LanzyMart-Export.exe`. The export page opens at `http://127.0.0.1:48721/` on that computer only.
3. Check the SQL Server name, then choose **Export now**. Leave **Update the online shop** off to save the CSV on this PC only.

`LanzyMart-Export.exe --now` still exports immediately, without the page, and publishes when `githubToken` is set.

The page signs in with Windows login through the same SQL client SSMS uses, including shared memory. It does not require TCP port 1433. It tries `(localdb)\MSSQLLocalDB` first, then `.\SPAXET` and `.\SQLEXPRESS` if **Try other SQL Server names** is checked. Uncheck that box to use only the server you typed. Write that name the way SSMS shows it, with one backslash: `.\SQLEXPRESS` or `(localdb)\MSSQLLocalDB`. Fill the SQL user and password only when the database does not accept Windows login.

## Update the online store without Admin

The phones load the catalog from GitHub Pages. A push of `lanzy-products-IMPORT-READY.csv` to `main` starts that rebuild. `prebuild` turns the CSV into `products.json`.

1. Create a fine-grained GitHub token with **Contents: Read and write** on this repository. This is the same token the Admin screen uses.
2. On the store PC only, paste it into the **GitHub token** box on the export page. The page saves it in `export-settings.json` next to the program. Do not commit the token.
3. Double-click `LanzyMart-Export.exe`, leave **Update the online shop** checked, and choose **Export now**.

The program reaches GitHub at `https://api.github.com` on port 443. It uses the Windows proxy, the same one the browser uses. A direct connection to GitHub's address is not required.

The dated CSV stays next to the program. The repository files `lanzy-products-IMPORT-READY.csv` and `public/products.json` are updated on `main`. When the Pages deploy finishes, the shop shows the new products. Admin → Import CSV is not required.

If Windows SmartScreen appears, choose **More info → Run anyway**. The program is not code-signed.

Rebuild from `tools/instadata-export` with:

```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H windowsgui" -o ../../scripts/instadata-export/LanzyMart-Export.exe .
```

## Files

| File | When to use |
| --- | --- |
| `LanzyMart-Export.exe` | Double-click to open the local export page |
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
