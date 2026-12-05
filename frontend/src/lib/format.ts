const vnd = new Intl.NumberFormat('vi-VN')

export const money = (n: number) => `${vnd.format(n)}đ`
export const number = (n: number) => vnd.format(n)

export function shortMoney(n: number): string {
  if (n >= 1e9) return `${(n / 1e9).toLocaleString('vi-VN', { maximumFractionDigits: 2 })} tỷ`
  if (n >= 1e6) return `${(n / 1e6).toLocaleString('vi-VN', { maximumFractionDigits: 1 })} triệu`
  return money(n)
}

export function dateTime(iso: string): string {
  return new Date(iso).toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit', year: 'numeric' })
}

export function date(iso: string): string {
  return new Date(iso).toLocaleDateString('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

export const statusLabel: Record<string, string> = {
  pending: 'Chờ xác nhận',
  confirmed: 'Đã xác nhận',
  shipping: 'Đang giao',
  delivered: 'Đã giao',
  cancelled: 'Đã hủy',
}

export const paymentLabel: Record<string, string> = {
  cod: 'Thanh toán khi nhận hàng',
  bank_transfer: 'Chuyển khoản ngân hàng',
  vnpay: 'VNPay',
}

export const paymentStatusLabel: Record<string, string> = {
  unpaid: 'Chưa thanh toán',
  paid: 'Đã thanh toán',
  refunded: 'Đã hoàn tiền',
}

export const nextStatuses: Record<string, string[]> = {
  pending: ['confirmed', 'cancelled'],
  confirmed: ['shipping', 'cancelled'],
  shipping: ['delivered'],
}

export const statusAction: Record<string, string> = {
  confirmed: 'Xác nhận đơn',
  shipping: 'Giao cho vận chuyển',
  delivered: 'Đánh dấu đã giao',
  cancelled: 'Hủy đơn',
}

export function authorNames(authors: { name: string }[], max = 2): string {
  const names = authors.slice(0, max).map(a => a.name)
  return authors.length > max ? `${names.join(', ')} và ${authors.length - max} người khác` : names.join(', ')
}

export function cleanTitle(title: string): { main: string; series: string } {
  const m = title.match(/^(.*?)\s*\(([^)]*#[^)]*)\)\s*$/)
  return m ? { main: m[1], series: m[2] } : { main: title, series: '' }
}
