import { NavLink } from 'react-router-dom'
import { useCart } from '../context/CartContext'
import { useSettings } from '../context/SettingsContext'
import { formatQuantity } from '../utils/quantity'

export function BottomNav() {
  const { t } = useSettings()
  const { itemCount } = useCart()

  return (
    <nav className="bottom-nav" aria-label="Main">
      <NavLink to="/" end>
        {t('home')}
      </NavLink>
      <NavLink to="/order">
        <span className="nav-icon-wrap">
          {t('order')}
          {itemCount > 0 ? <span className="nav-count">{formatQuantity(itemCount)}</span> : null}
        </span>
      </NavLink>
      <NavLink to="/cashier">{t('cashier')}</NavLink>
      <NavLink to="/admin">{t('admin')}</NavLink>
    </nav>
  )
}
