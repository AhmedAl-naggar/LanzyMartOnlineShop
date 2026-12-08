import type { Product } from '../types'

export const CSV_HEADERS = [
  'Barcode',
  'Sku',
  'NameAr',
  'NameEn',
  'CategoryName',
  'SupplierName',
  'PurchasePrice',
  'SalePrice',
  'WholesalePrice',
  'UnitsPerPacket',
  'TaxPercent',
  'InitialQuantity',
  'ReorderLevel',
  'IsWeighted',
  'IsFavorite',
  'TrackExpiry',
  'ExpiryDate',
  'ExpiryWarningDays',
  'IsActive',
] as const

function escapeCsv(value: string | number | boolean): string {
  const text = String(value ?? '')
  if (/[",\n\r]/.test(text)) return `"${text.replace(/"/g, '""')}"`
  return text
}

function money(value: number): string {
  return (Number.isFinite(value) ? value : 0).toFixed(4)
}

export function productsToCsv(products: Product[]): string {
  const rows = products.map((p) =>
    [
      p.barcode,
      p.sku || p.barcode,
      p.nameAr,
      p.nameEn,
      p.category,
      '',
      money(p.purchasePrice),
      money(p.salePrice),
      money(p.wholesalePrice),
      '',
      money(p.taxPercent),
      '0.0000',
      '1.0000',
      p.isWeighted ? 'true' : 'false',
      p.isFavorite ? 'true' : 'false',
      'false',
      '',
      '0',
      p.isActive ? 'true' : 'false',
    ]
      .map(escapeCsv)
      .join(','),
  )

  return `\uFEFF${CSV_HEADERS.join(',')}\n${rows.join('\n')}\n`
}

export function downloadTextFile(filename: string, contents: string, mime = 'text/csv;charset=utf-8'): void {
  const blob = new Blob([contents], { type: mime })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}

function parseCsvLine(line: string): string[] {
  const fields: string[] = []
  let current = ''
  let inQuotes = false

  for (let i = 0; i < line.length; i++) {
    const ch = line[i]
    if (ch === '"') {
      if (inQuotes && line[i + 1] === '"') {
        current += '"'
        i++
      } else {
        inQuotes = !inQuotes
      }
      continue
    }
    if (ch === ',' && !inQuotes) {
      fields.push(current)
      current = ''
      continue
    }
    current += ch
  }
  fields.push(current)
  return fields
}

export function parseProductsCsv(raw: string): Product[] {
  const text = raw.replace(/^\uFEFF/, '')
  const lines = text.split(/\r?\n/).filter((line) => line.trim().length > 0)
  if (lines.length < 2) return []

  const headers = parseCsvLine(lines[0])
  const products: Product[] = []

  for (let i = 1; i < lines.length; i++) {
    const values = parseCsvLine(lines[i])
    const row = Object.fromEntries(headers.map((h, idx) => [h, values[idx] ?? '']))
    const barcode = String(row.Barcode || '').trim()
    const sku = String(row.Sku || '').trim()
    const id = barcode || sku || `row-${i}`

    products.push({
      id,
      barcode,
      sku,
      nameAr: String(row.NameAr || '').trim(),
      nameEn: String(row.NameEn || '').trim(),
      category: String(row.CategoryName || '').trim(),
      salePrice: Number.parseFloat(row.SalePrice || '0') || 0,
      purchasePrice: Number.parseFloat(row.PurchasePrice || '0') || 0,
      wholesalePrice: Number.parseFloat(row.WholesalePrice || '0') || 0,
      taxPercent: Number.parseFloat(row.TaxPercent || '0') || 0,
      isWeighted: String(row.IsWeighted).toLowerCase() === 'true',
      isFavorite: String(row.IsFavorite).toLowerCase() === 'true',
      isActive: String(row.IsActive).toLowerCase() !== 'false',
    })
  }

  return products
}
