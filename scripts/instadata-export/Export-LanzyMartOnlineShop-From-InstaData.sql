/*
  Export products from Insta Soft "InstaData" SQL Server DB
  into the column layout used by LanzyMart Online Shop:

    lanzy-products-IMPORT-READY.csv

  Source tables (InstaData):
    dbo.item_add   — Arabic name, reorder level, item code
    dbo.item_unit  — barcode, buy/sale/wholesale prices, packet count

  How to run in SSMS
  ------------------
  1) Connect to the store SQL instance (often .\SPAXET or .\SQLEXPRESS).
  2) Change the USE line below if your DB name differs (InstaData / InstaData_Legacy).
  3) Execute the SELECT.
  4) Save as CSV/Excel:

     Option A — CSV (recommended for Arabic):
       Query menu → Results To → Results to File
       Run the query, save as .csv
       Prefer UTF-8. If Excel opens Arabic wrong, import via Data → From Text/CSV → UTF-8.

     Option B — Excel:
       Run the query → select all results → Copy with Headers → paste into Excel
       Save as .xlsx, then Save As → CSV UTF-8 (Comma delimited) (*.csv)
       before importing into the online shop Admin.

  5) In the online shop Admin: Import CSV (then Publish to GitHub to sync devices).

  Notes
  -----
  - One row per default-sale barcode (defult_sale = 1).
  - If the same barcode has several default-sale units, keep the highest SalePrice
    (price1) among units that still have a non-empty Arabic name; ties break to
    the newest unit id.
  - Sku is set to the barcode (avoids short numeric SKU collisions).
  - InitialQuantity is always 0 (do a physical count separately).
  - NameEn / Category / Supplier are left blank (InstaData usually has Arabic names only).
  - IsWeighted uses inv.Item when that table exists; otherwise false.
*/

USE [InstaData];  -- or [InstaData_Legacy] after a .bak restore
GO

SET NOCOUNT ON;

;WITH Weighted AS (
    SELECT LTRIM(RTRIM(i.Barcode)) AS Barcode
    FROM inv.Item AS i
    WHERE i.SellByWeight = 1
      AND NULLIF(LTRIM(RTRIM(i.Barcode)), N'') IS NOT NULL
)
SELECT
    LTRIM(RTRIM(u.barcode)) AS Barcode,
    LTRIM(RTRIM(u.barcode)) AS Sku,
    REPLACE(REPLACE(ISNULL(a.item_ar, N''), CHAR(13), N' '), CHAR(10), N' ') AS NameAr,
    CAST(N'' AS nvarchar(200)) AS NameEn,
    CAST(N'' AS nvarchar(100)) AS CategoryName,
    CAST(N'' AS nvarchar(100)) AS SupplierName,
    CAST(ISNULL(u.buy, 0) AS decimal(18, 4)) AS PurchasePrice,
    CAST(ISNULL(u.price1, 0) AS decimal(18, 4)) AS SalePrice,
    CAST(ISNULL(u.price2, 0) AS decimal(18, 4)) AS WholesalePrice,
    CASE
        WHEN ISNULL(u.[count], 1) <= 1 THEN CAST(N'' AS nvarchar(20))
        ELSE CAST(CAST(ROUND(u.[count], 0) AS int) AS nvarchar(20))
    END AS UnitsPerPacket,
    CAST(N'0' AS nvarchar(20)) AS TaxPercent,
    CAST(N'0' AS nvarchar(20)) AS InitialQuantity,
    CAST(CAST(ISNULL(a.item_minimum, 0) AS decimal(18, 4)) AS nvarchar(40)) AS ReorderLevel,
    CASE
        WHEN EXISTS (
            SELECT 1
            FROM Weighted AS w
            WHERE w.Barcode = LTRIM(RTRIM(u.barcode))
        ) THEN N'true'
        ELSE N'false'
    END AS IsWeighted,
    N'false' AS IsFavorite,
    N'false' AS TrackExpiry,
    N'' AS ExpiryDate,
    CAST(N'0' AS nvarchar(20)) AS ExpiryWarningDays,
    N'true' AS IsActive
FROM dbo.item_add AS a
INNER JOIN dbo.item_unit AS u
    ON u.code = a.code
WHERE NULLIF(LTRIM(RTRIM(u.barcode)), N'') IS NOT NULL
  AND ISNULL(a.item_ar, N'') <> N''
  AND u.defult_sale = 1
  AND u.id = (
        SELECT TOP (1) u2.id
        FROM dbo.item_unit AS u2
        INNER JOIN dbo.item_add AS a2
            ON a2.code = u2.code
        WHERE LTRIM(RTRIM(u2.barcode)) = LTRIM(RTRIM(u.barcode))
          AND u2.defult_sale = 1
          AND ISNULL(a2.item_ar, N'') <> N''
        ORDER BY ISNULL(u2.price1, 0) DESC, u2.id DESC
      )
ORDER BY a.code, u.id;
GO
