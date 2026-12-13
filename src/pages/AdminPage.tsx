import { useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { config } from '../config'
import { useProducts } from '../context/ProductsContext'
import { useSettings } from '../context/SettingsContext'
import type { Product } from '../types'
import {
  clearAdminSession,
  isAdminSessionValid,
  persistAdminSession,
  verifyAdminPassword,
} from '../utils/adminAuth'
import { downloadTextFile, parseProductsCsvFile, productsToCsv } from '../utils/csvCatalog'
import { publishCatalogToGitHub } from '../utils/githubPublish'
import { formatPrice, productDisplayName } from '../utils/productName'

const blankProduct = (): Product => ({
  id: `new-${crypto.randomUUID()}`,
  barcode: '',
  sku: '',
  nameAr: '',
  nameEn: '',
  category: '',
  salePrice: 0,
  purchasePrice: 0,
  wholesalePrice: 0,
  taxPercent: 0,
  isWeighted: false,
  isFavorite: false,
  isActive: true,
})

const TOKEN_SESSION_KEY = 'lanzymart.github.token.session'

export function AdminPage() {
  const { t, language } = useSettings()
  const { products, upsertProduct, deleteProduct, resetOverrides, replaceCatalog } = useProducts()
  const [authChecking, setAuthChecking] = useState(true)
  const [authed, setAuthed] = useState(false)
  const [password, setPassword] = useState('')
  const [loginError, setLoginError] = useState(false)
  const [query, setQuery] = useState('')
  const [editing, setEditing] = useState<Product | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [githubToken, setGithubToken] = useState(
    () => sessionStorage.getItem(TOKEN_SESSION_KEY) || '',
  )
  const githubTokenRef = useRef(githubToken)
  const [publishing, setPublishing] = useState(false)
  /** Bumps on each publish so a slower older request cannot overwrite a newer catalog. */
  const publishGeneration = useRef(0)

  const updateGithubToken = (value: string) => {
    githubTokenRef.current = value
    setGithubToken(value)
    const trimmed = value.trim()
    if (trimmed) sessionStorage.setItem(TOKEN_SESSION_KEY, trimmed)
    else sessionStorage.removeItem(TOKEN_SESSION_KEY)
  }

  /** Latest field value, including a paste that happened while a CSV was still parsing. */
  const currentGithubToken = () => githubTokenRef.current.trim()

  useEffect(() => {
    let cancelled = false
    isAdminSessionValid().then((ok) => {
      if (!cancelled) {
        setAuthed(ok)
        setAuthChecking(false)
      }
    })
    return () => {
      cancelled = true
    }
  }, [])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return products.slice(0, 80)
    return products
      .filter(
        (p) =>
          p.barcode.includes(q) ||
          p.sku.toLowerCase().includes(q) ||
          p.nameAr.toLowerCase().includes(q) ||
          p.nameEn.toLowerCase().includes(q),
      )
      .slice(0, 80)
  }, [products, query])

  const login = async (event: FormEvent) => {
    event.preventDefault()
    const ok = await verifyAdminPassword(password)
    if (!ok) {
      setLoginError(true)
      return
    }
    await persistAdminSession(password)
    setAuthed(true)
    setLoginError(false)
    setPassword('')
  }

  const logout = () => {
    clearAdminSession()
    updateGithubToken('')
    setAuthed(false)
  }

  const saveProduct = (event: FormEvent) => {
    event.preventDefault()
    if (!editing) return
    const id = editing.barcode.trim() || editing.id
    const next: Product = {
      ...editing,
      id,
      barcode: editing.barcode.trim(),
      sku: editing.sku.trim() || editing.barcode.trim(),
      nameAr: editing.nameAr.trim(),
      nameEn: editing.nameEn.trim(),
      category: editing.category.trim(),
      salePrice: Number(editing.salePrice) || 0,
    }
    upsertProduct(next)
    setEditing(null)
    setMessage(t('productSaved'))
  }

  const onDelete = (id: string) => {
    if (!window.confirm(t('confirmDelete'))) return
    deleteProduct(id)
    setMessage(t('productDeleted'))
  }

  const onReset = () => {
    if (!window.confirm(t('confirmReset'))) return
    resetOverrides()
    setMessage(t('resetCatalog'))
  }

  const onExportCsv = () => {
    downloadTextFile('lanzy-products-IMPORT-READY.csv', productsToCsv(products))
    setMessage(t('csvExported'))
  }

  const publishOverwrite = async (catalog: Product[]) => {
    if (publishing) return false
    const token = currentGithubToken()
    if (!token) {
      setMessage(t('githubTokenRequired'))
      return false
    }
    if (!catalog.length) {
      setMessage(t('csvImportEmpty'))
      return false
    }
    const confirmText = t('confirmPublish').replace('{count}', String(catalog.length))
    if (!window.confirm(confirmText)) return false

    const generation = ++publishGeneration.current
    setPublishing(true)
    setMessage(t('publishingCatalog'))
    try {
      updateGithubToken(token)
      // Always publish the exact catalog passed in (uploaded CSV), never a stale React snapshot.
      await publishCatalogToGitHub(catalog, token)
      if (generation !== publishGeneration.current) return false
      replaceCatalog(catalog)
      setMessage(t('catalogPublished').replace('{count}', String(catalog.length)))
      return true
    } catch (error) {
      if (generation !== publishGeneration.current) return false
      const detail = error instanceof Error ? error.message : ''
      setMessage(`${t('catalogPublishFailed')}${detail ? `: ${detail}` : ''}`)
      return false
    } finally {
      if (generation === publishGeneration.current) setPublishing(false)
    }
  }

  const onImportCsv = async (file: File | null) => {
    if (!file || publishing) return
    try {
      const parsed = await parseProductsCsvFile(file)
      if (!parsed.length) {
        setMessage(t('csvImportEmpty'))
        return
      }
      // Full replace in this browser immediately (clears old local edits).
      replaceCatalog(parsed)

      // Read the latest token after await — not the stale value from render start.
      if (!currentGithubToken()) {
        setMessage(t('csvImportedLocalOnly').replace('{count}', String(parsed.length)))
        return
      }

      // With a token, overwrite shared CSV + products.json so every device matches the upload.
      setMessage(t('csvImported').replace('{count}', String(parsed.length)))
      await publishOverwrite(parsed)
    } catch {
      setMessage(t('csvImportFailed'))
    }
  }

  const onPublish = async () => {
    if (publishing) return
    await publishOverwrite(products)
  }

  if (authChecking) {
    return <p className="muted">{t('loading')}</p>
  }

  if (!authed) {
    return (
      <section className="surface" style={{ padding: '1.2rem', maxWidth: 420, margin: '0 auto' }}>
        <h1 className="page-title">{t('adminLogin')}</h1>
        <form onSubmit={login}>
          <div className="field">
            <label htmlFor="admin-password">{t('password')}</label>
            <input
              id="admin-password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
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
          {t('productsAdmin')}
        </h1>
        <button type="button" className="btn btn-secondary" onClick={() => setEditing(blankProduct())}>
          {t('addProduct')}
        </button>
        <button type="button" className="btn btn-ghost" onClick={onExportCsv}>
          {t('exportCsv')}
        </button>
        <label
          className="btn btn-ghost"
          style={{ cursor: publishing ? 'not-allowed' : 'pointer', opacity: publishing ? 0.6 : 1 }}
        >
          {t('importCsv')}
          <input
            type="file"
            accept=".csv,text/csv"
            hidden
            disabled={publishing}
            onChange={(e) => {
              void onImportCsv(e.target.files?.[0] ?? null)
              e.target.value = ''
            }}
          />
        </label>
        <button type="button" className="btn btn-ghost" onClick={onReset}>
          {t('resetCatalog')}
        </button>
        <button type="button" className="btn btn-ghost" onClick={logout}>
          {t('logout')}
        </button>
      </div>

      <div className="surface store-info" style={{ marginBottom: '1rem' }}>
        <h2 className="store-info-title" style={{ fontSize: '1.1rem', textAlign: 'start' }}>
          {t('syncTitle')}
        </h2>
        <p className="muted">{t('syncHelp')}</p>
        <div className="field">
          <label htmlFor="github-token">{t('githubToken')}</label>
          <input
            id="github-token"
            type="password"
            value={githubToken}
            onChange={(e) => updateGithubToken(e.target.value)}
            autoComplete="off"
            placeholder={t('githubTokenPlaceholder')}
          />
        </div>
        <button
          type="button"
          className="btn btn-primary"
          style={{ width: '100%' }}
          disabled={publishing}
          onClick={() => void onPublish()}
        >
          {publishing ? t('publishingCatalog') : t('publishCatalog')}
        </button>
      </div>

      {message ? <p className="muted">{message}</p> : null}

      <div className="search-input-wrap" style={{ marginBottom: '0.9rem' }}>
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder={t('searchPlaceholder')}
        />
      </div>

      <div className="admin-table-wrap">
        <table className="admin-table">
          <thead>
            <tr>
              <th>{t('barcode')}</th>
              <th>{language === 'ar' ? t('nameAr') : t('nameEn')}</th>
              <th>{t('salePrice')}</th>
              <th>{t('status')}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {filtered.map((product) => (
              <tr key={product.id}>
                <td>{product.barcode || '—'}</td>
                <td>{productDisplayName(product, language)}</td>
                <td>{formatPrice(product.salePrice, config.currency, language)}</td>
                <td>{product.isActive ? t('active') : t('inactive')}</td>
                <td>
                  <div style={{ display: 'flex', gap: '0.35rem', flexWrap: 'wrap' }}>
                    <button
                      type="button"
                      className="btn btn-secondary"
                      style={{ minHeight: 36, padding: '0.35rem 0.7rem' }}
                      onClick={() => setEditing(product)}
                    >
                      {t('editProduct')}
                    </button>
                    <button
                      type="button"
                      className="btn btn-danger"
                      style={{ minHeight: 36, padding: '0.35rem 0.7rem' }}
                      onClick={() => onDelete(product.id)}
                    >
                      {t('deleteProduct')}
                    </button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {editing ? (
        <div className="modal-backdrop" role="dialog" aria-modal="true">
          <form className="modal" onSubmit={saveProduct}>
            <div className="modal-header">
              <h2>{editing.barcode ? t('editProduct') : t('addProduct')}</h2>
              <button type="button" className="btn btn-ghost" onClick={() => setEditing(null)}>
                {t('close')}
              </button>
            </div>

            <div className="field">
              <label htmlFor="edit-barcode">{t('barcode')}</label>
              <input
                id="edit-barcode"
                value={editing.barcode}
                onChange={(e) => setEditing({ ...editing, barcode: e.target.value })}
                required
              />
            </div>
            <div className="field">
              <label htmlFor="edit-sku">{t('sku')}</label>
              <input
                id="edit-sku"
                value={editing.sku}
                onChange={(e) => setEditing({ ...editing, sku: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="edit-name-ar">{t('nameAr')}</label>
              <input
                id="edit-name-ar"
                value={editing.nameAr}
                onChange={(e) => setEditing({ ...editing, nameAr: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="edit-name-en">{t('nameEn')}</label>
              <input
                id="edit-name-en"
                value={editing.nameEn}
                onChange={(e) => setEditing({ ...editing, nameEn: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="edit-category">{t('category')}</label>
              <input
                id="edit-category"
                value={editing.category}
                onChange={(e) => setEditing({ ...editing, category: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="edit-price">{t('salePrice')}</label>
              <input
                id="edit-price"
                type="number"
                min="0"
                step="0.01"
                value={editing.salePrice}
                onChange={(e) =>
                  setEditing({ ...editing, salePrice: Number.parseFloat(e.target.value) || 0 })
                }
                required
              />
            </div>
            <label className="checkbox-row">
              <input
                type="checkbox"
                checked={editing.isActive}
                onChange={(e) => setEditing({ ...editing, isActive: e.target.checked })}
              />
              {t('active')}
            </label>

            <div style={{ display: 'flex', gap: '0.5rem' }}>
              <button type="submit" className="btn btn-primary" style={{ flex: 1 }}>
                {t('save')}
              </button>
              <button type="button" className="btn btn-ghost" onClick={() => setEditing(null)}>
                {t('cancel')}
              </button>
            </div>
          </form>
        </div>
      ) : null}
    </section>
  )
}
