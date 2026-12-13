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

/** Last row wins so the built products.json matches a full CSV overwrite. */
const byId = new Map()

for (let i = 1; i < lines.length; i++) {
  const values = parseCsvLine(lines[i])
  const row = Object.fromEntries(headers.map((h, idx) => [h, values[idx] ?? '']))

  const barcode = String(row.Barcode || '').trim()
  const sku = String(row.Sku || '').trim()
  const id = barcode || sku || String(i)
  const salePrice = Number.parseFloat(row.SalePrice || '0') || 0
  const isActive = String(row.IsActive).toLowerCase() !== 'false'

  byId.set(id, {
    id,
    barcode: barcode || sku,
    sku: sku || barcode,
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

const products = Array.from(byId.values())

mkdirSync(dirname(outPath), { recursive: true })
writeFileSync(outPath, `${JSON.stringify(products)}\n`)
console.log(`Wrote ${products.length} products to public/products.json`)
