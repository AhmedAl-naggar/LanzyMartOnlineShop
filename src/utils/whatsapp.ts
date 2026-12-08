import { config } from '../config'
import type { CartItem, Language, OrderCustomer, Product } from '../types'
import { toWhatsAppDigits } from './phone'
import { formatPrice, productDisplayName } from './productName'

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
    const lineTotal = product.salePrice * item.quantity
    total += lineTotal
    const name = productDisplayName(product, lang)
    const price = formatPrice(lineTotal, config.currency, lang)
    lines.push(
      `${index + 1}. ${name} × ${item.quantity} — ${price} (${product.barcode || product.sku})`,
    )
  })

  lines.push('')
  lines.push(
    lang === 'ar'
      ? `الإجمالي: ${formatPrice(total, config.currency, lang)}`
      : `Total: ${formatPrice(total, config.currency, lang)}`,
  )

  const text = encodeURIComponent(lines.join('\n'))
  return `https://wa.me/${toWhatsAppDigits(config.whatsappNumber)}?text=${text}`
}
