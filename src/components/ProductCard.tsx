import { Link } from 'react-router-dom'
import { config } from '../config'
import { useSettings } from '../context/SettingsContext'
import type { Product } from '../types'
import { formatPrice, productDisplayName } from '../utils/productName'

type Props = {
  product: Product
}

export function ProductCard({ product }: Props) {
  const { language, t } = useSettings()

  return (
    <Link to={`/product/${encodeURIComponent(product.id)}`} className="product-card fade-up">
      <div>
        <h3>{productDisplayName(product, language)}</h3>
        <div className="product-meta">
          <span>
            {t('barcode')}: {product.barcode || '—'}
          </span>
          {product.category ? <span>{product.category}</span> : null}
        </div>
      </div>
      <div className="product-price">{formatPrice(product.salePrice, config.currency, language)}</div>
    </Link>
  )
}
