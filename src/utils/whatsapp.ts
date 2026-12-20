import { config } from '../config'
import type { CartItem, Language, OrderCustomer, Product } from '../types'
import { toWhatsAppDigits } from './phone'
import { formatPrice, productDisplayName } from './productName'
import { formatQuantity, lineAmount } from './quantity'

export type ReceiptLine = {
  name: string
  barcode: string
  quantity: number
  unitPrice: number
  weighted?: boolean
}

export function buildWhatsAppUrl(phone: string, text: string): string {
  const digits = toWhatsAppDigits(phone)
  return `https://wa.me/${digits}?text=${encodeURIComponent(text)}`
}

/** Plain-text receipt for WhatsApp (customer + store get the same body). */
export function buildReceiptText(
  lines: ReceiptLine[],
  customerPhone: string,
  lang: Language,
  customerName = '',
): string {
  const when = new Intl.DateTimeFormat(lang === 'ar' ? 'ar-EG' : 'en-GB', {
    timeZone: 'Africa/Cairo',
    dateStyle: 'short',
    timeStyle: 'short',
  }).format(new Date())

  const out: string[] = []
  if (lang === 'ar') {
    out.push(config.brandNameAr)
    out.push('إيصال مبيعات')
    out.push(when)
    out.push('----------------')
  } else {
    out.push(config.brandName)
    out.push('Sales receipt')
    out.push(when)
    out.push('----------------')
  }

  let total = 0
  lines.forEach((line, index) => {
    const lineTotal = lineAmount(line.unitPrice, line.quantity)
    total += lineTotal
    const price = formatPrice(lineTotal, config.currency, lang)
    const qty = formatQuantity(line.quantity)
    const unit = line.weighted ? (lang === 'ar' ? ' كجم' : ' kg') : ''
    out.push(`${index + 1}. ${line.name}`)
    out.push(`   × ${qty}${unit}  ${price}`)
    if (line.barcode) out.push(`   ${line.barcode}`)
  })

  out.push('----------------')
  out.push(
    lang === 'ar'
      ? `الإجمالي: ${formatPrice(total, config.currency, lang)}`
      : `Total: ${formatPrice(total, config.currency, lang)}`,
  )
  if (customerName.trim()) {
    out.push(lang === 'ar' ? `العميل: ${customerName.trim()}` : `Customer: ${customerName.trim()}`)
  }
  out.push(lang === 'ar' ? `هاتف العميل: ${customerPhone.trim()}` : `Customer phone: ${customerPhone.trim()}`)
  return out.join('\n')
}

export function buildWhatsAppOrderUrl(
  items: CartItem[],
  productsById: Map<string, Product>,
  customer: OrderCustomer,
  lang: Language,
): string {
  const lines: string[] = []

  if (lang === 'ar') {
    lines.push(`طلب جديد من ${config.brandNameAr}`)
    lines.push('')
    lines.push(`الاسم: ${customer.fullName}`)
    lines.push(`الهاتف: ${customer.contactNumber}`)
    lines.push(`موقع التوصيل: ${customer.deliveryLocation}`)
    lines.push(`موعد التوصيل المتوقع: ${customer.expectedDelivery}`)
    lines.push('')
    lines.push('المنتجات:')
  } else {
    lines.push(`New order from ${config.brandName}`)
    lines.push('')
    lines.push(`Name: ${customer.fullName}`)
    lines.push(`Phone: ${customer.contactNumber}`)
    lines.push(`Delivery location: ${customer.deliveryLocation}`)
    lines.push(`Expected delivery: ${customer.expectedDelivery}`)
    lines.push('')
    lines.push('Items:')
  }

  let total = 0
  items.forEach((item, index) => {
    const product = productsById.get(item.productId)
    if (!product) return
    const lineTotal = lineAmount(product.salePrice, item.quantity)
    total += lineTotal
    const name = productDisplayName(product, lang)
    const price = formatPrice(lineTotal, config.currency, lang)
    const qty = formatQuantity(item.quantity)
    const unit = product.isWeighted ? (lang === 'ar' ? ' كجم' : ' kg') : ''
    lines.push(
      `${index + 1}. ${name} × ${qty}${unit} — ${price} (${product.barcode || product.sku})`,
    )
  })

  lines.push('')
  lines.push(
    lang === 'ar'
      ? `الإجمالي: ${formatPrice(total, config.currency, lang)}`
      : `Total: ${formatPrice(total, config.currency, lang)}`,
  )

  return buildWhatsAppUrl(config.whatsappNumber, lines.join('\n'))
}
