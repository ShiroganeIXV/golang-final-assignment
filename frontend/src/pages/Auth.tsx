import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import { Field } from '../components/ui'
import { ApiError } from '../lib/api'
import { useAuth } from '../lib/store'

function useNext() {
  const [params] = useSearchParams()
  const next = params.get('tiep') ?? '/'
  return next.startsWith('/') && !next.startsWith('//') ? next : '/'
}

export function Login() {
  const { login, user } = useAuth()
  const navigate = useNavigate()
  const next = useNext()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  if (user) return <Navigate to={next} replace />

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const u = await login(email, password)
      navigate(u.role === 'admin' && next === '/' ? '/quan-tri' : next, { replace: true })
    } catch (err) {
      setError((err as ApiError).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="wrap auth">
      <form className="auth-form" onSubmit={submit} noValidate>
        <h1>Đăng nhập</h1>
        <p className="muted">Đăng nhập để đặt hàng và theo dõi đơn của bạn.</p>
        {error && <p className="note note-danger" role="alert">{error}</p>}
        <Field label="Email">
          <input type="email" autoComplete="email" value={email} onChange={e => setEmail(e.target.value)} required />
        </Field>
        <Field label="Mật khẩu">
          <input type="password" autoComplete="current-password" value={password} onChange={e => setPassword(e.target.value)} required />
        </Field>
        <button type="submit" className="btn btn-primary btn-block" disabled={busy}>{busy ? 'Đang đăng nhập…' : 'Đăng nhập'}</button>
        <p className="auth-switch">Chưa có tài khoản? <Link to={`/dang-ky?tiep=${encodeURIComponent(next)}`}>Đăng ký</Link></p>
        <div className="demo-accounts">
          <p>Tài khoản dùng thử</p>
          <button type="button" className="link-button" onClick={() => { setEmail('khachhang@sachviet.vn'); setPassword('Khach@123') }}>Khách hàng: khachhang@sachviet.vn</button>
          <button type="button" className="link-button" onClick={() => { setEmail('admin@sachviet.vn'); setPassword('Admin@123') }}>Quản trị: admin@sachviet.vn</button>
        </div>
      </form>
    </div>
  )
}

export function Register() {
  const { register, user } = useAuth()
  const navigate = useNavigate()
  const next = useNext()
  const [form, setForm] = useState({ fullName: '', email: '', phone: '', password: '' })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)

  if (user) return <Navigate to={next} replace />

  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.value })

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true)
    setErrors({})
    try {
      await register(form)
      navigate(next, { replace: true })
    } catch (err) {
      const e2 = err as ApiError
      setErrors(Object.keys(e2.fields).length ? e2.fields : { form: e2.message })
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="wrap auth">
      <form className="auth-form" onSubmit={submit} noValidate>
        <h1>Tạo tài khoản</h1>
        {errors.form && <p className="note note-danger" role="alert">{errors.form}</p>}
        <Field label="Họ và tên" error={errors.fullName}>
          <input autoComplete="name" value={form.fullName} onChange={set('fullName')} />
        </Field>
        <Field label="Email" error={errors.email}>
          <input type="email" autoComplete="email" value={form.email} onChange={set('email')} />
        </Field>
        <Field label="Số điện thoại" error={errors.phone} hint="Không bắt buộc, dùng để điền sẵn khi giao hàng">
          <input type="tel" autoComplete="tel" value={form.phone} onChange={set('phone')} />
        </Field>
        <Field label="Mật khẩu" error={errors.password} hint="Ít nhất 8 ký tự">
          <input type="password" autoComplete="new-password" value={form.password} onChange={set('password')} />
        </Field>
        <button type="submit" className="btn btn-primary btn-block" disabled={busy}>{busy ? 'Đang tạo tài khoản…' : 'Tạo tài khoản'}</button>
        <p className="auth-switch">Đã có tài khoản? <Link to={`/dang-nhap?tiep=${encodeURIComponent(next)}`}>Đăng nhập</Link></p>
      </form>
    </div>
  )
}
