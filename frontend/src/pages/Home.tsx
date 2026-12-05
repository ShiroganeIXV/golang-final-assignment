import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { BookItem, Cover, ErrorNote, Loading } from '../components/ui'
import { api } from '../lib/api'
import { cleanTitle, number } from '../lib/format'
import type { Book, Category, Page } from '../lib/types'

interface HomeData {
  shelf: Book[]
  bestsellers: Book[]
  topRated: Book[]
  categories: Category[]
  total: number
}

export default function Home() {
  const [data, setData] = useState<HomeData | null>(null)
  const [error, setError] = useState('')

  const load = () => {
    setError('')
    Promise.all([
      api<Page<Book>>('/books?sort=popular&pageSize=14'),
      api<Page<Book>>('/books?sort=bestseller&pageSize=12'),
      api<Page<Book>>('/books?sort=rating&minRating=4.3&pageSize=12&inStock=true'),
      api<Category[]>('/categories'),
    ])
      .then(([shelf, best, rated, cats]) => setData({ shelf: shelf.items, bestsellers: best.items, topRated: rated.items, categories: cats, total: shelf.total }))
      .catch(e => setError(e.message))
  }
  useEffect(load, [])

  if (error) return <div className="wrap section"><ErrorNote message={error} onRetry={load} /></div>
  if (!data) return <div className="wrap section"><Loading label="Đang xếp sách lên kệ" /></div>

  const lead = data.shelf[0]
  return (
    <>
      <section className="hero">
        <div className="wrap hero-grid">
          <div className="hero-copy">
            <h1>Tìm cuốn sách tiếp theo của bạn trong {number(data.total)} đầu sách</h1>
            <p className="hero-lede">Văn học, kỹ năng, thiếu nhi, khoa học. Giá niêm yết rõ, còn bao nhiêu cuốn trong kho hiện ngay trên trang, đơn hàng cập nhật trạng thái theo thời gian thực.</p>
            <div className="hero-actions">
              <Link to="/sach?sort=bestseller" className="btn btn-primary">Xem sách bán chạy</Link>
              <Link to="/the-loai" className="btn btn-quiet">Duyệt theo thể loại</Link>
            </div>
          </div>
          {lead && (
            <Link to={`/sach/${lead.id}`} className="hero-pick">
              <span className="hero-pick-label">Được đọc nhiều nhất</span>
              <span className="hero-pick-title">{cleanTitle(lead.title).main}</span>
              <span className="hero-pick-author">{lead.authors[0]?.name}</span>
            </Link>
          )}
        </div>
        <div className="shelf" aria-label="Kệ sách nổi bật">
          <div className="shelf-row">
            {data.shelf.map(b => (
              <Link key={b.id} to={`/sach/${b.id}`} className="shelf-book" title={b.title}>
                <Cover book={b} size="shelf" />
              </Link>
            ))}
          </div>
          <div className="shelf-board" aria-hidden="true" />
        </div>
      </section>

      <section className="wrap section">
        <div className="section-head">
          <h2>Bán chạy tại Sách Việt</h2>
          <Link to="/sach?sort=bestseller">Xem tất cả</Link>
        </div>
        <div className="book-grid">
          {data.bestsellers.map(b => <BookItem key={b.id} book={b} />)}
        </div>
      </section>

      <section className="wrap section">
        <div className="section-head">
          <h2>Độc giả chấm từ 4,3 sao trở lên</h2>
          <Link to="/sach?sort=rating&minRating=4.3">Xem tất cả</Link>
        </div>
        <div className="book-grid">
          {data.topRated.map(b => <BookItem key={b.id} book={b} />)}
        </div>
      </section>

      <section className="wrap section">
        <div className="section-head">
          <h2>Thể loại</h2>
          <Link to="/the-loai">Mô tả từng thể loại</Link>
        </div>
        <ul className="category-index">
          {data.categories.map(c => (
            <li key={c.id}>
              <Link to={`/sach?category=${c.id}`}>
                <span>{c.name}</span>
                <span className="muted">{number(c.bookCount)}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </>
  )
}
