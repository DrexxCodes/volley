// URL and params sync helpers.
//
// request.url is the source of truth and holds the query string of the ENABLED
// params only. The params table is a UI mirror. Disabled params live only in
// the table, so they must survive every URL edit.
import type { KeyValue } from '../types/models'

export interface UrlParts {
  base: string
  query: string
  fragment: string
  hasQuery: boolean
}

export function splitUrl(url: string): UrlParts {
  let rest = url
  let fragment = ''
  const hash = rest.indexOf('#')
  if (hash >= 0) {
    fragment = rest.slice(hash)
    rest = rest.slice(0, hash)
  }
  const q = rest.indexOf('?')
  if (q >= 0) return { base: rest.slice(0, q), query: rest.slice(q + 1), fragment, hasQuery: true }
  return { base: rest, query: '', fragment, hasQuery: false }
}

function safeDecode(s: string): string {
  try {
    return decodeURIComponent(s)
  } catch {
    return s
  }
}

// Encodes text but leaves {{variable}} placeholders untouched.
export function encodePart(s: string): string {
  return s
    .split(/(\{\{[^}]*\}\})/)
    .map((chunk, i) => (i % 2 === 1 ? chunk : encodeURIComponent(chunk)))
    .join('')
}

export function parseQuery(query: string): Array<{ key: string; value: string }> {
  if (query === '') return []
  return query
    .split('&')
    .filter((p) => p !== '')
    .map((pair) => {
      const eq = pair.indexOf('=')
      if (eq < 0) return { key: safeDecode(pair), value: '' }
      return { key: safeDecode(pair.slice(0, eq)), value: safeDecode(pair.slice(eq + 1)) }
    })
}

export function buildQuery(params: KeyValue[]): string {
  return params
    .filter((p) => p.enabled && p.key !== '')
    .map((p) => encodePart(p.key) + '=' + encodePart(p.value))
    .join('&')
}

// Rebuilds the url from its base, the enabled params and the fragment.
export function urlWithParams(url: string, params: KeyValue[]): string {
  const { base, fragment } = splitUrl(url)
  const q = buildQuery(params)
  return base + (q !== '' ? '?' + q : '') + fragment
}

// Derives the params table from a url. Pairs found in the url become enabled
// rows (reusing existing enabled rows by order to keep their descriptions).
// Disabled rows are appended after, still disabled.
export function paramsFromUrl(url: string, existing: KeyValue[]): KeyValue[] {
  const pairs = parseQuery(splitUrl(url).query)
  const enabledOld = existing.filter((p) => p.enabled)
  const disabledOld = existing.filter((p) => !p.enabled)
  const rows: KeyValue[] = pairs.map((p, i) => {
    const row: KeyValue = { key: p.key, value: p.value, enabled: true }
    const old = enabledOld[i]
    if (old?.description) row.description = old.description
    return row
  })
  return rows.concat(disabledOld)
}

export function extractVars(text: string): string[] {
  const out: string[] = []
  const re = /\{\{\s*([^{}]+?)\s*\}\}/g
  let m: RegExpExecArray | null
  while ((m = re.exec(text)) !== null) {
    const name = m[1] ?? ''
    if (!out.includes(name)) out.push(name)
  }
  return out
}

export function nameFromUrl(url: string): string {
  const { base } = splitUrl(url)
  const noScheme = base.replace(/^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//, '')
  const slash = noScheme.indexOf('/')
  const path = slash >= 0 ? noScheme.slice(slash) : ''
  const last = path.split('/').filter(Boolean).pop()
  return last ? safeDecode(last) : noScheme || 'New Request'
}
