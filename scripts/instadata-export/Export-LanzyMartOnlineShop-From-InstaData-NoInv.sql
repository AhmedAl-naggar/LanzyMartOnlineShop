/*
  Same export as Export-LanzyMartOnlineShop-From-InstaData.sql
  but WITHOUT depending on schema inv.Item (IsWeighted is always false).

  Use this if you get:
    Invalid object name 'inv.Item'
*/

USE [InstaData];  -- or [InstaData_Legacy]
GO

SET NOCOUNT ON;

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
    N'false' AS IsWeighted,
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
