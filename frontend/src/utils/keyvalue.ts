import type { KeyValue } from '../types/models'

export function newKV(): KeyValue {
  return { key: '', value: '', enabled: true }
}

// Bulk edit text: one "key:value" per line. Disabled rows get a leading "#".
export function kvToBulk(rows: KeyValue[]): string {
  return rows.map((r) => (r.enabled ? '' : '#') + r.key + ':' + r.value).join('\n')
}

export function bulkToKv(text: string, previous: KeyValue[] = []): KeyValue[] {
  const out: KeyValue[] = []
  text.split('\n').forEach((line, i) => {
    if (line.trim() === '') return
    let enabled = true
    let l = line
    if (l.startsWith('#')) {
      enabled = false
      l = l.slice(1)
    }
    const idx = l.indexOf(':')
    const key = idx >= 0 ? l.slice(0, idx).trim() : l.trim()
    const value = idx >= 0 ? l.slice(idx + 1).trim() : ''
    const old = previous[i]
    const row: KeyValue = { key, value, enabled }
    if (old?.description) row.description = old.description
    if (old?.secret) row.secret = old.secret
    out.push(row)
  })
  return out
}

export function countEnabled(rows: KeyValue[] | undefined | null): number {
  return (rows ?? []).filter((r) => r.enabled && (r.key !== '' || r.value !== '')).length
}

export const COMMON_HEADERS = [
  'Accept',
  'Accept-Encoding',
  'Accept-Language',
  'Authorization',
  'Cache-Control',
  'Connection',
  'Content-Type',
  'Cookie',
  'Origin',
  'Pragma',
  'Referer',
  'User-Agent',
  'X-API-Key',
  'X-Requested-With',
  'X-Forwarded-For',
  'If-None-Match',
  'If-Modified-Since',
  'Range',
]
