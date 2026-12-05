import { useState, type ReactNode } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import { authorNames, cleanTitle, money, statusLabel } from '../lib/format'
import { useAuth } from '../lib/store'
import type { Book } from '../lib/types'

const coverTones = ['#9A3412', '#0F766E', '#1F2328', '#7C5A2E', '#3F5468']

export function Cover({ book, size = 'md' }: { book: Pick<Book, 'id' | 'title' | 'coverUrl'> & { authors?: Book['authors'] }; size?: 'sm' | 'md' | 'lg' | 'shelf' }) {
  const [failed, setFailed] = useState(!book.coverUrl)
  const { main } = cleanTitle(book.title)
  if (failed) {
    return (
      <div className={`cover cover-${size} cover-fallback`} style={{ background: coverTones[book.id % coverTones.length] }} role="img" aria-label={`Bìa sách ${book.title}`}>
        <span className="cover-fallback-title">{main}</span>
        {book.authors && book.authors[0] && <span className="cover-fallback-author">{book.authors[0].name}</span>}
      </div>
    )
  }
  return (
    <img
      className={`cover cover-${size}`}
      src={book.coverUrl}
      alt={`Bìa sách ${book.title}`}
      loading="lazy"
      onError={() => setFailed(true)}
      onLoad={e => {
        if (e.currentTarget.naturalWidth < 20) setFailed(true)
      }}
    />
  )
}

export function Stars({ value, count }: { value: number; count?: number }) {
  const full = Math.round(value * 2) / 2
  return (
    <span className="stars" aria-label={`${value.toFixed(2)} trên 5 sao`}>
      <span className="stars-track" aria-hidden="true">
        <span className="stars-fill" style={{ width: `${(full / 5) * 100}%` }} />
      </span>
      <span className="stars-value">{value.toFixed(1)}</span>
      {count !== undefined && <span className="stars-count">({count.toLocaleString('vi-VN')})</span>}
    </span>
  )
}

export function BookItem({ book }: { book: Book }) {
  const { main, series } = cleanTitle(book.title)
  return (
    <article className="book-item">
      <Link to={`/sach/${book.id}`} className="book-item-cover" aria-label={book.title}>
        <Cover book={book} />
        {book.stock === 0 && <span className="tag tag-out">Hết hàng</span>}
      </Link>
      <div className="book-item-body">
        <h3 className="book-item-title">
          <Link to={`/sach/${book.id}`}>{main}</Link>
        </h3>
        {series && <p className="book-item-series">{series}</p>}
        <p className="book-item-author">{authorNames(book.authors, 1)}</p>
        <Stars value={book.averageRating} />
        <p className="book-item-price">{money(book.price)}</p>
      </div>
    </article>
  )
}

export function Pager({ page, totalPages, onPage }: { page: number; totalPages: number; onPage: (p: number) => void }) {
  if (totalPages <= 1) return null
  const pages = new Set([1, page - 1, page, page + 1, totalPages].filter(p => p >= 1 && p <= totalPages))
  const sorted = [...pages].sort((a, b) => a - b)
  return (
    <nav className="pager" aria-label="Phân trang">
      <button type="button" disabled={page <= 1} onClick={() => onPage(page - 1)}>Trang trước</button>
      {sorted.map((p, i) => (
        <span key={p} className="pager-group">
          {i > 0 && p - sorted[i - 1] > 1 && <span className="pager-gap">…</span>}
          <button type="button" className={p === page ? 'is-current' : ''} aria-current={p === page ? 'page' : undefined} onClick={() => onPage(p)}>{p}</button>
        </span>
      ))}
      <button type="button" disabled={page >= totalPages} onClick={() => onPage(page + 1)}>Trang sau</button>
    </nav>
  )
}

export function StatusBadge({ status }: { status: string }) {
  return <span className={`status status-${status}`}>{statusLabel[status] ?? status}</span>
}

export function Field({ label, error, children, hint }: { label: string; error?: string; hint?: string; children: ReactNode }) {
  return (
    <label className={`field${error ? ' has-error' : ''}`}>
      <span className="field-label">{label}</span>
      {children}
      {error ? <span className="field-error">{error}</span> : hint ? <span className="field-hint">{hint}</span> : null}
    </label>
  )
}

export function Loading({ label = 'Đang tải' }: { label?: string }) {
  return <p className="loading" role="status">{label}…</p>
}

export function ErrorNote({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="note note-danger" role="alert">
      <p>{message}</p>
      {onRetry && <button type="button" className="btn btn-quiet" onClick={onRetry}>Thử lại</button>}
    </div>
  )
}

export function RequireAuth({ admin, children }: { admin?: boolean; children: ReactNode }) {
  const { user, ready } = useAuth()
  const location = useLocation()
  if (!ready) return <Loading />
  if (!user) return <Navigate to={`/dang-nhap?tiep=${encodeURIComponent(location.pathname + location.search)}`} replace />
  if (admin && user.role !== 'admin') return <Navigate to="/" replace />
  return <>{children}</>
}
