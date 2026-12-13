# Export products from InstaData → LanzyMart Online Shop

## Files

| File | When to use |
| --- | --- |
| `Export-LanzyMartOnlineShop-From-InstaData.sql` | Live/restored InstaData that has `inv.Item` (weighted items) |
| `Export-LanzyMartOnlineShop-From-InstaData-NoInv.sql` | Same export if `inv.Item` is missing |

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

### Overwrite the live catalog

In Admin:

1. Paste a GitHub token (Contents: Read and write).
2. **Import CSV** — this **replaces** the whole catalog (it does not merge with old items).
3. Confirm publish — that **overwrites** `lanzy-products-IMPORT-READY.csv` and `public/products.json` on GitHub.

After Pages redeploys, every device matches the uploaded file. Items missing from the new CSV are removed.
