import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ErrorNote, Loading } from '../components/ui'
import { api } from '../lib/api'
import { number } from '../lib/format'
import type { Category } from '../lib/types'

export default function Categories() {
  const [cats, setCats] = useState<Category[] | null>(null)
  const [error, setError] = useState('')
  useEffect(() => {
    api<Category[]>('/categories').then(setCats).catch(e => setError(e.message))
  }, [])
  if (error) return <div className="wrap section"><ErrorNote message={error} /></div>
  if (!cats) return <div className="wrap section"><Loading /></div>
  return (
    <div className="wrap section">
      <h1>Thể loại</h1>
      <p className="muted">Một cuốn sách có thể thuộc nhiều thể loại, nên tổng số đầu sách bên dưới lớn hơn số sách trong kho.</p>
      <dl className="category-list">
        {cats.map(c => (
          <div key={c.id}>
            <dt><Link to={`/sach?category=${c.id}`}>{c.name}</Link><span className="muted">{number(c.bookCount)} đầu sách</span></dt>
            <dd>{c.description}</dd>
          </div>
        ))}
      </dl>
    </div>
  )
}

export function NotFound() {
  return (
    <div className="wrap section empty">
      <h1>Không có trang này</h1>
      <p className="muted">Đường dẫn có thể đã thay đổi. Thử tìm sách bằng ô tìm kiếm phía trên.</p>
      <Link to="/" className="btn btn-primary">Về trang chủ</Link>
    </div>
  )
}
