import type { ReactNode } from 'react'
import type { RequestKind } from '../../types/models'
import { methodClass } from '../../utils/requestOps'

export function MethodBadge({ method, kind }: { method: string; kind?: RequestKind }) {
  const label = kind === 'websocket' ? 'WS' : kind === 'sse' ? 'SSE' : method || 'GET'
  const short = label.length > 5 ? label.slice(0, 4) : label
  return <span className={'method-badge ' + methodClass(label)}>{short}</span>
}

export function statusClass(status: number, error?: boolean): string {
  if (error || status === 0) return 'st-err'
  if (status >= 500) return 'st-err'
  if (status >= 400) return 'st-warn'
  if (status >= 300) return 'st-info'
  if (status >= 200) return 'st-ok'
  return 'st-info'
}

export function StatusBadge({ status, text, error }: { status: number; text?: string; error?: boolean }) {
  const label = status === 0 ? 'Error' : String(status)
  return (
    <span className={'status-badge ' + statusClass(status, error)}>
      {label}
      {text ? ' ' + text : ''}
    </span>
  )
}

export function Pill({ children, tone = 'muted' }: { children: ReactNode; tone?: 'muted' | 'ok' | 'err' | 'warn' | 'info' }) {
  return <span className={'pill pill-' + tone}>{children}</span>
}

export function Count({ n, tone }: { n: number; tone?: 'ok' | 'err' }) {
  if (n <= 0) return null
  return <span className={'count' + (tone ? ' count-' + tone : '')}>{n}</span>
}
