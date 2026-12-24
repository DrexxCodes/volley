// Load test flows as JSON files. Files may be written by hand, so the loader
// accepts short forms: headers and params as objects, a body as plain JSON and
// scripts as a string or a list of lines.
import type { KeyValue, Request } from '../types/models'
import { newRequest, normalizeRequest } from './defaults'
import { withParams, withUrl } from './requestOps'

export interface FlowFile {
  steps: Request[]
  concurrency?: number
  durationSec?: number
  totalRequests?: number
}

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const text = (v: unknown) => (typeof v === 'string' ? v : v == null ? '' : JSON.stringify(v))
const script = (v: unknown) => (Array.isArray(v) ? v.join('\n') : text(v))

function pairs(v: unknown): KeyValue[] {
  if (Array.isArray(v)) return v.filter(isObj).map((p) => ({ ...p, key: text(p.key), value: text(p.value), enabled: p.enabled !== false }))
  return isObj(v) ? Object.entries(v).map(([key, value]) => ({ key, value: text(value), enabled: true })) : []
}

function body(v: unknown): Request['body'] {
  if (v == null) return { mode: 'none', raw: '', form: [] }
  if (isObj(v) && typeof v.mode === 'string') {
    const b = v as unknown as Request['body']
    // A shared file must not be able to pick files on this computer to upload.
    return { ...b, filePath: undefined, form: (b.form ?? []).filter((f) => (f as { type?: string }).type !== 'file') }
  }
  if (typeof v === 'string') return { mode: 'text', raw: v, form: [] }
  return { mode: 'json', raw: JSON.stringify(v, null, 2), form: [] }
}

function toStep(v: unknown, i: number): Request {
  if (!isObj(v) || typeof v.url !== 'string' || !v.url.trim()) throw new Error(`Step ${i + 1} needs a "url".`)
  const base = newRequest('http', text(v.name) || `Step ${i + 1}`)
  const req = normalizeRequest({
    ...base,
    method: (text(v.method) || 'GET').toUpperCase(),
    headers: pairs(v.headers),
    body: body(v.body),
    auth: isObj(v.auth) ? (v.auth as unknown as Request['auth']) : base.auth,
    settings: isObj(v.settings) ? v.settings : {},
    captures: Array.isArray(v.captures)
      ? v.captures.filter(isObj).map((c, n) => ({ id: `${base.id}-${n}`, enabled: c.enabled !== false, variable: text(c.variable), source: (c.source ?? 'json') as 'json', path: text(c.path) }))
      : [],
    assertions: Array.isArray(v.assertions) ? (v.assertions as Request['assertions']) : [],
    preScript: script(v.preScript ?? v.before),
    postScript: script(v.postScript ?? v.after),
  })
  const linked = withUrl(req, v.url.trim())
  const params = pairs(v.params)
  if (!params.length) return linked
  // Params listed in the file are added to any already in the URL.
  const names = new Set(params.map((p) => p.key))
  return withParams(linked, [...linked.params.filter((p) => !names.has(p.key)), ...params])
}

export function parseFlow(json: string): FlowFile {
  let data: unknown
  try {
    data = JSON.parse(json)
  } catch (e) {
    throw new Error('Not valid JSON: ' + (e instanceof Error ? e.message : String(e)))
  }
  const doc: Obj = Array.isArray(data) ? { steps: data } : isObj(data) ? data : {}
  if (!Array.isArray(doc.steps) || doc.steps.length === 0) throw new Error('The file needs a "steps" list.')
  const num = (v: unknown, least: number) => (typeof v === 'number' && v >= least ? Math.floor(v) : undefined)
  return {
    steps: doc.steps.map(toStep),
    concurrency: num(doc.concurrency, 1),
    durationSec: num(doc.durationSec, 0),
    totalRequests: num(doc.totalRequests, 0),
  }
}
