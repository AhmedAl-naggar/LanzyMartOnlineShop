export type Product = {
  id: string
  barcode: string
  sku: string
  nameAr: string
  nameEn: string
  category: string
  salePrice: number
  purchasePrice: number
  wholesalePrice: number
  taxPercent: number
  isWeighted: boolean
  isFavorite: boolean
  isActive: boolean
}

export type CartItem = {
  productId: string
  quantity: number
}

export type OrderCustomer = {
  fullName: string
  contactNumber: string
  deliveryLocation: string
  expectedDelivery: string
}

export type Language = 'en' | 'ar'
export type Theme = 'light' | 'dark'
