import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App'
import { CartProvider } from './context/CartContext'
import { ProductImagesProvider } from './context/ProductImagesContext'
import { ProductsProvider } from './context/ProductsContext'
import { SettingsProvider } from './context/SettingsContext'
import './styles/global.css'
import './styles/components.css'

const basename = import.meta.env.BASE_URL.replace(/\/$/, '') || '/'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter basename={basename === '/' ? undefined : basename}>
      <SettingsProvider>
        <ProductsProvider>
          <ProductImagesProvider>
            <CartProvider>
              <App />
            </CartProvider>
          </ProductImagesProvider>
        </ProductsProvider>
      </SettingsProvider>
    </BrowserRouter>
  </StrictMode>,
)
