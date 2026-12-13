import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from 'react'
import { config } from '../config'
import type { Product } from '../types'
import { repairMojibake } from '../utils/encoding'
import { readJson, removeKey, writeJson } from '../utils/storage'

function repairProduct(product: Product): Product {
  return {
    ...product,
    barcode: repairMojibake(product.barcode),
    sku: repairMojibake(product.sku),
    nameAr: repairMojibake(product.nameAr),
    nameEn: repairMojibake(product.nameEn),
    category: repairMojibake(product.category),
  }
}

type ProductsOverride = {
  upserts: Record<string, Product>
  deletes: string[]
}

type CatalogBaseSnapshot = {
  updatedAt: string
  products: Product[]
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

function readCatalogBase(): CatalogBaseSnapshot | null {
  const snap = readJson<CatalogBaseSnapshot | null>(config.storageKeys.catalogBase, null)
  if (!snap || !Array.isArray(snap.products) || snap.products.length === 0) return null
  return {
    updatedAt: snap.updatedAt || new Date().toISOString(),
    products: snap.products.map(repairProduct),
  }
}

/** Persist when possible; return false if storage rejected the write. */
function writeCatalogBase(products: Product[]): boolean {
  const snapshot: CatalogBaseSnapshot = {
    updatedAt: new Date().toISOString(),
    products,
  }
  try {
    writeJson(config.storageKeys.catalogBase, snapshot)
    return true
  } catch {
    // Leave any previous snapshot in place — do not delete the last good catalog.
    return false
  }
}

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
  const [baseProducts, setBaseProducts] = useState<Product[]>(() => readCatalogBase()?.products ?? [])
  // True after CSV import/publish this session, or when a persisted snapshot exists.
  // In-memory replace must win even if localStorage quota fails.
  const [hasLocalBase, setHasLocalBase] = useState(() => Boolean(readCatalogBase()))
  const hasLocalBaseRef = useRef(hasLocalBase)
  hasLocalBaseRef.current = hasLocalBase

  const [override, setOverride] = useState<ProductsOverride>(() =>
    readJson(config.storageKeys.productsOverride, emptyOverride),
  )
  const [loading, setLoading] = useState(() => !readCatalogBase())
  const [error, setError] = useState<string | null>(null)
  const [reloadToken, setReloadToken] = useState(0)

  useEffect(() => {
    let cancelled = false

    // Prefer a locally replaced catalog over a possibly stale CDN file.
    // Do not require a successful localStorage write — in-memory baseProducts already hold the import.
    if (hasLocalBase) {
      const local = readCatalogBase()
      if (local) setBaseProducts(local.products)
      setLoading(false)
      setError(null)
      return () => {
        cancelled = true
      }
    }

    setLoading(true)
    setError(null)

    const url = `${import.meta.env.BASE_URL}products.json?t=${Date.now()}`
    fetch(url, { cache: 'no-store' })
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return (await res.json()) as Product[]
      })
      .then((data) => {
        if (cancelled) return
        // Import may have landed (and may not have persisted) while this request was in flight.
        if (hasLocalBaseRef.current) {
          setLoading(false)
          return
        }
        const latest = readCatalogBase()
        if (latest) {
          setBaseProducts(latest.products)
          hasLocalBaseRef.current = true
          setHasLocalBase(true)
          setLoading(false)
          return
        }
        setBaseProducts(data.map(repairProduct))
        setLoading(false)
      })
      .catch(() => {
        if (cancelled || hasLocalBaseRef.current) return
        setError('load')
        setLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [reloadToken, hasLocalBase])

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
    removeKey(config.storageKeys.catalogBase)
    setOverride(emptyOverride)
    hasLocalBaseRef.current = false
    setHasLocalBase(false)
    setReloadToken((n) => n + 1)
  }, [])

  const replaceCatalog = useCallback((next: Product[]) => {
    const repaired = next.map(repairProduct)
    removeKey(config.storageKeys.productsOverride)
    setOverride(emptyOverride)
    writeCatalogBase(repaired)
    // Mark local replace immediately so in-flight fetches cannot clobber this session.
    hasLocalBaseRef.current = true
    setHasLocalBase(true)
    setBaseProducts(repaired)
    setLoading(false)
    setError(null)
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
