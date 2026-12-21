export function formatMs(ms: number): string {
  if (!isFinite(ms) || ms <= 0) return '0 ms'
  if (ms < 10) return ms.toFixed(1) + ' ms'
  if (ms < 1000) return Math.round(ms) + ' ms'
  if (ms < 60000) return (ms / 1000).toFixed(2) + ' s'
  const m = Math.floor(ms / 60000)
  const s = Math.round((ms % 60000) / 1000)
  return m + 'm ' + s + 's'
}

export function formatBytes(n: number): string {
  if (!isFinite(n) || n <= 0) return '0 B'
  if (n < 1024) return n + ' B'
  if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB'
  if (n < 1024 * 1024 * 1024) return (n / 1024 / 1024).toFixed(2) + ' MB'
  return (n / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

function pad(n: number, w = 2): string {
  return String(n).padStart(w, '0')
}

export function formatClock(ts: number, withMs = true): string {
  const d = new Date(ts)
  const base = pad(d.getHours()) + ':' + pad(d.getMinutes()) + ':' + pad(d.getSeconds())
  return withMs ? base + '.' + pad(d.getMilliseconds(), 3) : base
}

export function formatDay(ts: number): string {
  const d = new Date(ts)
  const today = new Date()
  const start = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const diff = Math.round((start(today) - start(d)) / 86400000)
  if (diff === 0) return 'Today'
  if (diff === 1) return 'Yesterday'
  return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

// Keeps the start and end of a long path and replaces the middle with dots.
export function shortenPath(p: string, max = 42): string {
  if (!p) return ''
  if (p.length <= max) return p
  const keep = Math.floor((max - 3) / 2)
  return p.slice(0, keep) + '...' + p.slice(p.length - keep)
}

export function formatDateTime(ts: number): string {
  return new Date(ts).toLocaleString()
}

export function pluralize(n: number, one: string, many?: string): string {
  return n + ' ' + (n === 1 ? one : (many ?? one + 's'))
}
