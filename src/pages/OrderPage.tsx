import { useMemo, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { config } from '../config'
import { useCart } from '../context/CartContext'
import { useProducts } from '../context/ProductsContext'
import { useSettings } from '../context/SettingsContext'
import type { OrderCustomer } from '../types'
import { ProductPhoto } from '../components/ProductPhoto'
import { QuantityControl } from '../components/QuantityControl'
import { formatPrice, productDisplayName } from '../utils/productName'
import { lineAmount } from '../utils/quantity'
import { buildWhatsAppOrderUrl } from '../utils/whatsapp'

const emptyCustomer: OrderCustomer = {
  fullName: '',
  contactNumber: '',
  deliveryLocation: '',
  expectedDelivery: '',
}

export function OrderPage() {
  const { t, language } = useSettings()
  const { items, setQuantity, removeItem, clearCart } = useCart()
  const { productsById } = useProducts()
  const [customer, setCustomer] = useState<OrderCustomer>(emptyCustomer)
  const [touched, setTouched] = useState(false)

  const lines = useMemo(
    () =>
      items
        .map((item) => {
          const product = productsById.get(item.productId)
          if (!product) return null
          return { item, product }
        })
        .filter(Boolean) as Array<{
        item: (typeof items)[number]
        product: NonNullable<ReturnType<typeof productsById.get>>
      }>,
    [items, productsById],
  )

  const total = lines.reduce(
    (sum, line) => sum + lineAmount(line.product.salePrice, line.item.quantity),
    0,
  )

  const phoneValid = /^\+?[\d\s-]{8,}$/.test(customer.contactNumber.trim())
  const formValid =
    customer.fullName.trim() &&
    phoneValid &&
    customer.deliveryLocation.trim() &&
    customer.expectedDelivery.trim() &&
    lines.length > 0

  const onSubmit = (event: FormEvent) => {
    event.preventDefault()
    setTouched(true)
    if (!formValid) return

    const url = buildWhatsAppOrderUrl(items, productsById, customer, language)
    window.open(url, '_blank', 'noopener,noreferrer')
    clearCart()
    setCustomer(emptyCustomer)
    setTouched(false)
  }

  if (lines.length === 0) {
    return (
      <div className="empty-state surface fade-up">
        <h2>{t('emptyCart')}</h2>
        <Link to="/" className="btn btn-primary">
          {t('browseProducts')}
        </Link>
      </div>
    )
  }

  return (
    <section className="fade-up">
      <h1 className="page-title">{t('cart')}</h1>
      <p className="page-subtitle">{t('orderNote')}</p>

      <div className="cart-list">
        {lines.map(({ item, product }) => (
          <article key={product.id} className="surface cart-item">
            <div className="cart-item-top">
              <ProductPhoto barcode={product.barcode} alt={productDisplayName(product, language)} />
              <div>
                <strong>{productDisplayName(product, language)}</strong>
                <div className="muted" style={{ fontSize: '0.85rem' }}>
                  {product.barcode}
                  {product.isWeighted
                    ? ` · ${formatPrice(product.salePrice, config.currency, language)} / ${t('kg')}`
                    : ''}
                </div>
              </div>
              <strong>{formatPrice(lineAmount(product.salePrice, item.quantity), config.currency, language)}</strong>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <QuantityControl
                quantity={item.quantity}
                weighted={product.isWeighted}
                onChange={(quantity) => setQuantity(product.id, quantity)}
              />
              <button type="button" className="btn btn-danger" onClick={() => removeItem(product.id)}>
                {t('remove')}
              </button>
            </div>
          </article>
        ))}
      </div>

      <div className="cart-total">
        <span>{t('total')}</span>
        <span>{formatPrice(total, config.currency, language)}</span>
      </div>

      <form className="surface" style={{ padding: '1rem' }} onSubmit={onSubmit} noValidate>
        <h2 className="page-title" style={{ fontSize: '1.2rem' }}>
          {t('customerDetails')}
        </h2>

        <div className="field">
          <label htmlFor="fullName">{t('fullName')}</label>
          <input
            id="fullName"
            value={customer.fullName}
            onChange={(e) => setCustomer((c) => ({ ...c, fullName: e.target.value }))}
            required
          />
          {touched && !customer.fullName.trim() ? <span className="field-error">{t('required')}</span> : null}
        </div>

        <div className="field">
          <label htmlFor="contactNumber">{t('contactNumber')}</label>
          <input
            id="contactNumber"
            type="tel"
            inputMode="tel"
            value={customer.contactNumber}
            onChange={(e) => setCustomer((c) => ({ ...c, contactNumber: e.target.value }))}
            required
          />
          {touched && !phoneValid ? <span className="field-error">{t('invalidPhone')}</span> : null}
        </div>

        <div className="field">
          <label htmlFor="deliveryLocation">{t('deliveryLocation')}</label>
          <textarea
            id="deliveryLocation"
            value={customer.deliveryLocation}
            onChange={(e) => setCustomer((c) => ({ ...c, deliveryLocation: e.target.value }))}
            required
          />
          {touched && !customer.deliveryLocation.trim() ? (
            <span className="field-error">{t('required')}</span>
          ) : null}
        </div>

        <div className="field">
          <label htmlFor="expectedDelivery">{t('expectedDelivery')}</label>
          <input
            id="expectedDelivery"
            type="datetime-local"
            value={customer.expectedDelivery}
            onChange={(e) => setCustomer((c) => ({ ...c, expectedDelivery: e.target.value }))}
            required
          />
          {touched && !customer.expectedDelivery.trim() ? (
            <span className="field-error">{t('required')}</span>
          ) : null}
        </div>

        <button type="submit" className="btn btn-primary" style={{ width: '100%' }}>
          {t('placeOrder')}
        </button>
      </form>
    </section>
  )
}
