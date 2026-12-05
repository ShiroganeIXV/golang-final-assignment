import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { BookItem, Cover, ErrorNote, Field, Loading, Pager, Stars } from '../components/ui'
import { api, ApiError } from '../lib/api'
import { cleanTitle, date, money, number } from '../lib/format'
import { useAuth, useCart, useLive, useLiveEvent } from '../lib/store'
import type { Book, Review, ReviewPage } from '../lib/types'

const languageNames: Record<string, string> = { en: 'Tiếng Anh', vi: 'Tiếng Việt', fre: 'Tiếng Pháp', spa: 'Tiếng Tây Ban Nha', ger: 'Tiếng Đức', ara: 'Tiếng Ả Rập' }

export default function BookDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { user, ready } = useAuth()
  const { add } = useCart()
  const { notify } = useLive()
  const [book, setBook] = useState<Book | null>(null)
  const [related, setRelated] = useState<Book[]>([])
  const [error, setError] = useState('')
  const [qty, setQty] = useState(1)
  const [adding, setAdding] = useState(false)

  useEffect(() => {
    setBook(null)
    setError('')
    setQty(1)
    api<Book>(`/books/${id}`).then(setBook).catch(e => setError(e.status === 404 ? 'Không tìm thấy cuốn sách này. Có thể sách đã ngừng kinh doanh.' : e.message))
    api<Book[]>(`/books/${id}/related`).then(setRelated).catch(() => setRelated([]))
  }, [id])

  useLiveEvent(e => {
    if (e.type !== 'book.stock_changed' || !book) return
    const d = e.data as { bookId: number; delta: number }
    if (d.bookId === book.id) setBook({ ...book, stock: Math.max(0, book.stock + d.delta) })
  })

  if (error) return <div className="wrap section"><ErrorNote message={error} /></div>
  if (!book) return <div className="wrap section"><Loading /></div>

  const { main, series } = cleanTitle(book.title)
  const addToCart = async () => {
    if (!user) {
      navigate(`/dang-nhap?tiep=/sach/${book.id}`)
      return
    }
    setAdding(true)
    try {
      await add(book.id, qty)
      notify({ title: 'Đã thêm vào giỏ hàng', body: `${qty} cuốn “${main}”.`, tone: 'success' })
    } catch (e) {
      const err = e as ApiError
      notify({ title: 'Chưa thêm được vào giỏ', body: err.fields?.quantity ?? err.message, tone: 'danger' })
    } finally {
      setAdding(false)
    }
  }

  return (
    <>
      <div className="wrap section book-detail">
        <nav className="crumbs" aria-label="Đường dẫn">
          <Link to="/sach">Sách</Link>
          {book.categories[0] && <Link to={`/sach?category=${book.categories[0].id}`}>{book.categories[0].name}</Link>}
        </nav>
        <div className="book-detail-grid">
          <div className="book-detail-cover">
            <Cover book={book} size="lg" />
          </div>
          <div className="book-detail-info">
            <h1>{main}</h1>
            {series && <p className="book-series">{series}</p>}
            <p className="book-authors">
              {book.authors.map((a, i) => (
                <span key={a.id}>
                  {i > 0 && ', '}
                  <Link to={`/sach?author=${a.id}`}>{a.name}</Link>
                </span>
              ))}
            </p>
            <Stars value={book.averageRating} count={book.ratingsCount} />
            <p className="book-price">{money(book.price)}</p>
            <p className={`stock${book.stock === 0 ? ' stock-out' : book.stock < 10 ? ' stock-low' : ''}`}>
              {book.stock === 0 ? 'Hết hàng' : book.stock < 10 ? `Chỉ còn ${book.stock} cuốn` : `Còn ${number(book.stock)} cuốn trong kho`}
            </p>
            <div className="buy">
              <label className="qty">
                <span className="visually-hidden">Số lượng</span>
                <button type="button" aria-label="Giảm" onClick={() => setQty(q => Math.max(1, q - 1))} disabled={qty <= 1}>−</button>
                <input type="number" min={1} max={Math.max(1, book.stock)} value={qty} onChange={e => setQty(Math.max(1, Math.min(99, Number(e.target.value) || 1)))} />
                <button type="button" aria-label="Tăng" onClick={() => setQty(q => Math.min(book.stock, q + 1))} disabled={qty >= book.stock}>+</button>
              </label>
              <button type="button" className="btn btn-primary btn-lg" disabled={book.stock === 0 || adding || !ready} onClick={addToCart}>
                {adding ? 'Đang thêm…' : 'Thêm vào giỏ'}
              </button>
            </div>
            <p className="muted small">Miễn phí giao hàng cho đơn từ 300.000đ. Đơn dưới mức này phí 30.000đ.</p>
            <dl className="specs">
              {book.originalTitle && book.originalTitle !== main && (<><dt>Tên gốc</dt><dd>{book.originalTitle}</dd></>)}
              {book.publicationYear !== null && (<><dt>Năm xuất bản</dt><dd>{book.publicationYear < 0 ? `${-book.publicationYear} TCN` : book.publicationYear}</dd></>)}
              <dt>Ngôn ngữ</dt><dd>{languageNames[book.language] ?? book.language}</dd>
              {book.isbn13 && (<><dt>ISBN-13</dt><dd>{book.isbn13}</dd></>)}
              <dt>Thể loại</dt>
              <dd>{book.categories.map((c, i) => <span key={c.id}>{i > 0 && ', '}<Link to={`/sach?category=${c.id}`}>{c.name}</Link></span>)}</dd>
              <dt>Đã bán</dt><dd>{number(book.soldCount)} cuốn</dd>
            </dl>
            <p className="book-desc">{book.description}</p>
          </div>
        </div>
      </div>

      <Reviews bookId={book.id} />

      {related.length > 0 && (
        <section className="wrap section">
          <div className="section-head"><h2>Cùng thể loại</h2></div>
          <div className="book-grid">{related.map(b => <BookItem key={b.id} book={b} />)}</div>
        </section>
      )}
    </>
  )
}

function Reviews({ bookId }: { bookId: number }) {
  const { user } = useAuth()
  const [page, setPage] = useState(1)
  const [data, setData] = useState<ReviewPage | null>(null)
  const [rating, setRating] = useState(5)
  const [comment, setComment] = useState('')
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [saved, setSaved] = useState('')

  const load = useCallback(() => {
    api<ReviewPage>(`/books/${bookId}/reviews?page=${page}&pageSize=6`).then(setData).catch(() => setData(null))
  }, [bookId, page])
  useEffect(load, [load])

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setErrors({})
    setSaved('')
    try {
      await api<Review>(`/books/${bookId}/reviews`, { method: 'POST', body: { rating, comment } })
      setComment('')
      setSaved('Đã đăng đánh giá của bạn.')
      setPage(1)
      load()
    } catch (err) {
      const e2 = err as ApiError
      setErrors(Object.keys(e2.fields).length ? e2.fields : { comment: e2.message })
    }
  }

  const max = data ? Math.max(1, ...data.summary.distribution) : 1
  return (
    <section className="wrap section reviews" aria-labelledby="reviews-title">
      <div className="section-head"><h2 id="reviews-title">Đánh giá từ khách mua tại Sách Việt</h2></div>
      <div className="reviews-grid">
        <div className="reviews-summary">
          {data && data.summary.count > 0 ? (
            <>
              <p className="reviews-average">{data.summary.average.toFixed(1)}<span>/5</span></p>
              <p className="muted">{data.summary.count} đánh giá</p>
              <ul className="dist">
                {[5, 4, 3, 2, 1].map(s => (
                  <li key={s}>
                    <span>{s} sao</span>
                    <span className="dist-bar"><span style={{ width: `${(data.summary.distribution[s - 1] / max) * 100}%` }} /></span>
                    <span className="muted">{data.summary.distribution[s - 1]}</span>
                  </li>
                ))}
              </ul>
            </>
          ) : (
            <p className="muted">Chưa có đánh giá nào. Hãy là người đầu tiên.</p>
          )}
          {user ? (
            <form className="review-form" onSubmit={submit}>
              <fieldset className="rating-input">
                <legend>Bạn chấm mấy sao?</legend>
                {[1, 2, 3, 4, 5].map(s => (
                  <label key={s} className={s <= rating ? 'is-on' : ''}>
                    <input type="radio" name="rating" value={s} checked={rating === s} onChange={() => setRating(s)} />
                    <span aria-hidden="true">★</span>
                    <span className="visually-hidden">{s} sao</span>
                  </label>
                ))}
              </fieldset>
              <Field label="Nhận xét" error={errors.comment ?? errors.rating}>
                <textarea rows={3} value={comment} onChange={e => setComment(e.target.value)} placeholder="Điều bạn thích hoặc chưa thích ở cuốn sách" />
              </Field>
              {saved && <p className="note note-success">{saved}</p>}
              <button type="submit" className="btn btn-primary">Đăng đánh giá</button>
            </form>
          ) : (
            <p><Link to={`/dang-nhap?tiep=/sach/${bookId}`}>Đăng nhập</Link> để viết đánh giá.</p>
          )}
        </div>
        <div>
          {data?.items.map(r => (
            <article key={r.id} className="review">
              <header>
                <strong>{r.userName}</strong>
                <span className="review-stars" aria-label={`${r.rating} sao`}>{'★'.repeat(r.rating)}<span>{'★'.repeat(5 - r.rating)}</span></span>
                <time className="muted small" dateTime={r.createdAt}>{date(r.createdAt)}</time>
              </header>
              <p>{r.comment}</p>
            </article>
          ))}
          {data && <Pager page={data.page} totalPages={data.totalPages} onPage={setPage} />}
        </div>
      </div>
    </section>
  )
}
