import { BrowserRouter, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { RequireAuth } from './components/ui'
import { AuthProvider, CartProvider, LiveProvider } from './lib/store'
import { AdminBooks, AdminDashboard, AdminLayout, AdminOrders } from './pages/admin/Admin'
import { Login, Register } from './pages/Auth'
import BookDetail from './pages/BookDetail'
import { CartPage, Checkout } from './pages/Cart'
import Catalog from './pages/Catalog'
import Categories, { NotFound } from './pages/Categories'
import Home from './pages/Home'
import { Account, MyOrders, OrderDetail } from './pages/Orders'

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <CartProvider>
          <LiveProvider>
            <Routes>
              <Route element={<Layout />}>
                <Route index element={<Home />} />
                <Route path="sach" element={<Catalog />} />
                <Route path="sach/:id" element={<BookDetail />} />
                <Route path="the-loai" element={<Categories />} />
                <Route path="dang-nhap" element={<Login />} />
                <Route path="dang-ky" element={<Register />} />
                <Route path="gio-hang" element={<RequireAuth><CartPage /></RequireAuth>} />
                <Route path="thanh-toan" element={<RequireAuth><Checkout /></RequireAuth>} />
                <Route path="don-hang" element={<RequireAuth><MyOrders /></RequireAuth>} />
                <Route path="don-hang/:id" element={<RequireAuth><OrderDetail /></RequireAuth>} />
                <Route path="tai-khoan" element={<RequireAuth><Account /></RequireAuth>} />
                <Route path="quan-tri" element={<RequireAuth admin><AdminLayout /></RequireAuth>}>
                  <Route index element={<AdminDashboard />} />
                  <Route path="don-hang" element={<AdminOrders />} />
                  <Route path="sach" element={<AdminBooks />} />
                </Route>
                <Route path="*" element={<NotFound />} />
              </Route>
            </Routes>
          </LiveProvider>
        </CartProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}
