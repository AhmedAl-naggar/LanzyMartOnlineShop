import { useState } from 'react'
import { Link } from 'react-router-dom'
import { config } from '../config'
import { useCart } from '../context/CartContext'
import { useSettings } from '../context/SettingsContext'
import type { Product } from '../types'
import { ProductPhoto } from './ProductPhoto'
import { formatPrice, productDisplayName } from '../utils/productName'
import { useProductImage } from '../context/ProductImagesContext'

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const { language, t } = useSettings()
  const { addItem } = useCart()
  const photo = useProductImage(product.barcode)
  const [added, setAdded] = useState(false)

  const onAdd = () => {
    addItem(product.id)
    setAdded(true)
    window.setTimeout(() => setAdded(false), 1200)
  }

  return (
    <article className={photo ? 'product-card has-photo fade-up' : 'product-card fade-up'}>
      <ProductPhoto barcode={product.barcode} alt={productDisplayName(product, language)} />
      <Link to={`/product/${encodeURIComponent(product.id)}`} className="product-card-link">
        <h3>{productDisplayName(product, language)}</h3>
        <div className="product-meta">
          <span>
            {t('barcode')}: {product.barcode || '—'}
          </span>
          {product.category ? <span>{product.category}</span> : null}
        </div>
      </Link>
      <div className="product-card-side">
        <div className="product-price">
          {formatPrice(product.salePrice, config.currency, language)}
          {product.isWeighted ? ` / ${t('kg')}` : ''}
        </div>
        <button type="button" className="btn btn-primary product-add-btn" onClick={onAdd}>
          {added ? t('added') : t('addToCart')}
        </button>
      </div>
    </article>
  )
}
