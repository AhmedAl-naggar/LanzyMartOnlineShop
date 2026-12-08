/** Site configuration — update before deploy */
export const config = {
  /** Display brand name (Latin) */
  brandName: 'Lanzy Mart',

  /** Display brand name (Arabic) */
  brandNameAr: 'لانزي مارت',

  /**
   * Store WhatsApp number (local Egyptian format is fine).
   * Orders and store links convert this for wa.me automatically.
   */
  whatsappNumber: '01028898616',

  /** Store contact details shown on the home page */
  store: {
    mapsUrl: 'https://maps.app.goo.gl/xm8szXd7hunzvAaA9',
    whatsappChatUrl: 'https://chat.whatsapp.com/HDmYOJdftmBEgtdfcOVZw1',
    facebookUrl: 'https://www.facebook.com/profile.php?id=61581188432153',
  },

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
