// Pure helpers that edit a Request. Keeping url and params in sync lives here.
import type { BodyMode, KeyValue, Request } from '../types/models'
import { paramsFromUrl, urlWithParams } from './url'

// Editing the URL text: re-derive the params table from its query.
export function withUrl(req: Request, url: string): Request {
  return { ...req, url, params: paramsFromUrl(url, req.params ?? []) }
}

// Editing the params table: rebuild the query part of the URL.
export function withParams(req: Request, params: KeyValue[]): Request {
  return { ...req, params, url: urlWithParams(req.url, params) }
}

export function withBodyMode(req: Request, mode: BodyMode): Request {
  const body = { ...req.body, mode }
  if (mode === 'graphql' && !body.graphql) body.graphql = { query: '', variables: '', operationName: '' }
  const next: Request = { ...req, body }
  if (mode === 'graphql' && next.method === 'GET') next.method = 'POST'
  return next
}

export function contentTypeForMode(mode: BodyMode): string {
  switch (mode) {
    case 'json':
    case 'graphql':
      return 'application/json'
    case 'xml':
      return 'application/xml'
    case 'html':
      return 'text/html'
    case 'text':
      return 'text/plain'
    case 'form-urlencoded':
      return 'application/x-www-form-urlencoded'
    case 'multipart':
      return 'multipart/form-data'
    default:
      return ''
  }
}

export const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']

export function methodClass(method: string): string {
  const m = method.toUpperCase()
  if (['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS', 'WS', 'SSE'].includes(m)) {
    return 'm-' + m.toLowerCase()
  }
  return 'm-other'
}
