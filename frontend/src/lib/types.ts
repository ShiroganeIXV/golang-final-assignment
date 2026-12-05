export interface AuthorRef { id: number; name: string; slug: string }
export interface CategoryRef { id: number; name: string; slug: string }

export interface Book {
  id: number
  title: string
  originalTitle: string
  slug: string
  isbn13: string
  description: string
  coverUrl: string
  price: number
  stock: number
  publicationYear: number | null
  language: string
  averageRating: number
  ratingsCount: number
  soldCount: number
  authors: AuthorRef[]
  categories: CategoryRef[]
}

export interface Page<T> {
  items: T[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

export interface Category { id: number; name: string; slug: string; description: string; bookCount: number }

export interface User { id: number; fullName: string; email: string; phone: string; address: string; role: 'customer' | 'admin'; createdAt: string }

export interface AuthResult { token: string; expiresAt: string; user: User }

export interface Review { id: number; bookId: number; userId: number; userName: string; rating: number; comment: string; createdAt: string }

export interface ReviewPage extends Page<Review> {
  summary: { average: number; count: number; distribution: number[] }
}

export interface CartItem { bookId: number; title: string; slug: string; coverUrl: string; price: number; stock: number; quantity: number }

export interface Cart { items: CartItem[]; subtotal: number; shippingFee: number; total: number }

export type OrderStatus = 'pending' | 'confirmed' | 'shipping' | 'delivered' | 'cancelled'
export type PaymentMethod = 'cod' | 'bank_transfer' | 'vnpay'

export interface OrderItem { bookId: number; title: string; coverUrl: string; unitPrice: number; quantity: number; lineTotal: number }

export interface Order {
  id: number
  code: string
  userId: number
  customerName: string
  customerEmail: string
  status: OrderStatus
  paymentMethod: PaymentMethod
  paymentStatus: 'unpaid' | 'paid' | 'refunded'
  shippingName: string
  shippingPhone: string
  shippingAddress: string
  subtotal: number
  shippingFee: number
  total: number
  note: string
  itemCount: number
  items?: OrderItem[]
  createdAt: string
  updatedAt: string
}

export interface Dashboard {
  overview: { revenue: number; orders: number; pendingOrders: number; customers: number; books: number; outOfStock: number }
  monthly: { month: string; revenue: number; orders: number }[]
  topBooks: { bookId: number; title: string; coverUrl: string; sold: number; revenue: number }[]
}

export interface LiveEvent {
  type: 'welcome' | 'order.created' | 'order.status_changed' | 'book.stock_changed'
  userId: number
  data: Record<string, unknown>
  createdAt: string
}
