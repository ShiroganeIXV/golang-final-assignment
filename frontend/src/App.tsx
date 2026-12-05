import { BrowserRouter, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import { AuthProvider, CartProvider, LiveProvider } from './lib/store'
import { Login, Register } from './pages/Auth'
import BookDetail from './pages/BookDetail'
import Catalog from './pages/Catalog'
import Categories, { NotFound } from './pages/Categories'
import Home from './pages/Home'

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
                <Route path="*" element={<NotFound />} />
              </Route>
            </Routes>
          </LiveProvider>
        </CartProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}
