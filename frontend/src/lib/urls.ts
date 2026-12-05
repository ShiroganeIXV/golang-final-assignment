// Use the backend's origin only (no /api suffix). Leave empty for Vite's local proxy.
const apiOrigin = (import.meta.env.VITE_API_ORIGIN ?? '').trim().replace(/\/+$/, '')

export function backendURL(path: string): string {
  return `${apiOrigin}${path}`
}

export function websocketURL(token?: string): string {
  const url = new URL(backendURL('/ws'), window.location.origin)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  if (token) url.searchParams.set('token', token)
  return url.toString()
}
