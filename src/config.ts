/** Site configuration — update before deploy */
export const config = {
  /** Display brand name (Latin) */
  brandName: 'Lanzi',

  /** Display brand name (Arabic) */
  brandNameAr: 'لانزي',

  /**
   * WhatsApp number in international format without + or spaces.
   * Example Egypt: 2010XXXXXXXX
   */
  whatsappNumber: '201000000000',

  /**
   * Simple admin gate for the CRUD panel.
   * Change this before publishing.
   */
  adminPassword: 'lanzy-admin',

  /** Currency label shown next to prices */
  currency: 'EGP',

  /** localStorage keys */
  storageKeys: {
    productsOverride: 'lanzymart.products.v1',
    cart: 'lanzymart.cart.v1',
    theme: 'lanzymart.theme',
    language: 'lanzymart.lang',
    adminSession: 'lanzymart.admin',
  },
} as const

/** True until the store WhatsApp number is replaced in config.ts */
export const isWhatsAppPlaceholder = config.whatsappNumber === '201000000000'
