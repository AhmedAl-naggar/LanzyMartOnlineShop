import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { config } from '../config'
import { useCart } from '../context/CartContext'
import { useProducts } from '../context/ProductsContext'
import { useSettings } from '../context/SettingsContext'
import { ProductPhoto } from '../components/ProductPhoto'
import { formatPrice, productDisplayName } from '../utils/productName'
import { parseQuantity } from '../utils/quantity'

export function ProductPage() {
  const { id = '' } = useParams()
  const { productsById } = useProducts()
  const { addItem } = useCart()
  const { language, t } = useSettings()
  const [added, setAdded] = useState(false)
  const [weight, setWeight] = useState('1')
  const [weightError, setWeightError] = useState(false)

  const product = productsById.get(decodeURIComponent(id))

  if (!product) {
    return (
      <div className="empty-state surface">
        <h2>{t('notFound')}</h2>
        <Link to="/" className="btn btn-secondary">
          {t('back')}
        </Link>
      </div>
    )
  }

  const onAdd = () => {
    const quantity = product.isWeighted ? parseQuantity(weight, true) : 1
    if (quantity == null || quantity <= 0) {
      setWeightError(true)
      return
    }
    setWeightError(false)
    addItem(product.id, quantity)
    setAdded(true)
    window.setTimeout(() => setAdded(false), 1400)
  }

  return (
    <section className="surface product-detail fade-up">
      <Link to="/" className="muted">
        ← {t('back')}
      </Link>
      <h1 style={{ marginTop: '0.75rem' }}>{productDisplayName(product, language)}</h1>
      <ProductPhoto
        barcode={product.barcode}
        alt={productDisplayName(product, language)}
        size="detail"
      />
      {product.isWeighted ? <span className="badge">{t('weighted')}</span> : null}

      <div className="detail-grid">
        <div className="detail-row">
          <span className="muted">{t('price')}</span>
          <strong>
            {formatPrice(product.salePrice, config.currency, language)}
            {product.isWeighted ? ` / ${t('kg')}` : ''}
          </strong>
        </div>
        <div className="detail-row">
          <span className="muted">{t('barcode')}</span>
          <span>{product.barcode || '—'}</span>
        </div>
        <div className="detail-row">
          <span className="muted">{t('sku')}</span>
          <span>{product.sku || '—'}</span>
        </div>
        {product.category ? (
          <div className="detail-row">
            <span className="muted">{t('category')}</span>
            <span>{product.category}</span>
          </div>
        ) : null}
        <div className="detail-row">
          <span className="muted">{t('status')}</span>
          <span>{product.isActive ? t('active') : t('inactive')}</span>
        </div>
        {language === 'en' && product.nameAr ? (
          <div className="detail-row">
            <span className="muted">{t('nameAr')}</span>
            <span>{product.nameAr}</span>
          </div>
        ) : null}
        {language === 'ar' && product.nameEn ? (
          <div className="detail-row">
            <span className="muted">{t('nameEn')}</span>
            <span>{product.nameEn}</span>
          </div>
        ) : null}
      </div>

      {product.isWeighted ? (
        <div className="field" style={{ marginTop: '1rem' }}>
          <label htmlFor="product-weight">{t('weightQty')}</label>
          <input
            id="product-weight"
            dir="ltr"
            inputMode="decimal"
            value={weight}
            onChange={(event) => {
              setWeight(event.target.value)
              setWeightError(false)
            }}
          />
          {weightError ? <span className="field-error">{t('invalidWeight')}</span> : null}
        </div>
      ) : null}

      <div className="detail-actions">
        <button type="button" className="btn btn-primary" onClick={onAdd}>
          {added ? t('added') : t('addToOrder')}
        </button>
        <Link to="/order" className="btn btn-secondary">
          {t('order')}
        </Link>
      </div>
    </section>
  )
}
