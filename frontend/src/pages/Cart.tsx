import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { Cover, Field } from '../components/ui'
import { api, ApiError } from '../lib/api'
import { money, paymentLabel } from '../lib/format'
import { useAuth, useCart, useLive } from '../lib/store'
import type { Order, PaymentMethod } from '../lib/types'

export function CartPage() {
  const { cart, setQuantity, remove } = useCart()
  const { notify } = useLive()
  const [busy, setBusy] = useState<number | null>(null)

  const change = async (bookId: number, quantity: number) => {
    setBusy(bookId)
    try {
      await (quantity < 1 ? remove(bookId) : setQuantity(bookId, quantity))
    } catch (e) {
      const err = e as ApiError
      notify({ title: 'Không đổi được số lượng', body: err.fields?.quantity ?? err.message, tone: 'danger' })
    } finally {
      setBusy(null)
    }
  }

  if (cart.items.length === 0) {
    return (
      <div className="wrap section empty">
        <h1>Giỏ hàng đang trống</h1>
        <p className="muted">Thêm vài cuốn sách rồi quay lại đây để đặt hàng.</p>
        <Link to="/sach?sort=bestseller" className="btn btn-primary">Xem sách bán chạy</Link>
      </div>
    )
  }

  const missing = 300000 - cart.subtotal
  return (
    <div className="wrap section">
      <h1>Giỏ hàng</h1>
      <div className="cart-grid">
        <ul className="cart-list">
          {cart.items.map(it => (
            <li key={it.bookId} className={`cart-row${busy === it.bookId ? ' is-busy' : ''}`}>
              <Link to={`/sach/${it.bookId}`}><Cover book={{ id: it.bookId, title: it.title, coverUrl: it.coverUrl }} size="sm" /></Link>
              <div className="cart-row-info">
                <Link to={`/sach/${it.bookId}`} className="cart-row-title">{it.title}</Link>
                <p className="muted small">{money(it.price)} / cuốn{it.stock < 10 && ` · còn ${it.stock} cuốn`}</p>
                <button type="button" className="link-button small" onClick={() => change(it.bookId, 0)}>Bỏ khỏi giỏ</button>
              </div>
              <div className="qty">
                <button type="button" aria-label={`Giảm số lượng ${it.title}`} onClick={() => change(it.bookId, it.quantity - 1)}>−</button>
                <input type="number" aria-label={`Số lượng ${it.title}`} value={it.quantity} min={1} max={it.stock} onChange={e => change(it.bookId, Number(e.target.value) || 1)} />
                <button type="button" aria-label={`Tăng số lượng ${it.title}`} disabled={it.quantity >= it.stock} onClick={() => change(it.bookId, it.quantity + 1)}>+</button>
              </div>
              <p className="cart-row-total">{money(it.price * it.quantity)}</p>
            </li>
          ))}
        </ul>
        <aside className="summary">
          <dl>
            <dt>Tạm tính</dt><dd>{money(cart.subtotal)}</dd>
            <dt>Phí giao hàng</dt><dd>{cart.shippingFee === 0 ? 'Miễn phí' : money(cart.shippingFee)}</dd>
            <dt className="summary-total">Tổng cộng</dt><dd className="summary-total">{money(cart.total)}</dd>
          </dl>
          {missing > 0 && <p className="note note-info small">Mua thêm {money(missing)} để được miễn phí giao hàng.</p>}
          <Link to="/thanh-toan" className="btn btn-primary btn-block btn-lg">Tiến hành đặt hàng</Link>
        </aside>
      </div>
    </div>
  )
}

export function Checkout() {
  const { user } = useAuth()
  const { cart, refresh } = useCart()
  const navigate = useNavigate()
  const [form, setForm] = useState({ shippingName: '', shippingPhone: '', shippingAddress: '', note: '', paymentMethod: 'cod' as PaymentMethod })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (user) setForm(f => ({ ...f, shippingName: f.shippingName || user.fullName, shippingPhone: f.shippingPhone || user.phone, shippingAddress: f.shippingAddress || user.address }))
  }, [user])

  if (cart.items.length === 0 && !busy) {
    return (
      <div className="wrap section empty">
        <h1>Chưa có sách để đặt</h1>
        <Link to="/sach" className="btn btn-primary">Chọn sách</Link>
      </div>
    )
  }

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    try {
      const order = await api<Order>('/orders', { method: 'POST', body: { ...form, items: cart.items.map(i => ({ bookId: i.bookId, quantity: i.quantity })) } })
      await refresh()
      navigate(`/don-hang/${order.id}?moi=1`, { replace: true })
    } catch (err) {
      const e2 = err as ApiError
      setErrors(Object.keys(e2.fields).length ? e2.fields : { form: e2.message })
      setBusy(false)
    }
  }

  const stockErrors = Object.entries(errors).filter(([k]) => k.startsWith('items'))
  return (
    <div className="wrap section">
      <h1>Đặt hàng</h1>
      <form className="cart-grid" onSubmit={submit} noValidate>
        <div className="checkout-form">
          {errors.form && <p className="note note-danger" role="alert">{errors.form}</p>}
          {stockErrors.length > 0 && (
            <div className="note note-danger" role="alert">
              {stockErrors.map(([k, v]) => <p key={k}>{v}</p>)}
              <Link to="/gio-hang">Sửa giỏ hàng</Link>
            </div>
          )}
          <fieldset>
            <legend>Người nhận</legend>
            <div className="field-row">
              <Field label="Họ và tên" error={errors.shippingName}>
                <input autoComplete="name" value={form.shippingName} onChange={e => setForm({ ...form, shippingName: e.target.value })} />
              </Field>
              <Field label="Số điện thoại" error={errors.shippingPhone}>
                <input type="tel" autoComplete="tel" value={form.shippingPhone} onChange={e => setForm({ ...form, shippingPhone: e.target.value })} />
              </Field>
            </div>
            <Field label="Địa chỉ giao hàng" error={errors.shippingAddress} hint="Số nhà, đường, quận/huyện, tỉnh/thành phố">
              <input autoComplete="street-address" value={form.shippingAddress} onChange={e => setForm({ ...form, shippingAddress: e.target.value })} />
            </Field>
            <Field label="Ghi chú cho người giao" error={errors.note}>
              <textarea rows={2} value={form.note} onChange={e => setForm({ ...form, note: e.target.value })} placeholder="Ví dụ: gọi trước khi giao 15 phút" />
            </Field>
          </fieldset>
          <fieldset>
            <legend>Thanh toán</legend>
            {(Object.keys(paymentLabel) as PaymentMethod[]).map(m => (
              <label key={m} className={`pay-option${form.paymentMethod === m ? ' is-on' : ''}`}>
                <input type="radio" name="payment" checked={form.paymentMethod === m} onChange={() => setForm({ ...form, paymentMethod: m })} />
                {paymentLabel[m]}
              </label>
            ))}
          </fieldset>
        </div>
        <aside className="summary">
          <ul className="summary-items">
            {cart.items.map(it => (
              <li key={it.bookId}>
                <span>{it.title}</span>
                <span className="muted">× {it.quantity}</span>
                <span>{money(it.price * it.quantity)}</span>
              </li>
            ))}
          </ul>
          <dl>
            <dt>Tạm tính</dt><dd>{money(cart.subtotal)}</dd>
            <dt>Phí giao hàng</dt><dd>{cart.shippingFee === 0 ? 'Miễn phí' : money(cart.shippingFee)}</dd>
            <dt className="summary-total">Tổng cộng</dt><dd className="summary-total">{money(cart.total)}</dd>
          </dl>
          <button type="submit" className="btn btn-primary btn-block btn-lg" disabled={busy}>{busy ? 'Đang đặt hàng…' : `Đặt hàng ${money(cart.total)}`}</button>
        </aside>
      </form>
    </div>
  )
}
