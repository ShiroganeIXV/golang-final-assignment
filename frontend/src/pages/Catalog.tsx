import { useEffect, useState, type ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { BookItem, ErrorNote, Loading, Pager } from '../components/ui'
import { api, query } from '../lib/api'
import { number } from '../lib/format'
import type { Book, Category, Page } from '../lib/types'

const sorts: [string, string][] = [
  ['popular', 'Nhiều người đọc'],
  ['bestseller', 'Bán chạy'],
  ['rating', 'Điểm đánh giá'],
  ['newest', 'Mới lên kệ'],
  ['price_asc', 'Giá thấp đến cao'],
  ['price_desc', 'Giá cao đến thấp'],
  ['title', 'Tên A-Z'],
]

const priceRanges: [string, string, string][] = [
  ['', '', 'Mọi mức giá'],
  ['', '100000', 'Dưới 100.000đ'],
  ['100000', '200000', '100.000đ - 200.000đ'],
  ['200000', '300000', '200.000đ - 300.000đ'],
  ['300000', '', 'Từ 300.000đ'],
]

export default function Catalog() {
  const [params, setParams] = useSearchParams()
  const [categories, setCategories] = useState<Category[]>([])
  const [result, setResult] = useState<Page<Book> | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const q = params.get('q') ?? ''
  const category = params.get('category') ?? ''
  const author = params.get('author') ?? ''
  const sort = params.get('sort') ?? 'popular'
  const minPrice = params.get('minPrice') ?? ''
  const maxPrice = params.get('maxPrice') ?? ''
  const minRating = params.get('minRating') ?? ''
  const inStock = params.get('inStock') === 'true'
  const page = Number(params.get('page') ?? '1')

  useEffect(() => {
    api<Category[]>('/categories').then(setCategories).catch(() => setCategories([]))
  }, [])

  useEffect(() => {
    const ctrl = new AbortController()
    setLoading(true)
    setError('')
    api<Page<Book>>(`/books${query({ q, category, author, sort, minPrice, maxPrice, minRating, inStock, page, pageSize: 24 })}`, { signal: ctrl.signal })
      .then(r => {
        setResult(r)
        setLoading(false)
      })
      .catch(e => {
        if (e.name === 'AbortError') return
        setError(e.message)
        setLoading(false)
      })
    return () => ctrl.abort()
  }, [q, category, author, sort, minPrice, maxPrice, minRating, inStock, page])

  const update = (patch: Record<string, string>) => {
    const next = new URLSearchParams(params)
    for (const [k, v] of Object.entries(patch)) {
      if (v) next.set(k, v)
      else next.delete(k)
    }
    if (!('page' in patch)) next.delete('page')
    setParams(next)
  }

  const currentCategory = categories.find(c => String(c.id) === category)
  const authorName = author && result?.items[0]?.authors.find(a => String(a.id) === author)?.name
  const heading = q ? `Kết quả cho “${q}”` : authorName ? `Sách của ${authorName}` : currentCategory ? currentCategory.name : 'Tất cả sách'
  const priceKey = `${minPrice}-${maxPrice}`

  return (
    <div className="wrap catalog">
      <aside className="filters" aria-label="Bộ lọc">
        <FilterGroup title="Thể loại">
          <ul className="filter-list">
            <li>
              <button type="button" className={!category ? 'is-active' : ''} onClick={() => update({ category: '' })}>Tất cả</button>
            </li>
            {categories.map(c => (
              <li key={c.id}>
                <button type="button" className={String(c.id) === category ? 'is-active' : ''} onClick={() => update({ category: String(c.id) })}>
                  <span>{c.name}</span>
                  <span className="muted">{number(c.bookCount)}</span>
                </button>
              </li>
            ))}
          </ul>
        </FilterGroup>
        <FilterGroup title="Giá">
          {priceRanges.map(([min, max, label]) => (
            <label key={label} className="radio">
              <input type="radio" name="price" checked={priceKey === `${min}-${max}`} onChange={() => update({ minPrice: min, maxPrice: max })} />
              {label}
            </label>
          ))}
        </FilterGroup>
        <FilterGroup title="Đánh giá">
          {[['', 'Tất cả'], ['4.5', 'Từ 4,5 sao'], ['4', 'Từ 4 sao'], ['3.5', 'Từ 3,5 sao']].map(([v, label]) => (
            <label key={label} className="radio">
              <input type="radio" name="rating" checked={minRating === v} onChange={() => update({ minRating: v })} />
              {label}
            </label>
          ))}
        </FilterGroup>
        <label className="checkbox">
          <input type="checkbox" checked={inStock} onChange={e => update({ inStock: e.target.checked ? 'true' : '' })} />
          Chỉ hiện sách còn hàng
        </label>
      </aside>

      <section className="catalog-main">
        <div className="catalog-head">
          <div>
            <h1>{heading}</h1>
            {result && <p className="muted">{number(result.total)} đầu sách</p>}
          </div>
          <label className="sort">
            <span>Sắp xếp</span>
            <select value={sort} onChange={e => update({ sort: e.target.value })}>
              {sorts.map(([v, label]) => <option key={v} value={v}>{label}</option>)}
            </select>
          </label>
        </div>
        {currentCategory && !q && <p className="catalog-desc">{currentCategory.description}</p>}
        {error && <ErrorNote message={error} />}
        {loading && !result && <Loading />}
        {result && result.items.length === 0 && (
          <div className="empty">
            <p>Không có sách nào khớp với bộ lọc hiện tại.</p>
            <Link to="/sach" className="btn btn-quiet">Bỏ tất cả bộ lọc</Link>
          </div>
        )}
        {result && result.items.length > 0 && (
          <>
            <div className={`book-grid${loading ? ' is-loading' : ''}`}>
              {result.items.map(b => <BookItem key={b.id} book={b} />)}
            </div>
            <Pager page={result.page} totalPages={result.totalPages} onPage={p => update({ page: String(p) })} />
          </>
        )}
      </section>
    </div>
  )
}

function FilterGroup({ title, children }: { title: string; children: ReactNode }) {
  return (
    <fieldset className="filter-group">
      <legend>{title}</legend>
      {children}
    </fieldset>
  )
}
