import { lazy, Suspense, useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { config } from '../config'
import { useProducts } from '../context/ProductsContext'
import { useSettings } from '../context/SettingsContext'
import type { Language, Product } from '../types'
import { findByBarcode, searchProducts } from '../utils/search'
import { ProductPhoto } from '../components/ProductPhoto'
import { QuantityControl } from '../components/QuantityControl'
import { useProductImage } from '../context/ProductImagesContext'
import { formatPrice, productDisplayName } from '../utils/productName'
import { lineAmount } from '../utils/quantity'
import { toWhatsAppDigits } from '../utils/phone'
import { buildReceiptText, buildWhatsAppUrl } from '../utils/whatsapp'
import {
  clearCashierSession,
  isCashierSessionValid,
  loadSharedCashierLock,
  persistCashierSession,
  verifyCashierPassword,
} from '../utils/cashierAuth'
import { playScanBeep, primeScanBeep } from '../utils/scanBeep'

const BarcodeScanner = lazy(() =>
  import('../components/BarcodeScanner').then((m) => ({ default: m.BarcodeScanner })),
)

type SaleLine = {
  product: Product
  quantity: number
}

function CashierProductCard({
  product,
  language,
  priceLabel,
  barcodeLabel,
  addLabel,
  onAdd,
}: {
  product: Product
  language: Language
  priceLabel: string
  barcodeLabel: string
  addLabel: string
  onAdd: () => void
}) {
  const photo = useProductImage(product.barcode)
  return (
    <article className={photo ? 'product-card has-photo' : 'product-card'}>
      <ProductPhoto barcode={product.barcode} alt={productDisplayName(product, language)} />
      <div>
        <h3>{productDisplayName(product, language)}</h3>
        <div className="product-meta">
          <span>
            {barcodeLabel}: {product.barcode || '—'}
          </span>
        </div>
      </div>
      <div className="product-card-side">
        <div className="product-price">{priceLabel}</div>
        <button type="button" className="btn btn-primary product-add-btn" onClick={onAdd}>
          {addLabel}
        </button>
      </div>
    </article>
  )
}

export function CashierPage() {
  const { t, language } = useSettings()
  const { products, loading, error: catalogError } = useProducts()
  const productsRef = useRef(products)
  const loadingRef = useRef(loading)
  const pendingScans = useRef<string[]>([])
  productsRef.current = products
  loadingRef.current = loading
  const [scanning, setScanning] = useState(false)
  const [query, setQuery] = useState('')
  const [lines, setLines] = useState<SaleLine[]>([])
  const [customerPhone, setCustomerPhone] = useState('')
  const [customerName, setCustomerName] = useState('')
  const [notice, setNotice] = useState<string | null>(null)
  const [touched, setTouched] = useState(false)
  const [sentLinks, setSentLinks] = useState<{ customer: string; store: string } | null>(null)
  const [lockChecking, setLockChecking] = useState(true)
  const [unlocked, setUnlocked] = useState(false)
  const [passwordOn, setPasswordOn] = useState(true)
  const [gatePassword, setGatePassword] = useState('')
  const [loginError, setLoginError] = useState(false)

  const results = useMemo(() => searchProducts(products, query, 8), [products, query])

  const total = lines.reduce((sum, line) => sum + lineAmount(line.product.salePrice, line.quantity), 0)
  const phoneDigits = toWhatsAppDigits(customerPhone)
  const phoneValid = phoneDigits.length >= 10 && phoneDigits.length <= 15

  const addProduct = (product: Product) => {
    setLines((prev) => {
      const existing = prev.find((line) => line.product.id === product.id)
      if (existing) {
        return prev.map((line) =>
          line.product.id === product.id ? { ...line, quantity: line.quantity + 1 } : line,
        )
      }
      return [...prev, { product, quantity: 1 }]
    })
    setNotice(t('added'))
    setSentLinks(null)
  }

  const setQuantity = (id: string, quantity: number) => {
    setLines((prev) => {
      if (quantity <= 0) return prev.filter((line) => line.product.id !== id)
      return prev.map((line) => (line.product.id === id ? { ...line, quantity } : line))
    })
    setSentLinks(null)
  }

  const applyCode = (code: string) => {
    if (loadingRef.current || productsRef.current.length === 0) {
      pendingScans.current.push(code)
      setNotice(t('loading'))
      return
    }
    const match = findByBarcode(productsRef.current, code)
    if (!match) {
      setNotice(t('cashierUnknown').replace('{code}', code))
      return
    }
    playScanBeep()
    addProduct(match)
  }

  const onScan = (code: string) => {
    applyCode(code)
  }

  useEffect(() => {
    if (loading) return
    if (products.length === 0 && !catalogError) return
    const queued = pendingScans.current.splice(0)
    if (!queued.length) return
    let unknown: string | null = null
    for (const code of queued) {
      const match = findByBarcode(products, code)
      if (match) {
        playScanBeep()
        addProduct(match)
      } else unknown = code
    }
    if (unknown) setNotice(t('cashierUnknown').replace('{code}', unknown))
  }, [loading, products, catalogError, t])

  const onSend = (event: FormEvent) => {
    event.preventDefault()
    setTouched(true)
    if (!phoneValid || lines.length === 0) return

    const text = buildReceiptText(
      lines.map((line) => ({
        name: productDisplayName(line.product, language),
        barcode: line.product.barcode || line.product.sku,
        quantity: line.quantity,
        unitPrice: line.product.salePrice,
        weighted: line.product.isWeighted,
      })),
      customerPhone.trim(),
      language,
      customerName,
    )

    const customer = buildWhatsAppUrl(customerPhone, text)
    const store = buildWhatsAppUrl(config.whatsappNumber, text)
    window.open(customer, '_blank', 'noopener,noreferrer')
    window.setTimeout(() => {
      window.open(store, '_blank', 'noopener,noreferrer')
    }, 700)
    setSentLinks({ customer, store })
    setNotice(t('cashierSentHint'))
  }

  const authEpoch = useRef(0)

  useEffect(() => {
    let cancelled = false
    let generation = 0
    const refresh = async () => {
      const id = ++generation
      const epoch = authEpoch.current
      const settings = await loadSharedCashierLock()
      if (cancelled || id !== generation || epoch !== authEpoch.current) return
      setPasswordOn(settings.enabled)
      if (!settings.enabled) {
        setUnlocked(true)
        setLockChecking(false)
        return
      }
      const ok = await isCashierSessionValid()
      if (cancelled || id !== generation || epoch !== authEpoch.current) return
      setUnlocked(ok)
      setLockChecking(false)
    }
    void refresh()
    const onVisible = () => {
      if (document.visibilityState === 'visible') void refresh()
    }
    window.addEventListener('focus', onVisible)
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      cancelled = true
      window.removeEventListener('focus', onVisible)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [])

  const login = async (event: FormEvent) => {
    event.preventDefault()
    const ok = await verifyCashierPassword(gatePassword)
    if (!ok) {
      setLoginError(true)
      return
    }
    await persistCashierSession(gatePassword)
    authEpoch.current += 1
    setUnlocked(true)
    setLoginError(false)
    setGatePassword('')
  }

  const logout = () => {
    authEpoch.current += 1
    clearCashierSession()
    setUnlocked(false)
    setGatePassword('')
    setLoginError(false)
  }

  const newSale = () => {
    setLines([])
    setCustomerPhone('')
    setCustomerName('')
    setNotice(null)
    setTouched(false)
    setSentLinks(null)
    setQuery('')
  }

  if (lockChecking) {
    return <p className="muted">{t('loading')}</p>
  }

  if (!unlocked) {
    return (
      <section className="surface" style={{ padding: '1.2rem', maxWidth: 420, margin: '0 auto' }}>
        <h1 className="page-title">{t('cashierLogin')}</h1>
        <form onSubmit={(event) => void login(event)}>
          <div className="field">
            <label htmlFor="cashier-password">{t('password')}</label>
            <input
              id="cashier-password"
              type="password"
              value={gatePassword}
              onChange={(e) => setGatePassword(e.target.value)}
              autoComplete="current-password"
            />
            {loginError ? <span className="field-error">{t('wrongPassword')}</span> : null}
          </div>
          <button type="submit" className="btn btn-primary" style={{ width: '100%' }}>
            {t('login')}
          </button>
        </form>
      </section>
    )
  }

  return (
    <section className="fade-up">
      <div className="admin-toolbar">
        <h1 className="page-title" style={{ flex: 1, margin: 0 }}>
          {t('cashier')}
        </h1>
        {passwordOn ? (
          <button type="button" className="btn btn-ghost" onClick={logout}>
            {t('logout')}
          </button>
        ) : null}
      </div>
      <p className="page-subtitle">{t('cashierLead')}</p>

      <div className="search-bar">
        <div className="search-input-wrap">
          <label className="sr-only" htmlFor="cashier-search">
            {t('searchPlaceholder')}
          </label>
          <input
            id="cashier-search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('searchPlaceholder')}
            autoComplete="off"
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
          <BarcodeScanner continuous onScan={onScan} onClose={() => setScanning(false)} />
        </Suspense>
      ) : null}

      {notice ? <p className="muted">{notice}</p> : null}

      {query.trim() && results.length > 0 ? (
        <div className="product-list" style={{ marginBottom: '1rem' }}>
          {results.map((product) => (
            <CashierProductCard
              key={product.id}
              product={product}
              language={language}
              priceLabel={`${formatPrice(product.salePrice, config.currency, language)}${product.isWeighted ? ` / ${t('kg')}` : ''}`}
              barcodeLabel={t('barcode')}
              addLabel={t('addToCart')}
              onAdd={() => addProduct(product)}
            />
          ))}
        </div>
      ) : null}

      {loading ? <p className="muted">{t('loading')}</p> : null}

      {lines.length === 0 ? (
        <div className="empty-state surface">
          <h2>{t('cashierEmpty')}</h2>
          <p className="muted">{t('cashierEmptyHint')}</p>
        </div>
      ) : (
        <div className="cart-list">
          {lines.map(({ product, quantity }) => (
            <article key={product.id} className="surface cart-item">
              <div className="cart-item-top">
                <div>
                  <strong>{productDisplayName(product, language)}</strong>
                  <div className="muted" style={{ fontSize: '0.85rem' }}>
                    {product.barcode}
                    {product.isWeighted
                      ? ` · ${formatPrice(product.salePrice, config.currency, language)} / ${t('kg')}`
                      : ''}
                  </div>
                </div>
                <strong>{formatPrice(lineAmount(product.salePrice, quantity), config.currency, language)}</strong>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <QuantityControl
                  quantity={quantity}
                  weighted={product.isWeighted}
                  onChange={(next) => setQuantity(product.id, next)}
                />
                <button type="button" className="btn btn-danger" onClick={() => setQuantity(product.id, 0)}>
                  {t('remove')}
                </button>
              </div>
            </article>
          ))}
        </div>
      )}

      <div className="cart-total">
        <span>{t('total')}</span>
        <span>{formatPrice(total, config.currency, language)}</span>
      </div>

      <form className="surface" style={{ padding: '1rem' }} onSubmit={onSend} noValidate>
        <div className="field">
          <label htmlFor="cashier-name">{t('cashierCustomerName')}</label>
          <input
            id="cashier-name"
            value={customerName}
            onChange={(e) => {
              setCustomerName(e.target.value)
              setSentLinks(null)
            }}
            autoComplete="name"
          />
        </div>
        <div className="field">
          <label htmlFor="cashier-phone">{t('contactNumber')}</label>
          <input
            id="cashier-phone"
            type="tel"
            inputMode="tel"
            value={customerPhone}
            onChange={(e) => {
              setCustomerPhone(e.target.value)
              setSentLinks(null)
            }}
            placeholder="01xxxxxxxxx"
            required
          />
          {touched && !phoneValid ? <span className="field-error">{t('invalidPhone')}</span> : null}
        </div>
        <button type="submit" className="btn btn-primary" style={{ width: '100%' }} disabled={lines.length === 0}>
          {t('cashierSend')}
        </button>
      </form>

      {sentLinks ? (
        <div className="surface" style={{ padding: '1rem', marginTop: '0.75rem', display: 'grid', gap: '0.5rem' }}>
          <p className="muted" style={{ margin: 0 }}>
            {t('cashierSentHint')}
          </p>
          <a className="btn btn-secondary" href={sentLinks.customer} target="_blank" rel="noopener noreferrer">
            {t('cashierOpenCustomer')}
          </a>
          <a className="btn btn-secondary" href={sentLinks.store} target="_blank" rel="noopener noreferrer">
            {t('cashierOpenStore')}
          </a>
          <button type="button" className="btn btn-ghost" onClick={newSale}>
            {t('cashierNewSale')}
          </button>
        </div>
      ) : null}
    </section>
  )
}
