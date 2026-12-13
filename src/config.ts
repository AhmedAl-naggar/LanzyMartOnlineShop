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
   * Admin gate — only a salted SHA-256 hash is shipped to the browser.
   * Generate a new hash: `node scripts/hash-admin-password.mjs "your-password"`
   * Default password for first setup is documented in README (not stored here in plaintext).
   */
  adminAuth: {
    salt: 'lanzymart-admin-v1',
    passwordHash: 'a2f897aa4476662a6ba8ea309650a7d870e83e70849f0c3b8cd10c421018e1ee',
  },

  /**
   * Used by Admin → Publish catalog to write CSV + products.json back to GitHub.
   * Requires a fine-grained PAT with Contents: Read and write on this repository.
   * The token is typed in Admin and kept in sessionStorage only — never committed.
   */
  catalogSync: {
    owner: 'AhmedAl-naggar',
    repo: 'LanzyMartOnlineShop',
    branch: 'main',
    csvPath: 'lanzy-products-IMPORT-READY.csv',
    productsJsonPath: 'public/products.json',
  },

  /** Currency label shown next to prices */
  currency: 'EGP',

  /** localStorage keys */
  storageKeys: {
    /** Incremental Admin edits (upsert/delete) layered on the base catalog */
    productsOverride: 'lanzymart.products.v1',
    /**
     * Legacy key from an earlier build that stored the full catalog in localStorage.
     * Cleared on reset; no longer written (avoids exhausting the ~5 MB quota).
     */
    catalogBase: 'lanzymart.catalog.base.v1',
    cart: 'lanzymart.cart.v1',
    theme: 'lanzymart.theme',
    language: 'lanzymart.lang',
    adminSession: 'lanzymart.admin.session.v2',
  },
} as const
