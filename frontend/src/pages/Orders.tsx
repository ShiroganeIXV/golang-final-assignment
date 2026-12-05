import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { Cover, ErrorNote, Field, Loading, Pager, StatusBadge } from '../components/ui'
import { api, ApiError, query } from '../lib/api'
import { dateTime, money, paymentLabel, paymentStatusLabel, statusLabel } from '../lib/format'
import { useAuth, useLiveEvent } from '../lib/store'
import type { Order, Page, User } from '../lib/types'

const tabs = ['', 'pending', 'confirmed', 'shipping', 'delivered', 'cancelled']

export function MyOrders() {
  const [params, setParams] = useSearchParams()
  const status = params.get('status') ?? ''
  const page = Number(params.get('page') ?? '1')
  const [data, setData] = useState<Page<Order> | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api<Page<Order>>(`/orders${query({ status, page, pageSize: 10 })}`).then(setData).catch(e => setError(e.message))
  }, [status, page])
  useEffect(load, [load])

  useLiveEvent(e => {
    if (e.type !== 'order.status_changed' || !data) return
    const d = e.data as { orderId: number; to: Order['status']; paymentStatus: Order['paymentStatus'] }
    setData({ ...data, items: data.items.map(o => (o.id === d.orderId ? { ...o, status: d.to, paymentStatus: d.paymentStatus } : o)) })
  })

  return (
    <div className="wrap section">
      <h1>Đơn hàng của tôi</h1>
      <nav className="tabs" aria-label="Lọc theo trạng thái">
        {tabs.map(t => (
          <button key={t} type="button" className={status === t ? 'is-active' : ''} onClick={() => setParams(t ? { status: t } : {})}>
            {t ? statusLabel[t] : 'Tất cả'}
          </button>
        ))}
      </nav>
      {error && <ErrorNote message={error} onRetry={load} />}
      {!data && !error && <Loading />}
      {data && data.items.length === 0 && (
        <div className="empty">
          <p>{status ? `Không có đơn nào ở trạng thái “${statusLabel[status]}”.` : 'Bạn chưa có đơn hàng nào.'}</p>
          <Link to="/sach" className="btn btn-quiet">Bắt đầu mua sách</Link>
        </div>
      )}
      {data && data.items.length > 0 && (
        <>
          <table className="table">
            <thead>
              <tr><th>Mã đơn</th><th>Ngày đặt</th><th>Số cuốn</th><th>Tổng tiền</th><th>Thanh toán</th><th>Trạng thái</th></tr>
            </thead>
            <tbody>
              {data.items.map(o => (
                <tr key={o.id}>
                  <td data-label="Mã đơn"><Link to={`/don-hang/${o.id}`} className="code">{o.code}</Link></td>
                  <td data-label="Ngày đặt">{dateTime(o.createdAt)}</td>
                  <td data-label="Số cuốn">{o.itemCount}</td>
                  <td data-label="Tổng tiền">{money(o.total)}</td>
                  <td data-label="Thanh toán">{paymentStatusLabel[o.paymentStatus]}</td>
                  <td data-label="Trạng thái"><StatusBadge status={o.status} /></td>
                </tr>
              ))}
            </tbody>
          </table>
          <Pager page={data.page} totalPages={data.totalPages} onPage={p => setParams({ ...(status ? { status } : {}), page: String(p) })} />
        </>
      )}
    </div>
  )
}

const timeline: Order['status'][] = ['pending', 'confirmed', 'shipping', 'delivered']

export function OrderTimeline({ status }: { status: Order['status'] }) {
  if (status === 'cancelled') return <p className="note note-danger">Đơn hàng đã bị hủy. Sách đã được hoàn lại kho.</p>
  const current = timeline.indexOf(status)
  return (
    <ol className="timeline">
      {timeline.map((s, i) => (
        <li key={s} className={i < current ? 'is-done' : i === current ? 'is-current' : ''} aria-current={i === current ? 'step' : undefined}>
          {statusLabel[s]}
        </li>
      ))}
    </ol>
  )
}

export function OrderDetail() {
  const { id } = useParams()
  const [params] = useSearchParams()
  const [order, setOrder] = useState<Order | null>(null)
  const [error, setError] = useState('')
  const [flash, setFlash] = useState(false)
  const [cancelling, setCancelling] = useState(false)

  useEffect(() => {
    api<Order>(`/orders/${id}`).then(setOrder).catch(e => setError(e.status === 404 ? 'Không tìm thấy đơn hàng này trong tài khoản của bạn.' : e.message))
  }, [id])

  useLiveEvent(e => {
    if (e.type !== 'order.status_changed' || !order) return
    const d = e.data as { orderId: number; to: Order['status']; paymentStatus: Order['paymentStatus'] }
    if (d.orderId !== order.id) return
    setOrder({ ...order, status: d.to, paymentStatus: d.paymentStatus })
    setFlash(true)
    window.setTimeout(() => setFlash(false), 2500)
  })

  if (error) return <div className="wrap section"><ErrorNote message={error} /></div>
  if (!order) return <div className="wrap section"><Loading /></div>

  const cancel = async () => {
    setCancelling(true)
    try {
      setOrder(await api<Order>(`/orders/${order.id}/cancel`, { method: 'POST' }))
    } catch (e) {
      setError((e as ApiError).message)
    } finally {
      setCancelling(false)
    }
  }

  return (
    <div className="wrap section order-detail">
      {params.get('moi') && <p className="note note-success">Đặt hàng thành công. Trang này tự cập nhật khi cửa hàng xử lý đơn.</p>}
      <div className="order-head">
        <div>
          <h1>Đơn <span className="code">{order.code}</span></h1>
          <p className="muted">Đặt lúc {dateTime(order.createdAt)}</p>
        </div>
        <span className={flash ? 'flash' : ''}><StatusBadge status={order.status} /></span>
      </div>
      <OrderTimeline status={order.status} />
      <div className="cart-grid">
        <ul className="cart-list">
          {order.items?.map(it => (
            <li key={it.bookId} className="cart-row">
              <Link to={`/sach/${it.bookId}`}><Cover book={{ id: it.bookId, title: it.title, coverUrl: it.coverUrl }} size="sm" /></Link>
              <div className="cart-row-info">
                <Link to={`/sach/${it.bookId}`} className="cart-row-title">{it.title}</Link>
                <p className="muted small">{money(it.unitPrice)} × {it.quantity}</p>
              </div>
              <span />
              <p className="cart-row-total">{money(it.lineTotal)}</p>
            </li>
          ))}
        </ul>
        <aside className="summary">
          <dl>
            <dt>Tạm tính</dt><dd>{money(order.subtotal)}</dd>
            <dt>Phí giao hàng</dt><dd>{order.shippingFee === 0 ? 'Miễn phí' : money(order.shippingFee)}</dd>
            <dt className="summary-total">Tổng cộng</dt><dd className="summary-total">{money(order.total)}</dd>
          </dl>
          <dl className="summary-meta">
            <dt>Người nhận</dt><dd>{order.shippingName}, {order.shippingPhone}</dd>
            <dt>Địa chỉ</dt><dd>{order.shippingAddress}</dd>
            <dt>Thanh toán</dt><dd>{paymentLabel[order.paymentMethod]}, {paymentStatusLabel[order.paymentStatus].toLowerCase()}</dd>
            {order.note && (<><dt>Ghi chú</dt><dd>{order.note}</dd></>)}
          </dl>
          {order.status === 'pending' && (
            <button type="button" className="btn btn-danger btn-block" onClick={cancel} disabled={cancelling}>{cancelling ? 'Đang hủy…' : 'Hủy đơn hàng'}</button>
          )}
        </aside>
      </div>
    </div>
  )
}

export function Account() {
  const { user, setUser } = useAuth()
  const [form, setForm] = useState({ fullName: user?.fullName ?? '', phone: user?.phone ?? '', address: user?.address ?? '' })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [saved, setSaved] = useState(false)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErrors({})
    setSaved(false)
    try {
      setUser(await api<User>('/me', { method: 'PUT', body: form }))
      setSaved(true)
    } catch (err) {
      const e2 = err as ApiError
      setErrors(Object.keys(e2.fields).length ? e2.fields : { form: e2.message })
    }
  }

  return (
    <div className="wrap auth">
      <form className="auth-form" onSubmit={submit} noValidate>
        <h1>Hồ sơ của tôi</h1>
        <p className="muted">{user?.email}</p>
        {errors.form && <p className="note note-danger">{errors.form}</p>}
        {saved && <p className="note note-success">Đã lưu hồ sơ.</p>}
        <Field label="Họ và tên" error={errors.fullName}><input value={form.fullName} onChange={e => setForm({ ...form, fullName: e.target.value })} /></Field>
        <Field label="Số điện thoại" error={errors.phone}><input type="tel" value={form.phone} onChange={e => setForm({ ...form, phone: e.target.value })} /></Field>
        <Field label="Địa chỉ mặc định" error={errors.address} hint="Tự điền khi đặt hàng"><input value={form.address} onChange={e => setForm({ ...form, address: e.target.value })} /></Field>
        <button type="submit" className="btn btn-primary btn-block">Lưu hồ sơ</button>
      </form>
    </div>
  )
}
