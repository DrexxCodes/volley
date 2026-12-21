import type {
  Assertion,
  Auth,
  Capture,
  Request,
  RequestKind,
  Response,
  Settings,
} from '../types/models'
import { uid } from './id'

export function emptyAuth(): Auth {
  return { type: 'inherit' }
}

export function newRequest(kind: RequestKind = 'http', name = 'New Request'): Request {
  return {
    id: uid(),
    kind,
    name,
    method: kind === 'http' ? 'GET' : kind === 'websocket' ? 'WS' : 'SSE',
    url: '',
    params: [],
    headers: [],
    body: { mode: 'none', raw: '', form: [] },
    auth: emptyAuth(),
    settings: {},
    preScript: '',
    postScript: '',
    assertions: [],
    captures: [],
    docs: '',
  }
}

export function newGraphQLRequest(): Request {
  const r = newRequest('http', 'New GraphQL Request')
  r.method = 'POST'
  r.body = {
    mode: 'graphql',
    raw: '',
    form: [],
    graphql: { query: '', variables: '', operationName: '' },
  }
  return r
}

export function newAssertion(): Assertion {
  return { id: uid(), enabled: true, target: 'status', property: '', operator: 'equals', expected: '200' }
}

export function newCapture(): Capture {
  return { id: uid(), enabled: true, variable: '', source: 'json', path: '' }
}

// Fills in fields that older files on disk might not have.
export function normalizeRequest(r: Request): Request {
  const kind = r.kind ?? 'http'
  return {
    ...r,
    kind,
    method: r.method || (kind === 'http' ? 'GET' : kind === 'websocket' ? 'WS' : 'SSE'),
    url: r.url ?? '',
    params: r.params ?? [],
    headers: r.headers ?? [],
    body: {
      mode: r.body?.mode ?? 'none',
      raw: r.body?.raw ?? '',
      form: r.body?.form ?? [],
      ...(r.body?.filePath !== undefined ? { filePath: r.body.filePath } : {}),
      ...(r.body?.graphql ? { graphql: r.body.graphql } : {}),
    },
    auth: r.auth ?? emptyAuth(),
    settings: r.settings ?? {},
    assertions: r.assertions ?? [],
    captures: r.captures ?? [],
  }
}

export function normalizeResponse(r: Response): Response {
  return {
    ...r,
    headers: r.headers ?? [],
    cookies: r.cookies ?? [],
    redirects: r.redirects ?? [],
    tests: r.tests ?? [],
    logs: r.logs ?? [],
    unresolved: r.unresolved ?? [],
    timing: r.timing ?? { dns: 0, tcp: 0, tls: 0, send: 0, wait: 0, download: 0, total: 0 },
    sent: r.sent
      ? { ...r.sent, headers: r.sent.headers ?? [] }
      : { method: '', url: '', headers: [], body: '', bodySize: 0 },
    body: r.body ?? '',
    bodyEncoding: r.bodyEncoding ?? 'text',
  }
}

export function errorResponse(req: Request, message: string, cancelled = false): Response {
  return normalizeResponse({
    status: 0,
    statusText: '',
    proto: '',
    headers: [],
    cookies: [],
    body: '',
    bodyEncoding: 'text',
    contentType: '',
    size: 0,
    truncated: false,
    timing: { dns: 0, tcp: 0, tls: 0, send: 0, wait: 0, download: 0, total: 0 },
    url: req.url,
    connReused: false,
    redirects: [],
    sent: { method: req.method, url: req.url, headers: [], body: '', bodySize: 0 },
    error: message,
    cancelled,
    tests: [],
    logs: [],
    unresolved: [],
  })
}

export const DEFAULT_SETTINGS: Settings = {
  theme: 'dark',
  timeoutMs: 30000,
  followRedirects: true,
  maxRedirects: 10,
  verifyTls: true,
  proxy: { mode: 'system', url: '' },
  caCertPath: '',
  clientCertPath: '',
  clientKeyPath: '',
  maxResponseMb: 50,
  useCookieJar: true,
  userAgent: '',
  workspaceDir: '',
  historyLimit: 500,
  activeEnvironment: '',
  layoutVertical: true,
  fontSize: 13,
}
