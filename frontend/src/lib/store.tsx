import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { api, tokenStore } from './api'
import { statusLabel } from './format'
import type { AuthResult, Cart, LiveEvent, User } from './types'

interface AuthState {
  user: User | null
  ready: boolean
  login: (email: string, password: string) => Promise<User>
  register: (input: { fullName: string; email: string; password: string; phone: string }) => Promise<User>
  logout: () => void
  setUser: (u: User) => void
}

const AuthContext = createContext<AuthState | null>(null)

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth ngoài AuthProvider')
  return ctx
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    if (!tokenStore.get()) {
      setReady(true)
      return
    }
    api<User>('/me')
      .then(setUser)
      .catch(() => tokenStore.clear())
      .finally(() => setReady(true))
  }, [])

  const accept = useCallback((res: AuthResult) => {
    tokenStore.set(res.token)
    setUser(res.user)
    return res.user
  }, [])

  const value = useMemo<AuthState>(() => ({
    user,
    ready,
    login: (email, password) => api<AuthResult>('/auth/login', { method: 'POST', body: { email, password } }).then(accept),
    register: input => api<AuthResult>('/auth/register', { method: 'POST', body: input }).then(accept),
    logout: () => {
      tokenStore.clear()
      setUser(null)
    },
    setUser,
  }), [user, ready, accept])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

const emptyCart: Cart = { items: [], subtotal: 0, shippingFee: 0, total: 0 }

interface CartState {
  cart: Cart
  count: number
  refresh: () => Promise<void>
  add: (bookId: number, quantity?: number) => Promise<Cart>
  setQuantity: (bookId: number, quantity: number) => Promise<Cart>
  remove: (bookId: number) => Promise<Cart>
}

const CartContext = createContext<CartState | null>(null)

export function useCart(): CartState {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart ngoài CartProvider')
  return ctx
}

export function CartProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const [cart, setCart] = useState<Cart>(emptyCart)

  const refresh = useCallback(async () => {
    if (!user) {
      setCart(emptyCart)
      return
    }
    setCart(await api<Cart>('/cart'))
  }, [user])

  useEffect(() => {
    refresh().catch(() => setCart(emptyCart))
  }, [refresh])

  const value = useMemo<CartState>(() => {
    const apply = (c: Cart) => {
      setCart(c)
      return c
    }
    return {
      cart,
      count: cart.items.reduce((n, i) => n + i.quantity, 0),
      refresh,
      add: (bookId, quantity = 1) => api<Cart>('/cart/items', { method: 'POST', body: { bookId, quantity } }).then(apply),
      setQuantity: (bookId, quantity) => api<Cart>(`/cart/items/${bookId}`, { method: 'PUT', body: { quantity } }).then(apply),
      remove: bookId => api<Cart>(`/cart/items/${bookId}`, { method: 'DELETE' }).then(apply),
    }
  }, [cart, refresh])

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

export interface Toast { id: number; title: string; body: string; tone: 'info' | 'success' | 'danger' }

interface LiveState {
  connected: boolean
  toasts: Toast[]
  notify: (t: Omit<Toast, 'id'>) => void
  dismiss: (id: number) => void
  subscribe: (fn: (e: LiveEvent) => void) => () => void
}

const LiveContext = createContext<LiveState | null>(null)

export function useLive(): LiveState {
  const ctx = useContext(LiveContext)
  if (!ctx) throw new Error('useLive ngoài LiveProvider')
  return ctx
}

export function useLiveEvent(fn: (e: LiveEvent) => void) {
  const { subscribe } = useLive()
  const ref = useRef(fn)
  ref.current = fn
  useEffect(() => subscribe(e => ref.current(e)), [subscribe])
}

export function LiveProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  const [connected, setConnected] = useState(false)
  const [toasts, setToasts] = useState<Toast[]>([])
  const listeners = useRef(new Set<(e: LiveEvent) => void>())
  const seq = useRef(0)

  const notify = useCallback((t: Omit<Toast, 'id'>) => {
    const id = ++seq.current
    setToasts(list => [...list.slice(-3), { ...t, id }])
    window.setTimeout(() => setToasts(list => list.filter(x => x.id !== id)), 6000)
  }, [])

  const dismiss = useCallback((id: number) => setToasts(list => list.filter(x => x.id !== id)), [])

  const subscribe = useCallback((fn: (e: LiveEvent) => void) => {
    listeners.current.add(fn)
    return () => {
      listeners.current.delete(fn)
    }
  }, [])

  useEffect(() => {
    let socket: WebSocket | null = null
    let retry = 0
    let timer = 0
    let closed = false
    const connect = () => {
      const token = tokenStore.get()
      const proto = location.protocol === 'https:' ? 'wss' : 'ws'
      const base = import.meta.env.VITE_WS_URL || `${proto}://${location.host}/ws`
      socket = new WebSocket(`${base}${user && token ? `?token=${encodeURIComponent(token)}` : ''}`)
      socket.onopen = () => {
        retry = 0
        setConnected(true)
      }
      socket.onmessage = msg => {
        const e = JSON.parse(msg.data) as LiveEvent
        listeners.current.forEach(fn => fn(e))
        if (!user) return
        if (e.type === 'order.status_changed') {
          const d = e.data as { code: string; to: string }
          const mine = e.userId === user.id
          notify({
            title: mine ? `Đơn ${d.code} ${statusLabel[d.to].toLowerCase()}` : `Đơn ${d.code} chuyển sang ${statusLabel[d.to].toLowerCase()}`,
            body: mine ? 'Trạng thái đơn hàng của bạn vừa được cập nhật.' : 'Cập nhật từ trang quản trị.',
            tone: d.to === 'cancelled' ? 'danger' : 'success',
          })
        }
        if (e.type === 'order.created' && user.role === 'admin' && e.userId !== user.id) {
          const d = e.data as { code: string; customerName: string; total: number }
          notify({ title: `Đơn mới ${d.code}`, body: `${d.customerName} vừa đặt hàng.`, tone: 'info' })
        }
      }
      socket.onclose = () => {
        setConnected(false)
        if (closed) return
        retry = Math.min(retry + 1, 5)
        timer = window.setTimeout(connect, 1000 * retry)
      }
    }
    connect()
    return () => {
      closed = true
      window.clearTimeout(timer)
      socket?.close()
    }
  }, [user, notify])

  const value = useMemo(() => ({ connected, toasts, notify, dismiss, subscribe }), [connected, toasts, notify, dismiss, subscribe])
  return <LiveContext.Provider value={value}>{children}</LiveContext.Provider>
}
