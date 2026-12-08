import { readFileSync, writeFileSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const csvPath = join(root, 'lanzy-products-IMPORT-READY.csv')
const outPath = join(root, 'public', 'products.json')

function parseCsvLine(line) {
  const fields = []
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

const raw = readFileSync(csvPath, 'utf8').replace(/^\uFEFF/, '')
const lines = raw.split(/\r?\n/).filter((line) => line.trim().length > 0)
const headers = parseCsvLine(lines[0])

const products = []
for (let i = 1; i < lines.length; i++) {
  const values = parseCsvLine(lines[i])
  const row = Object.fromEntries(headers.map((h, idx) => [h, values[idx] ?? '']))

  const salePrice = Number.parseFloat(row.SalePrice || '0') || 0
  const isActive = String(row.IsActive).toLowerCase() !== 'false'

  products.push({
    id: String(row.Barcode || row.Sku || i),
    barcode: String(row.Barcode || '').trim(),
    sku: String(row.Sku || '').trim(),
    nameAr: String(row.NameAr || '').trim(),
    nameEn: String(row.NameEn || '').trim(),
    category: String(row.CategoryName || '').trim(),
    salePrice,
    purchasePrice: Number.parseFloat(row.PurchasePrice || '0') || 0,
    wholesalePrice: Number.parseFloat(row.WholesalePrice || '0') || 0,
    taxPercent: Number.parseFloat(row.TaxPercent || '0') || 0,
    isWeighted: String(row.IsWeighted).toLowerCase() === 'true',
    isFavorite: String(row.IsFavorite).toLowerCase() === 'true',
    isActive,
  })
}

mkdirSync(dirname(outPath), { recursive: true })
writeFileSync(outPath, JSON.stringify(products))
console.log(`Wrote ${products.length} products to public/products.json`)
