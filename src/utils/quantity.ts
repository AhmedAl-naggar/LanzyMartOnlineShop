/**
 * Weighted products in this catalog are stored with a 5-digit barcode,
 * padded on the left with zeros (for example 00009 or 66666).
 */
export function isWeightedBarcode(barcode: string): boolean {
  return /^\d{5}$/.test(barcode.trim())
}

const ARABIC_DIGITS: Record<string, string> = {}
for (const [index, digit] of [...'٠١٢٣٤٥٦٧٨٩'].entries()) ARABIC_DIGITS[digit] = String(index)
for (const [index, digit] of [...'۰۱۲۳۴۵۶۷۸۹'].entries()) ARABIC_DIGITS[digit] = String(index)

function normalizeNumberText(raw: string): string {
  return raw
    .trim()
    .replace(/[٠-٩۰-۹]/g, (ch) => ARABIC_DIGITS[ch] ?? ch)
    .replace(/٫/g, '.')
    .replace(/,/g, '.')
}

/** Up to 3 decimal places for weight (1 g). Whole items stay integers. */
export function roundQuantity(value: number, weighted: boolean): number {
  if (!Number.isFinite(value)) return 0
  if (!weighted) return Math.max(0, Math.round(value))
  return Math.max(0, Math.round(value * 1000) / 1000)
}

export function formatQuantity(value: number): string {
  const rounded = Math.round(value * 1000) / 1000
  if (!Number.isFinite(rounded)) return '0'
  return rounded.toFixed(3).replace(/\.?0+$/, '')
}

/**
 * Parse a quantity the shopper typed.
 * Weighted items accept decimals and a simple fraction such as 1/2.
 * Returns null when the text is not a quantity, and 0 when it should be removed.
 */
export function parseQuantity(raw: string, weighted: boolean): number | null {
  const text = normalizeNumberText(raw)
  if (!text) return null

  let value: number
  const slash = /^(\d+(?:\.\d+)?)\s*\/\s*(\d+(?:\.\d+)?)$/.exec(text)
  if (weighted && slash) {
    const denominator = Number(slash[2])
    if (!denominator) return null
    value = Number(slash[1]) / denominator
  } else if (!/^\d+(?:\.\d+)?$/.test(text)) {
    return null
  } else {
    value = Number(text)
  }

  if (!Number.isFinite(value) || value < 0) return null
  if (!weighted && !Number.isInteger(value)) return null
  return roundQuantity(value, weighted)
}

export function adjustQuantity(current: number, direction: 1 | -1, weighted: boolean): number {
  const step = weighted ? 0.1 : 1
  return roundQuantity(current + direction * step, weighted)
}

/** Line total in currency units, rounded to piasters. */
export function lineAmount(unitPrice: number, quantity: number): number {
  return Math.round(unitPrice * quantity * 100) / 100
}
