import type { Product } from '../types'

function normalize(text: string): string {
  return text
    .toLowerCase()
    .normalize('NFKD')
    .replace(/[\u064B-\u065F]/g, '')
    .replace(/\s+/g, ' ')
    .trim()
}

export function searchProducts(products: Product[], query: string, limit = 40): Product[] {
  const q = normalize(query)
  if (!q) return []

  const digitsOnly = q.replace(/\D/g, '')
  const results: Product[] = []

  for (const product of products) {
    if (!product.isActive) continue

    const barcode = product.barcode
    const sku = product.sku
    const nameAr = normalize(product.nameAr)
    const nameEn = normalize(product.nameEn)

    const barcodeHit =
      (digitsOnly.length >= 4 && (barcode.includes(digitsOnly) || sku.includes(digitsOnly))) ||
      barcode === q ||
      sku === q

    const nameHit = nameAr.includes(q) || nameEn.includes(q)

    if (barcodeHit || nameHit) {
      results.push(product)
      if (results.length >= limit) break
    }
  }

  return results
}

export function findByBarcode(products: Product[], barcode: string): Product | undefined {
  const code = barcode.trim()
  return products.find(
    (p) => p.isActive && (p.barcode === code || p.sku === code || p.id === code),
  )
}
