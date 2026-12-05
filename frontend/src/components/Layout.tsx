import { useEffect, useState, type FormEvent } from 'react'
import { Link, NavLink, Outlet, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import { useAuth, useCart, useLive } from '../lib/store'
import { backendURL } from '../lib/urls'

function SearchBox() {
  const [params] = useSearchParams()
  const location = useLocation()
  const navigate = useNavigate()
  const [value, setValue] = useState(params.get('q') ?? '')

  useEffect(() => {
    if (location.pathname === '/sach') setValue(params.get('q') ?? '')
  }, [location.pathname, params])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    const q = value.trim()
    navigate(q ? `/sach?q=${encodeURIComponent(q)}` : '/sach')
  }

  return (
    <form className="search" role="search" onSubmit={submit}>
      <label htmlFor="search-input" className="visually-hidden">Tìm sách</label>
      <input
        id="search-input"
        type="search"
        placeholder="Tìm theo tên sách, tác giả hoặc ISBN"
        value={value}
        onChange={e => setValue(e.target.value)}
      />
      <button type="submit" className="btn btn-primary">Tìm</button>
    </form>
  )
}

function Toasts() {
  const { toasts, dismiss } = useLive()
  return (
    <div className="toasts" aria-live="polite">
      {toasts.map(t => (
        <div key={t.id} className={`toast toast-${t.tone}`}>
          <div>
            <p className="toast-title">{t.title}</p>
            <p className="toast-body">{t.body}</p>
          </div>
          <button type="button" className="toast-close" aria-label="Đóng thông báo" onClick={() => dismiss(t.id)}>×</button>
        </div>
      ))}
    </div>
  )
}

const shelves: [string, string][] = [
  ['/sach', 'Tất cả sách'],
  ['/sach?sort=bestseller', 'Bán chạy'],
  ['/sach?sort=rating&minRating=4', 'Được đánh giá cao'],
  ['/sach?sort=newest', 'Mới lên kệ'],
]

function isShelfActive(to: string, pathname: string, search: string) {
  if (pathname !== '/sach') return false
  const target = new URLSearchParams(to.split('?')[1] ?? '')
  const current = new URLSearchParams(search)
  const sort = current.get('sort') ?? ''
  if (!target.get('sort')) return !sort && !current.get('q')
  return target.get('sort') === sort
}

export default function Layout() {
  const { user, logout } = useAuth()
  const { count } = useCart()
  const { connected } = useLive()
  const navigate = useNavigate()
  const location = useLocation()
  const isAdmin = location.pathname.startsWith('/quan-tri')

  useEffect(() => {
    window.scrollTo(0, 0)
  }, [location.pathname])

  return (
    <div className="app">
      <a href="#noi-dung" className="skip-link">Bỏ qua tới nội dung</a>
      <header className="site-header">
        <div className="wrap site-header-row">
          <Link to="/" className="brand" aria-label="Sách Việt, về trang chủ">
            <span className="brand-mark" aria-hidden="true" />
            <span className="brand-name">Sách Việt</span>
          </Link>
          <SearchBox />
          <nav className="site-nav" aria-label="Tài khoản">
            {user?.role === 'admin' && <NavLink to="/quan-tri">Quản trị</NavLink>}
            {user ? (
              <>
                <NavLink to="/don-hang">Đơn hàng</NavLink>
                <NavLink to="/tai-khoan" className="nav-user" title={user.email}>{user.fullName.split(' ').slice(-1)[0]}</NavLink>
                <button type="button" className="link-button" onClick={() => { logout(); navigate('/') }}>Đăng xuất</button>
              </>
            ) : (
              <NavLink to="/dang-nhap">Đăng nhập</NavLink>
            )}
            <NavLink to="/gio-hang" className="nav-cart">
              Giỏ hàng{count > 0 && <span className="nav-cart-count" aria-label={`${count} cuốn`}>{count}</span>}
            </NavLink>
          </nav>
        </div>
        {!isAdmin && (
          <div className="wrap site-subnav">
            {shelves.map(([to, label]) => (
              <Link key={to} to={to} className={isShelfActive(to, location.pathname, location.search) ? 'active' : ''}>{label}</Link>
            ))}
            <NavLink to="/the-loai">Thể loại</NavLink>
            <span className={`live-dot${connected ? ' is-on' : ''}`} title={connected ? 'Đang nhận cập nhật trực tiếp' : 'Mất kết nối cập nhật trực tiếp'}>
              {connected ? 'Cập nhật trực tiếp' : 'Đang kết nối lại'}
            </span>
          </div>
        )}
      </header>
      <main id="noi-dung" className="site-main">
        <Outlet />
      </main>
      <footer className="site-footer">
        <div className="wrap site-footer-row">
          <div>
            <p className="brand-name">Sách Việt</p>
            <p className="muted">Nhà sách trực tuyến. Miễn phí giao hàng cho đơn từ 300.000đ.</p>
          </div>
          <div className="footer-links">
            <a href={backendURL('/swagger')} target="_blank" rel="noreferrer">Tài liệu REST API</a>
            <a href={backendURL('/graphql')} target="_blank" rel="noreferrer">GraphQL</a>
          </div>
        </div>
      </footer>
      <Toasts />
    </div>
  )
}
