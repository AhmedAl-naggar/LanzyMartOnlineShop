import type { Language, Product } from '../types'

export function productDisplayName(product: Product, lang: Language): string {
  if (lang === 'ar') {
    return product.nameAr || product.nameEn || product.barcode
  }
  return product.nameEn || product.nameAr || product.barcode
}

export function formatPrice(value: number, currency: string, lang: Language): string {
  const formatted = value.toLocaleString(lang === 'ar' ? 'ar-EG' : 'en-EG', {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  })
  return lang === 'ar' ? `${formatted} ${currency}` : `${currency} ${formatted}`
}
