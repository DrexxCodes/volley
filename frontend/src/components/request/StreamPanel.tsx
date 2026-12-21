import { useEffect, useRef, useState } from 'react'
import type { Tab } from '../../store/tabs'
import { clearMessages, sendStreamMessage, streamStore } from '../../store/streams'
import type { StreamMessage, StreamState } from '../../store/streams'
import { useStore } from '../../store/createStore'
import { CodeArea } from '../common/CodeArea'
import { Pill } from '../common/Badge'
import { formatBytes, formatClock } from '../../utils/format'
import { tryPrettyJson } from '../../utils/highlight'

const STATE_LABEL: Record<StreamState, string> = {
  idle: 'Not connected',
  connecting: 'Connecting',
  open: 'Connected',
  closed: 'Disconnected',
  error: 'Error',
}

export function StreamPanel({ tab }: { tab: Tab }) {
  const session = useStore(streamStore, (s) => s.sessions[tab.id])
  const state: StreamState = session?.state ?? 'idle'
  const messages = session?.messages ?? []
  const isWs = tab.request.kind === 'websocket'
  const [filter, setFilter] = useState<'all' | 'in' | 'out'>('all')
  const [autoScroll, setAutoScroll] = useState(true)
  const [draft, setDraft] = useState('')
  const [binary, setBinary] = useState(false)
  const logRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    if (autoScroll && logRef.current) logRef.current.scrollTop = logRef.current.scrollHeight
  }, [messages.length, autoScroll])

  const shown = messages.filter((m) => filter === 'all' || m.direction === 'system' || m.direction === filter)
  const tone = state === 'open' ? 'ok' : state === 'error' ? 'err' : state === 'connecting' ? 'warn' : 'muted'

  const send = async () => {
    if (draft === '' || state !== 'open') return
    const ok = await sendStreamMessage(tab.id, draft, binary)
    if (ok) setDraft('')
  }

  return (
    <div className="stream-panel">
      <div className="stream-bar">
        <Pill tone={tone}>{STATE_LABEL[state]}</Pill>
        {session?.error && <span className="json-bad small">{session.error}</span>}
        <span className="grow" />
        <select className="select" aria-label="Filter messages" value={filter} onChange={(e) => setFilter(e.target.value as 'all' | 'in' | 'out')}>
          <option value="all">All</option>
          <option value="in">Received</option>
          <option value="out">Sent</option>
        </select>
        <label className="check">
          <input type="checkbox" checked={autoScroll} onChange={(e) => setAutoScroll(e.target.checked)} />
          Auto-scroll
        </label>
        <button type="button" className="btn btn-sm" onClick={() => clearMessages(tab.id)}>
          Clear
        </button>
      </div>
      <div className="stream-log" ref={logRef}>
        {shown.length === 0 && <p className="empty-note">No messages yet.{isWs ? ' Connect, then send a message below.' : ' Connect to start receiving events.'}</p>}
        {shown.map((m) => (
          <MessageRow key={m.id} m={m} sse={!isWs} />
        ))}
      </div>
      {isWs && (
        <div
          className="composer"
          onKeyDown={(e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
              e.preventDefault()
              e.stopPropagation()
              void send()
            }
          }}
        >
          <CodeArea
            value={draft}
            onChange={setDraft}
            minHeight={70}
            ariaLabel="Message"
            placeholder={binary ? 'Base64 or hex payload' : 'Message to send (Ctrl+Enter)'}
            wrap
          />
          <div className="row gap">
            <label className="check">
              <input type="checkbox" checked={binary} onChange={(e) => setBinary(e.target.checked)} />
              Binary
            </label>
            <span className="grow" />
            <button type="button" className="btn btn-primary btn-sm" disabled={state !== 'open' || draft === ''} onClick={() => void send()}>
              Send message
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

function MessageRow({ m, sse }: { m: StreamMessage; sse: boolean }) {
  const [open, setOpen] = useState(false)
  const arrow = m.direction === 'in' ? '\u2193' : m.direction === 'out' ? '\u2191' : '\u2022'
  const pretty = open ? (tryPrettyJson(m.data) ?? m.data) : ''
  return (
    <div className={'msg msg-' + m.direction}>
      <button type="button" className="msg-head" onClick={() => setOpen(!open)} aria-expanded={open}>
        <span className="msg-arrow">{arrow}</span>
        <span className="msg-time">{formatClock(m.time)}</span>
        {sse && m.event && <Pill tone="info">{m.event}</Pill>}
        {sse && m.lastId && <span className="muted small">id {m.lastId}</span>}
        <span className="msg-preview">{m.data.slice(0, 200)}</span>
        {m.direction !== 'system' && <span className="muted small">{formatBytes(m.data.length)}</span>}
      </button>
      {open && <pre className="msg-body">{pretty}</pre>}
    </div>
  )
}
