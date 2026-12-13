import { Navigate, Route, Routes } from 'react-router-dom'
import { BottomNav } from './components/BottomNav'
import { Header } from './components/Header'
import { AdminPage } from './pages/AdminPage'
import { CashierPage } from './pages/CashierPage'
import { HomePage } from './pages/HomePage'
import { OrderPage } from './pages/OrderPage'
import { ProductPage } from './pages/ProductPage'

export default function App() {
  return (
    <div className="app-shell">
      <Header />
      <main className="main">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/product/:id" element={<ProductPage />} />
          <Route path="/order" element={<OrderPage />} />
          <Route path="/cashier" element={<CashierPage />} />
          <Route path="/admin" element={<AdminPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
      <BottomNav />
    </div>
  )
}
