import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import { config } from '../config'
import type { Product } from '../types'
import { repairMojibake } from '../utils/encoding'
import { isWeightedBarcode } from '../utils/quantity'
import { readJson, removeKey, writeJson } from '../utils/storage'

function repairProduct(product: Product): Product {
  const barcode = repairMojibake(product.barcode)
  const sku = repairMojibake(product.sku)
  return {
    ...product,
    barcode,
    sku,
    nameAr: repairMojibake(product.nameAr),
    nameEn: repairMojibake(product.nameEn),
    category: repairMojibake(product.category),
    isWeighted: Boolean(product.isWeighted) || isWeightedBarcode(barcode || sku),
  }
}

type ProductsOverride = {
  upserts: Record<string, Product>
  deletes: string[]
}

type ProductsContextValue = {
  products: Product[]
  productsById: Map<string, Product>
  loading: boolean
  error: string | null
  reload: () => void
  upsertProduct: (product: Product) => void
  deleteProduct: (id: string) => void
  resetOverrides: () => void
  /** Replace the whole catalog (e.g. after CSV import or successful GitHub publish). */
  replaceCatalog: (products: Product[]) => void
}

const ProductsContext = createContext<ProductsContextValue | null>(null)

const emptyOverride: ProductsOverride = { upserts: {}, deletes: [] }

function applyOverride(base: Product[], override: ProductsOverride): Product[] {
  const deleted = new Set(override.deletes)
  const map = new Map<string, Product>()

  for (const product of base) {
    if (!deleted.has(product.id)) {
      map.set(product.id, product)
    }
  }

  for (const product of Object.values(override.upserts)) {
    if (!deleted.has(product.id)) {
      map.set(product.id, product)
    }
  }

  return Array.from(map.values())
}

export function ProductsProvider({ children }: { children: ReactNode }) {
  const [baseProducts, setBaseProducts] = useState<Product[]>([])
  const [override, setOverride] = useState<ProductsOverride>(() =>
    readJson(config.storageKeys.productsOverride, emptyOverride),
  )
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [reloadToken, setReloadToken] = useState(0)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)

    fetch(`${import.meta.env.BASE_URL}products.json`)
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return (await res.json()) as Product[]
      })
      .then((data) => {
        if (!cancelled) {
          setBaseProducts(data.map(repairProduct))
          setLoading(false)
        }
      })
      .catch(() => {
        if (!cancelled) {
          setError('load')
          setLoading(false)
        }
      })

    return () => {
      cancelled = true
    }
  }, [reloadToken])

  useEffect(() => {
    writeJson(config.storageKeys.productsOverride, override)
  }, [override])

  const products = useMemo(() => applyOverride(baseProducts, override), [baseProducts, override])

  const productsById = useMemo(() => {
    const map = new Map<string, Product>()
    for (const product of products) map.set(product.id, product)
    return map
  }, [products])

  const reload = useCallback(() => setReloadToken((n) => n + 1), [])

  const upsertProduct = useCallback((product: Product) => {
    const next = repairProduct(product)
    setOverride((prev) => ({
      upserts: { ...prev.upserts, [next.id]: next },
      deletes: prev.deletes.filter((id) => id !== next.id),
    }))
  }, [])

  const deleteProduct = useCallback((id: string) => {
    setOverride((prev) => {
      const upserts = { ...prev.upserts }
      delete upserts[id]
      return {
        upserts,
        deletes: prev.deletes.includes(id) ? prev.deletes : [...prev.deletes, id],
      }
    })
  }, [])

  const resetOverrides = useCallback(() => {
    removeKey(config.storageKeys.productsOverride)
    setOverride(emptyOverride)
  }, [])

  const replaceCatalog = useCallback((next: Product[]) => {
    removeKey(config.storageKeys.productsOverride)
    setOverride(emptyOverride)
    setBaseProducts(next.map(repairProduct))
  }, [])

  const value = useMemo(
    () => ({
      products,
      productsById,
      loading,
      error,
      reload,
      upsertProduct,
      deleteProduct,
      resetOverrides,
      replaceCatalog,
    }),
    [
      products,
      productsById,
      loading,
      error,
      reload,
      upsertProduct,
      deleteProduct,
      resetOverrides,
      replaceCatalog,
    ],
  )

  return <ProductsContext.Provider value={value}>{children}</ProductsContext.Provider>
}

export function useProducts() {
  const ctx = useContext(ProductsContext)
  if (!ctx) throw new Error('useProducts must be used within ProductsProvider')
  return ctx
}
