import { lazy, Suspense, useDeferredValue, useEffect, useMemo, useRef, useState } from 'react'
import { ProductCard } from '../components/ProductCard'
import { StoreInfo } from '../components/StoreInfo'

const BarcodeScanner = lazy(() =>
  import('../components/BarcodeScanner').then((m) => ({ default: m.BarcodeScanner })),
)
import { useCart } from '../context/CartContext'
import { useProducts } from '../context/ProductsContext'
import { useSettings } from '../context/SettingsContext'
import { brandAsset, brandDisplayName } from '../utils/brand'
import { findByBarcode, searchProducts } from '../utils/search'
import { playScanBeep, primeScanBeep } from '../utils/scanBeep'

export function HomePage() {
  const { t, language, theme } = useSettings()
  const name = brandDisplayName(language)
  const { products, loading, error, reload } = useProducts()
  const { addItem } = useCart()
  const productsRef = useRef(products)
  const loadingRef = useRef(loading)
  const pendingScan = useRef<string | null>(null)
  productsRef.current = products
  loadingRef.current = loading
  const [query, setQuery] = useState('')
  const [scanning, setScanning] = useState(false)
  const [scanNote, setScanNote] = useState<string | null>(null)
  const deferredQuery = useDeferredValue(query)

  const results = useMemo(
    () => searchProducts(products, deferredQuery),
    [products, deferredQuery],
  )

  const handleScan = (code: string) => {
    setScanning(false)
    setQuery(code)
    if (loadingRef.current || productsRef.current.length === 0) {
      pendingScan.current = code
      setScanNote(t('loading'))
      return
    }
    const match = findByBarcode(productsRef.current, code)
    if (match) {
      playScanBeep()
      addItem(match.id)
      setScanNote(t('added'))
      return
    }
    setScanNote(t('notFound'))
  }

  useEffect(() => {
    if (loading || pendingScan.current == null) return
    if (products.length === 0 && !error) return
    const code = pendingScan.current
    pendingScan.current = null
    const match = findByBarcode(products, code)
    if (match) {
      playScanBeep()
      addItem(match.id)
      setScanNote(t('added'))
      return
    }
    setScanNote(t('notFound'))
  }, [loading, products, error, addItem, t])

  return (
    <section>
      <div className="hero-block fade-up">
        <p className="hero-eyebrow">{t('shopOnline')}</p>
        {!deferredQuery.trim() && !scanning ? (
          <img
            className="hero-lockup"
            src={brandAsset(theme === 'dark' ? 'brand/logo-full-dark.png' : 'brand/logo-full-blue.png')}
            width={720}
            height={1280}
            alt={name}
            decoding="async"
          />
        ) : null}
        <h1>{name}</h1>
        <p>{t('brandTagline')}</p>
      </div>

      <div className="search-bar">
        <div className="search-input-wrap">
          <label className="sr-only" htmlFor="product-search">
            {t('searchPlaceholder')}
          </label>
          <input
            id="product-search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('searchPlaceholder')}
            inputMode="search"
            autoComplete="off"
            enterKeyHint="search"
          />
        </div>
        <button
          type="button"
          className="btn btn-primary"
          onClick={() => {
            primeScanBeep()
            setScanning((v) => !v)
          }}
        >
          {scanning ? t('stopScan') : t('scanBarcode')}
        </button>
      </div>

      {scanning ? (
        <Suspense fallback={<p className="muted">{t('loading')}</p>}>
          <BarcodeScanner onScan={handleScan} onClose={() => setScanning(false)} />
        </Suspense>
      ) : null}

      {scanNote ? <p className="muted">{scanNote}</p> : null}

      {loading ? <p className="muted">{t('loading')}</p> : null}

      {error ? (
        <div className="empty-state surface">
          <h2>{t('loadError')}</h2>
          <button type="button" className="btn btn-secondary" onClick={reload}>
            {t('retry')}
          </button>
        </div>
      ) : null}

      {!loading && !error && deferredQuery.trim() && results.length === 0 ? (
        <div className="empty-state surface">
          <h2>{t('noResults')}</h2>
          <p className="muted">{t('tryAnother')}</p>
        </div>
      ) : null}

      {!loading && results.length > 0 ? (
        <div>
          <p className="muted" style={{ marginBottom: '0.65rem' }}>
            {t('searchResults')}: {results.length}
          </p>
          <div className="product-list">
            {results.map((product) => (
              <ProductCard key={product.id} product={product} />
            ))}
          </div>
        </div>
      ) : null}

      {!loading && !error && !deferredQuery.trim() && !scanning ? (
        <>
          <div className="empty-state surface fade-up">
            <h2>{t('searchPlaceholder')}</h2>
            <p className="muted">{t('scanningHint')}</p>
          </div>
          <StoreInfo />
        </>
      ) : null}
    </section>
  )
}
