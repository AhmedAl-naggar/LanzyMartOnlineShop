/** Normalize a local or international phone into wa.me digits (no +). */
export function toWhatsAppDigits(phone: string): string {
  const digits = phone.replace(/\D/g, '')
  if (!digits) return ''
  if (digits.startsWith('00')) return digits.slice(2)
  // Egyptian local mobiles like 01028898616 → 201028898616
  if (digits.startsWith('0')) return `20${digits.slice(1)}`
  return digits
}
