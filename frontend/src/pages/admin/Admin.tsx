import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, NavLink, Outlet, useSearchParams } from 'react-router-dom'
import { Cover, ErrorNote, Field, Loading, Pager, StatusBadge } from '../../components/ui'
import { api, ApiError, query } from '../../lib/api'
import { dateTime, money, nextStatuses, number, paymentLabel, shortMoney, statusAction, statusLabel } from '../../lib/format'
import { useLive, useLiveEvent } from '../../lib/store'
import type { Book, Category, Dashboard, Order, Page } from '../../lib/types'

export function AdminLayout() {
  return (
    <div className="wrap admin">
      <nav className="admin-nav" aria-label="Quản trị">
        <NavLink to="/quan-tri" end>Tổng quan</NavLink>
        <NavLink to="/quan-tri/don-hang">Đơn hàng</NavLink>
        <NavLink to="/quan-tri/sach">Sách</NavLink>
      </nav>
      <div className="admin-main">
        <Outlet />
      </div>
    </div>
  )
}

function monthLabel(m: string) {
  const [y, mo] = m.split('-')
  return `T${Number(mo)}/${y.slice(2)}`
}

function RevenueChart({ data }: { data: Dashboard['monthly'] }) {
  const [hover, setHover] = useState<number | null>(null)
  const [asTable, setAsTable] = useState(false)
  const width = 760
  const height = 260
  const pad = { top: 16, right: 8, bottom: 28, left: 64 }
  const innerW = width - pad.left - pad.right
  const innerH = height - pad.top - pad.bottom
  const max = Math.max(1, ...data.map(d => d.revenue))
  const step = Math.pow(10, Math.floor(Math.log10(max)))
  const top = Math.ceil(max / step) * step
  const ticks = [0, 0.25, 0.5, 0.75, 1].map(f => f * top)
  const band = innerW / data.length
  const barW = Math.min(36, band - 10)
  const y = (v: number) => pad.top + innerH - (v / top) * innerH

  return (
    <figure className="chart">
      <figcaption className="chart-head">
        <div>
          <h2>Doanh thu 12 tháng gần nhất</h2>
          <p className="muted small">Chỉ tính đơn đã giao, đơn vị đồng.</p>
        </div>
        <button type="button" className="btn btn-quiet btn-sm" onClick={() => setAsTable(t => !t)}>{asTable ? 'Xem biểu đồ' : 'Xem dạng bảng'}</button>
      </figcaption>
      {asTable ? (
        <table className="table table-compact">
          <thead><tr><th>Tháng</th><th>Doanh thu</th><th>Số đơn</th></tr></thead>
          <tbody>{data.map(d => <tr key={d.month}><td>{d.month}</td><td>{money(d.revenue)}</td><td>{number(d.orders)}</td></tr>)}</tbody>
        </table>
      ) : (
        <div className="chart-plot">
          <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label="Biểu đồ cột doanh thu theo tháng" onMouseLeave={() => setHover(null)}>
            {ticks.map(t => (
              <g key={t}>
                <line x1={pad.left} x2={width - pad.right} y1={y(t)} y2={y(t)} className={t === 0 ? 'axis' : 'grid'} />
                <text x={pad.left - 8} y={y(t)} className="tick" textAnchor="end" dominantBaseline="middle">{t === 0 ? '0' : shortMoney(t)}</text>
              </g>
            ))}
            {data.map((d, i) => {
              const x = pad.left + band * i + (band - barW) / 2
              const h = Math.max(0, y(0) - y(d.revenue))
              const r = Math.min(4, h)
              return (
                <g key={d.month}>
                  <rect x={pad.left + band * i} y={pad.top} width={band} height={innerH} fill="transparent" onMouseEnter={() => setHover(i)} />
                  {h > 0 && (
                    <path
                      className={`bar${hover === i ? ' is-hover' : ''}`}
                      d={`M${x},${y(0)} V${y(d.revenue) + r} Q${x},${y(d.revenue)} ${x + r},${y(d.revenue)} H${x + barW - r} Q${x + barW},${y(d.revenue)} ${x + barW},${y(d.revenue) + r} V${y(0)} Z`}
                      pointerEvents="none"
                    />
                  )}
                  <text x={x + barW / 2} y={height - 8} className="tick" textAnchor="middle">{monthLabel(d.month)}</text>
                </g>
              )
            })}
          </svg>
          {hover !== null && (
            <div className="tooltip" style={{ left: `${((pad.left + band * hover + band / 2) / width) * 100}%`, top: `${(y(data[hover].revenue) / height) * 100}%` }}>
              <strong>Tháng {data[hover].month.split('-').reverse().join('/')}</strong>
              <span>{money(data[hover].revenue)}</span>
              <span className="muted">{number(data[hover].orders)} đơn đặt</span>
            </div>
          )}
        </div>
      )}
    </figure>
  )
}

export function AdminDashboard() {
  const [data, setData] = useState<Dashboard | null>(null)
  const [error, setError] = useState('')
  const load = useCallback(() => {
    api<Dashboard>('/admin/dashboard').then(setData).catch(e => setError(e.message))
  }, [])
  useEffect(load, [load])
  useLiveEvent(e => {
    if (e.type === 'order.created' || e.type === 'order.status_changed') load()
  })

  if (error) return <ErrorNote message={error} onRetry={load} />
  if (!data) return <Loading />
  const o = data.overview
  return (
    <>
      <h1>Tổng quan cửa hàng</h1>
      <dl className="stats">
        <div><dt>Doanh thu đơn đã giao</dt><dd>{shortMoney(o.revenue)}</dd></div>
        <div><dt>Tổng số đơn</dt><dd>{number(o.orders)}</dd></div>
        <div className={o.pendingOrders > 0 ? 'stat-attention' : ''}>
          <dt>Đơn chờ xác nhận</dt>
          <dd><Link to="/quan-tri/don-hang?status=pending">{number(o.pendingOrders)}</Link></dd>
        </div>
        <div><dt>Khách hàng</dt><dd>{number(o.customers)}</dd></div>
        <div><dt>Đầu sách</dt><dd>{number(o.books)}</dd></div>
        <div><dt>Sách hết hàng</dt><dd>{number(o.outOfStock)}</dd></div>
      </dl>
      <RevenueChart data={data.monthly} />
      <section className="section-tight">
        <h2>Sách bán chạy nhất</h2>
        <ol className="top-books">
          {data.topBooks.map(b => (
            <li key={b.bookId}>
              <Cover book={{ id: b.bookId, title: b.title, coverUrl: b.coverUrl }} size="sm" />
              <Link to={`/sach/${b.bookId}`}>{b.title}</Link>
              <span className="muted">{number(b.sold)} cuốn</span>
              <span>{shortMoney(b.revenue)}</span>
            </li>
          ))}
        </ol>
      </section>
    </>
  )
}

const tabs = ['', 'pending', 'confirmed', 'shipping', 'delivered', 'cancelled']

export function AdminOrders() {
  const [params, setParams] = useSearchParams()
  const status = params.get('status') ?? ''
  const q = params.get('q') ?? ''
  const page = Number(params.get('page') ?? '1')
  const [search, setSearch] = useState(q)
  const [data, setData] = useState<Page<Order> | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<number | null>(null)
  const [fresh, setFresh] = useState<Set<number>>(new Set())
  const { notify } = useLive()

  const load = useCallback(() => {
    api<Page<Order>>(`/admin/orders${query({ status, q, page, pageSize: 15 })}`).then(setData).catch(e => setError(e.message))
  }, [status, q, page])
  useEffect(load, [load])

  useLiveEvent(e => {
    if (e.type === 'order.created') {
      const id = (e.data as { id: number }).id
      setFresh(s => new Set(s).add(id))
      if (page === 1 && (!status || status === 'pending') && !q) load()
    }
    if (e.type === 'order.status_changed' && data) {
      const d = e.data as { orderId: number; to: Order['status']; paymentStatus: Order['paymentStatus'] }
      setData({ ...data, items: data.items.map(o => (o.id === d.orderId ? { ...o, status: d.to, paymentStatus: d.paymentStatus } : o)) })
    }
  })

  const change = async (o: Order, next: string) => {
    setBusy(o.id)
    try {
      const updated = await api<Order>(`/admin/orders/${o.id}/status`, { method: 'PATCH', body: { status: next } })
      setData(d => (d ? { ...d, items: d.items.map(x => (x.id === o.id ? { ...x, ...updated } : x)) } : d))
    } catch (e) {
      notify({ title: `Không cập nhật được đơn ${o.code}`, body: (e as ApiError).message, tone: 'danger' })
    } finally {
      setBusy(null)
    }
  }

  const submit = (e: FormEvent) => {
    e.preventDefault()
    setParams({ ...(status ? { status } : {}), ...(search.trim() ? { q: search.trim() } : {}) })
  }

  return (
    <>
      <h1>Đơn hàng</h1>
      <div className="toolbar">
        <nav className="tabs" aria-label="Lọc theo trạng thái">
          {tabs.map(t => (
            <button key={t} type="button" className={status === t ? 'is-active' : ''} onClick={() => setParams({ ...(t ? { status: t } : {}), ...(q ? { q } : {}) })}>
              {t ? statusLabel[t] : 'Tất cả'}
            </button>
          ))}
        </nav>
        <form className="inline-search" onSubmit={submit} role="search">
          <label htmlFor="order-search" className="visually-hidden">Tìm đơn hàng</label>
          <input id="order-search" type="search" placeholder="Mã đơn, tên, email, số điện thoại" value={search} onChange={e => setSearch(e.target.value)} />
          <button type="submit" className="btn btn-quiet">Tìm</button>
        </form>
      </div>
      {error && <ErrorNote message={error} onRetry={load} />}
      {!data && !error && <Loading />}
      {data && (
        <>
          <p className="muted small">{number(data.total)} đơn</p>
          <table className="table">
            <thead>
              <tr><th>Mã đơn</th><th>Khách hàng</th><th>Ngày đặt</th><th>Tổng tiền</th><th>Thanh toán</th><th>Trạng thái</th><th>Xử lý</th></tr>
            </thead>
            <tbody>
              {data.items.map(o => (
                <tr key={o.id} className={fresh.has(o.id) ? 'is-fresh' : ''}>
                  <td data-label="Mã đơn"><span className="code">{o.code}</span></td>
                  <td data-label="Khách hàng">
                    <span>{o.shippingName}</span>
                    <span className="muted small block">{o.shippingPhone}</span>
                  </td>
                  <td data-label="Ngày đặt">{dateTime(o.createdAt)}</td>
                  <td data-label="Tổng tiền">{money(o.total)}<span className="muted small block">{o.itemCount} cuốn</span></td>
                  <td data-label="Thanh toán" className="small">{paymentLabel[o.paymentMethod]}</td>
                  <td data-label="Trạng thái"><StatusBadge status={o.status} /></td>
                  <td data-label="Xử lý">
                    <div className="row-actions">
                      {(nextStatuses[o.status] ?? []).map(n => (
                        <button key={n} type="button" className={`btn btn-sm ${n === 'cancelled' ? 'btn-ghost-danger' : 'btn-quiet'}`} disabled={busy === o.id} onClick={() => change(o, n)}>
                          {statusAction[n]}
                        </button>
                      ))}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <Pager page={data.page} totalPages={data.totalPages} onPage={p => setParams({ ...(status ? { status } : {}), ...(q ? { q } : {}), page: String(p) })} />
        </>
      )}
    </>
  )
}

interface BookForm {
  title: string
  originalTitle: string
  isbn13: string
  coverUrl: string
  price: string
  stock: string
  publicationYear: string
  language: string
  authorNames: string
  categoryIds: number[]
  description: string
}

const emptyForm: BookForm = { title: '', originalTitle: '', isbn13: '', coverUrl: '', price: '', stock: '', publicationYear: '', language: 'vi', authorNames: '', categoryIds: [], description: '' }

function toForm(b: Book): BookForm {
  return {
    title: b.title, originalTitle: b.originalTitle, isbn13: b.isbn13, coverUrl: b.coverUrl, price: String(b.price), stock: String(b.stock),
    publicationYear: b.publicationYear === null ? '' : String(b.publicationYear), language: b.language,
    authorNames: b.authors.map(a => a.name).join(', '), categoryIds: b.categories.map(c => c.id), description: b.description,
  }
}

export function AdminBooks() {
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const page = Number(params.get('page') ?? '1')
  const [search, setSearch] = useState(q)
  const [data, setData] = useState<Page<Book> | null>(null)
  const [categories, setCategories] = useState<Category[]>([])
  const [editing, setEditing] = useState<Book | 'new' | null>(null)
  const [error, setError] = useState('')
  const { notify } = useLive()

  const load = useCallback(() => {
    api<Page<Book>>(`/books${query({ q, page, pageSize: 15, sort: q ? 'popular' : 'newest' })}`).then(setData).catch(e => setError(e.message))
  }, [q, page])
  useEffect(load, [load])
  useEffect(() => {
    api<Category[]>('/categories').then(setCategories).catch(() => setCategories([]))
  }, [])

  const remove = async (b: Book) => {
    if (!window.confirm(`Xóa sách “${b.title}”?`)) return
    try {
      await api(`/admin/books/${b.id}`, { method: 'DELETE' })
      notify({ title: 'Đã xóa sách', body: b.title, tone: 'success' })
      load()
    } catch (e) {
      const err = e as ApiError
      notify({ title: 'Không xóa được sách', body: err.fields?.id ?? err.message, tone: 'danger' })
    }
  }

  return (
    <>
      <div className="admin-head">
        <h1>Sách</h1>
        <button type="button" className="btn btn-primary" onClick={() => setEditing('new')}>Thêm sách</button>
      </div>
      <form className="inline-search" role="search" onSubmit={e => { e.preventDefault(); setParams(search.trim() ? { q: search.trim() } : {}) }}>
        <label htmlFor="book-search" className="visually-hidden">Tìm sách</label>
        <input id="book-search" type="search" placeholder="Tên sách, tác giả hoặc ISBN" value={search} onChange={e => setSearch(e.target.value)} />
        <button type="submit" className="btn btn-quiet">Tìm</button>
      </form>
      {error && <ErrorNote message={error} onRetry={load} />}
      {!data && !error && <Loading />}
      {data && (
        <>
          <p className="muted small">{number(data.total)} đầu sách</p>
          <table className="table">
            <thead><tr><th>Sách</th><th>Giá</th><th>Tồn kho</th><th>Đã bán</th><th /></tr></thead>
            <tbody>
              {data.items.map(b => (
                <tr key={b.id}>
                  <td data-label="Sách">
                    <div className="book-cell">
                      <Cover book={b} size="sm" />
                      <div>
                        <Link to={`/sach/${b.id}`}>{b.title}</Link>
                        <span className="muted small block">{b.authors.map(a => a.name).join(', ')}</span>
                      </div>
                    </div>
                  </td>
                  <td data-label="Giá">{money(b.price)}</td>
                  <td data-label="Tồn kho" className={b.stock === 0 ? 'text-danger' : ''}>{b.stock === 0 ? 'Hết hàng' : number(b.stock)}</td>
                  <td data-label="Đã bán">{number(b.soldCount)}</td>
                  <td>
                    <div className="row-actions">
                      <button type="button" className="btn btn-quiet btn-sm" onClick={() => setEditing(b)}>Sửa</button>
                      <button type="button" className="btn btn-ghost-danger btn-sm" onClick={() => remove(b)}>Xóa</button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          <Pager page={data.page} totalPages={data.totalPages} onPage={p => setParams({ ...(q ? { q } : {}), page: String(p) })} />
        </>
      )}
      {editing && (
        <BookEditor
          book={editing === 'new' ? null : editing}
          categories={categories}
          onClose={() => setEditing(null)}
          onSaved={b => {
            setEditing(null)
            notify({ title: editing === 'new' ? 'Đã thêm sách' : 'Đã lưu thay đổi', body: b.title, tone: 'success' })
            load()
          }}
        />
      )}
    </>
  )
}

function BookEditor({ book, categories, onClose, onSaved }: { book: Book | null; categories: Category[]; onClose: () => void; onSaved: (b: Book) => void }) {
  const [form, setForm] = useState<BookForm>(book ? toForm(book) : emptyForm)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const set = (k: keyof BookForm) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => setForm({ ...form, [k]: e.target.value })
  const sortedCats = useMemo(() => [...categories].sort((a, b) => a.name.localeCompare(b.name, 'vi')), [categories])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    const body = {
      ...form,
      price: Number(form.price) || 0,
      stock: Number(form.stock) || 0,
      publicationYear: form.publicationYear ? Number(form.publicationYear) : null,
      authorNames: form.authorNames.split(',').map(s => s.trim()).filter(Boolean),
    }
    try {
      const saved = await api<Book>(book ? `/admin/books/${book.id}` : '/admin/books', { method: book ? 'PUT' : 'POST', body })
      onSaved(saved)
    } catch (err) {
      const e2 = err as ApiError
      setErrors(Object.keys(e2.fields).length ? e2.fields : { form: e2.message })
      setBusy(false)
    }
  }

  return (
    <div className="dialog-backdrop" onClick={onClose}>
      <form className="dialog" role="dialog" aria-modal="true" aria-labelledby="book-editor-title" onClick={e => e.stopPropagation()} onSubmit={submit} noValidate>
        <h2 id="book-editor-title">{book ? 'Sửa sách' : 'Thêm sách'}</h2>
        {errors.form && <p className="note note-danger">{errors.form}</p>}
        <Field label="Tên sách" error={errors.title}><input value={form.title} onChange={set('title')} autoFocus /></Field>
        <div className="field-row">
          <Field label="Tên gốc" error={errors.originalTitle}><input value={form.originalTitle} onChange={set('originalTitle')} /></Field>
          <Field label="Tác giả" error={errors.authorNames} hint="Nhiều tác giả cách nhau bằng dấu phẩy"><input value={form.authorNames} onChange={set('authorNames')} /></Field>
        </div>
        <div className="field-row field-row-4">
          <Field label="Giá bán (đ)" error={errors.price}><input type="number" min={1000} step={1000} value={form.price} onChange={set('price')} /></Field>
          <Field label="Tồn kho" error={errors.stock}><input type="number" min={0} value={form.stock} onChange={set('stock')} /></Field>
          <Field label="Năm xuất bản" error={errors.publicationYear}><input type="number" value={form.publicationYear} onChange={set('publicationYear')} /></Field>
          <Field label="Ngôn ngữ" error={errors.language}><input value={form.language} onChange={set('language')} /></Field>
        </div>
        <div className="field-row">
          <Field label="ISBN-13" error={errors.isbn13}><input value={form.isbn13} onChange={set('isbn13')} /></Field>
          <Field label="Ảnh bìa (URL)" error={errors.coverUrl}><input type="url" value={form.coverUrl} onChange={set('coverUrl')} /></Field>
        </div>
        <fieldset className={`chips${errors.categoryIds ? ' has-error' : ''}`}>
          <legend>Thể loại</legend>
          {sortedCats.map(c => (
            <label key={c.id} className={form.categoryIds.includes(c.id) ? 'is-on' : ''}>
              <input
                type="checkbox"
                checked={form.categoryIds.includes(c.id)}
                onChange={e => setForm({ ...form, categoryIds: e.target.checked ? [...form.categoryIds, c.id] : form.categoryIds.filter(x => x !== c.id) })}
              />
              {c.name}
            </label>
          ))}
          {errors.categoryIds && <span className="field-error">{errors.categoryIds}</span>}
        </fieldset>
        <Field label="Mô tả" error={errors.description}><textarea rows={3} value={form.description} onChange={set('description')} /></Field>
        <div className="dialog-actions">
          <button type="button" className="btn btn-quiet" onClick={onClose}>Đóng</button>
          <button type="submit" className="btn btn-primary" disabled={busy}>{busy ? 'Đang lưu…' : book ? 'Lưu thay đổi' : 'Thêm sách'}</button>
        </div>
      </form>
    </div>
  )
}
