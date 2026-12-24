import { useEffect, useState } from 'react'
import type React from 'react'
import { api, onEvent } from '../../bridge/api'
import type { MirrorConfig, MirrorEdit, MirrorEntry, MirrorMessage, MirrorStatus } from '../../types/models'
import { errMsg, toast } from '../../store/toasts'
import { parseHeaderLines } from '../../utils/headerText'
import { loadPref, savePref } from '../../utils/storage'
import { copyText } from '../../utils/download'
import { formatClock } from '../../utils/format'
import { statusClass } from '../common/Badge'
import { Icon } from '../common/Icon'
import { Tabs } from '../common/Tabs'
import { HeadersView } from '../response/HeadersView'
import { Modal } from './Modal'

const DEFAULTS: MirrorConfig = { watch: true, targetHost: 'localhost', targetPort: 5000, https: false, listenPort: 4020, lan: false }

function upsert(list: MirrorEntry[], e: MirrorEntry): MirrorEntry[] {
  const i = list.findIndex((x) => x.id === e.id)
  if (i < 0) return [...list, e].slice(-500)
  // A late "started" event must not overwrite a finished one.
  if (list[i].done && !e.done) return list
  return list.map((x, n) => (n === i ? e : x))
}

function pretty(body: string): string {
  try {
    return JSON.stringify(JSON.parse(body), null, 2)
  } catch {
    return body
  }
}

const pairs = (query: string) => [...new URLSearchParams(query)].map(([key, value]) => ({ key, value, enabled: true }))

function BodyPane({ m, type }: { m: MirrorMessage; type: string }) {
  if (m.binary) return <p className="empty-note pad">Binary or compressed body, {m.size} bytes. It can’t be shown as text.</p>
  if (m.size === 0) return <p className="empty-note pad">No body was sent.</p>
  const form = type.includes('application/x-www-form-urlencoded')
  return (
    <div className="stack pad">
      <div className="row gap">
        <span className="muted small grow">{type || 'No content type'}, {m.size} bytes{m.truncated ? ', first 256 KB shown' : ''}</span>
        <button type="button" className="btn btn-sm" onClick={async () => (await copyText(m.body)) && toast.success('Copied body')}>Copy body</button>
      </div>
      {form ? <HeadersView headers={pairs(m.body)} /> : <pre className="mirror-pre mono">{pretty(m.body)}</pre>}
    </div>
  )
}

function Editor({ e, busy, onSend, onCancel }: { e: MirrorEntry; busy: boolean; onSend: (edit: MirrorEdit) => void; onCancel: () => void }) {
  const [method, setMethod] = useState(e.method)
  const [uri, setUri] = useState(e.uri)
  const [headers, setHeaders] = useState(() => e.request.headers.map((h) => `${h.key}: ${h.value}`).join('\n'))
  const [body, setBody] = useState(() => pretty(e.request.body))
  const [touched, setTouched] = useState(false)
  const { binary, truncated } = e.request

  return (
    <div className="stack mirror-content mirror-editor">
      <div className="row gap">
        <input className="input input-sm mono mirror-verb" value={method} aria-label="Method" onChange={(x) => setMethod(x.target.value)} />
        <input className="input input-sm mono grow" value={uri} aria-label="Path and query" onChange={(x) => setUri(x.target.value)} />
      </div>
      <label className="field">
        <span className="field-label">Headers, one “Name: value” per line</span>
        <textarea className="input mono" rows={7} spellCheck={false} value={headers} onChange={(x) => setHeaders(x.target.value)} />
      </label>
      {binary ? (
        <p className="muted small">The binary body is sent as captured.</p>
      ) : (
        <label className="field">
          <span className="field-label">Body{truncated ? ' (only part was kept, so edit it before sending)' : ''}</span>
          <textarea className="input mono" rows={8} spellCheck={false} value={body} onChange={(x) => { setBody(x.target.value); setTouched(true) }} />
        </label>
      )}
      <div className="row gap">
        <button
          type="button"
          className="btn btn-sm btn-primary"
          disabled={busy}
          // An untouched body goes out byte for byte, not reformatted.
          onClick={() => onSend({ method, uri, headers: parseHeaderLines(headers), body, keepBody: binary || !touched })}
        >
          {busy ? 'Sending…' : 'Send'}
        </button>
        <button type="button" className="btn btn-sm" onClick={onCancel}>Cancel</button>
      </div>
    </div>
  )
}

function Detail({ e, busy, onReplay }: { e: MirrorEntry; busy: boolean; onReplay: (edit?: MirrorEdit) => void }) {
  const [editing, setEditing] = useState(false)
  const [side, setSide] = useState('request')
  const [picked, setPicked] = useState('')

  const m = side === 'request' ? e.request : e.response
  const at = e.uri.indexOf('?')
  const query = side === 'request' && at >= 0 ? pairs(e.uri.slice(at + 1)) : []
  const waiting = side === 'response' && !e.done
  const headers = (m.headers ?? []).map((h) => ({ ...h, enabled: true }))
  const type = (m.headers ?? []).find((h) => h.key.toLowerCase() === 'content-type')?.value ?? ''
  const tabs = [
    { id: 'headers', label: `Headers (${headers.length})` },
    { id: 'body', label: m.size ? `Body (${m.size} B)` : 'Body' },
    ...(query.length ? [{ id: 'query', label: `Query (${query.length})` }] : []),
  ]
  // Open on the body when there is one, until a tab is picked.
  const tab = tabs.some((t) => t.id === picked) ? picked : m.size ? 'body' : 'headers'

  return (
    <>
      <div className="row gap pad">
        <span className={'method-badge mirror-method m-' + e.method.toLowerCase()}>{e.method}</span>
        <strong className="mono grow mirror-uri">{e.uri}</strong>
        <button type="button" className="btn btn-sm btn-primary" disabled={busy || !e.done} onClick={() => onReplay()}>
          {busy ? 'Replaying…' : 'Replay'}
        </button>
        <button type="button" className="btn btn-sm" disabled={!e.done || editing} onClick={() => setEditing(true)}>
          Edit &amp; replay
        </button>
      </div>
      <p className="small pad mirror-meta">
        <span className={'status-text ' + statusClass(e.status)}>{e.done ? e.status || 'Failed' : 'Waiting'}</span>
        {e.done && <span>{e.totalMs.toFixed(1)} ms</span>}
        <span className="muted">
          {e.proto} from {e.client} at {formatClock(e.time)}
          {e.replayOf ? `, replay of #${e.replayOf}` : ''}
        </span>
      </p>
      {e.error && <p className="small pad mirror-error">{e.error}</p>}
      {editing ? (
        <Editor e={e} busy={busy} onSend={onReplay} onCancel={() => setEditing(false)} />
      ) : (
        <>
      <Tabs tabs={[{ id: 'request', label: 'Request' }, { id: 'response', label: 'Response' }]} active={side} onChange={setSide} />
      {!waiting && <Tabs tabs={tabs} active={tab} onChange={setPicked} />}
      <div className="mirror-content">
        {waiting && <p className="empty-note pad">Waiting for the response. It will show here as soon as it arrives.</p>}
        {!waiting && tab === 'headers' && <HeadersView headers={headers} />}
        {!waiting && tab === 'body' && <BodyPane m={m} type={type} />}
        {tab === 'query' && <HeadersView headers={query} />}
      </div>
        </>
      )}
    </>
  )
}

export function MirrorModal({ onClose }: { onClose: () => void }) {
  const [cfg, setCfg] = useState<MirrorConfig>(() => ({ ...DEFAULTS, ...loadPref<Partial<MirrorConfig>>('mirror', {}) }))
  const [status, setStatus] = useState<MirrorStatus>({ running: false, urls: [], target: '', watch: true, error: '' })
  const [entries, setEntries] = useState<MirrorEntry[]>([])
  const [selected, setSelected] = useState(0)
  const [detail, setDetail] = useState<MirrorEntry | null>(null)
  const [filter, setFilter] = useState('')
  const [busy, setBusy] = useState(false)

  const [height, setHeight] = useState(() => loadPref<number>('mirrorHeight', 0)) // 0 fits the window

  const resize = (ev: React.PointerEvent<HTMLDivElement>) => {
    const startY = ev.clientY
    const from = (ev.currentTarget.previousElementSibling as HTMLElement).offsetHeight
    let next = from
    const move = (m: PointerEvent) => {
      next = Math.min(2000, Math.max(200, from + m.clientY - startY))
      setHeight(next)
    }
    const up = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      savePref('mirrorHeight', next)
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
  }

  const fail = (e: unknown) => toast.error(errMsg(e))

  useEffect(() => {
    const off = onEvent<MirrorEntry>('mirror:entry', (e) => setEntries((p) => upsert(p, e)))
    api.mirrorStatus().then(setStatus).catch(fail)
    api.mirrorEntries().then((l) => setEntries((p) => (l ?? []).reduce(upsert, p))).catch(fail)
    return off
  }, [])

  // Reload the detail when the selected request finishes.
  const done = entries.find((e) => e.id === selected)?.done
  useEffect(() => {
    if (!selected) return setDetail(null)
    let live = true
    api.mirrorEntry(selected).then((e) => live && setDetail(e)).catch(fail)
    return () => {
      live = false
    }
  }, [selected, done])

  const set = (p: Partial<MirrorConfig>) => {
    const next = { ...cfg, ...p }
    setCfg(next)
    savePref('mirror', next)
  }

  const watch = status.running ? status.watch : cfg.watch

  const toggle = async () => {
    try {
      setStatus(status.running ? await api.stopMirror() : await api.startMirror(cfg))
    } catch (e) {
      fail(e)
    }
  }

  const replay = async (id: number, edit?: MirrorEdit) => {
    setBusy(true)
    try {
      const e = edit ? await api.replayEditedMirrorEntry(id, edit) : await api.replayMirrorEntry(id)
      setEntries((p) => upsert(p, e))
      setSelected(e.id)
      if (e.error) toast.error(e.error)
    } catch (e) {
      fail(e)
    } finally {
      setBusy(false)
    }
  }

  const q = filter.toLowerCase()
  const shown = entries.filter((e) => `${e.method} ${e.uri} ${e.status}`.toLowerCase().includes(q)).reverse()

  return (
    <Modal
      title="Port mirror"
      onClose={onClose}
      width={1240}
      className="modal-tall"
      footer={
        <>
          <span className="muted small grow">Mirroring continues if you close this window.</span>
          <button type="button" className={'btn ' + (status.running ? 'btn-danger' : 'btn-primary')} onClick={() => void toggle()}>
            {status.running ? 'Stop mirror' : 'Start mirror'}
          </button>
          <button type="button" className="btn" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        <div className="row gap mirror-form">
          <select className="select" value={watch ? 'watch' : 'forward'} disabled={status.running} aria-label="Mirror mode" onChange={(e) => set({ watch: e.target.value === 'watch' })}>
            <option value="watch">Watch a port</option>
            <option value="forward">Forward a port</option>
          </select>
          {!watch && (
            <label className="inline-field">
              <span className="muted small">Target host</span>
              <input className="input input-sm mono" value={cfg.targetHost} disabled={status.running} placeholder="localhost or 192.168.1.20" onChange={(e) => set({ targetHost: e.target.value })} />
            </label>
          )}
          <label className="inline-field">
            <span className="muted small">{watch ? 'Port to watch' : 'Target port'}</span>
            <input className="input input-sm" type="number" value={cfg.targetPort} disabled={status.running} onChange={(e) => set({ targetPort: Number(e.target.value) })} />
          </label>
          {!watch && (
            <>
              <label className="inline-field">
                <span className="muted small">Mirror port</span>
                <input className="input input-sm" type="number" value={cfg.listenPort} disabled={status.running} onChange={(e) => set({ listenPort: Number(e.target.value) })} />
              </label>
              <label className="check"><input type="checkbox" checked={cfg.https} disabled={status.running} onChange={(e) => set({ https: e.target.checked })} /> Target uses HTTPS</label>
              <label className="check" title="Anyone on your network can then reach the target through this port"><input type="checkbox" checked={cfg.lan} disabled={status.running} onChange={(e) => set({ lan: e.target.checked })} /> Allow other devices</label>
            </>
          )}
        </div>

        {status.error && <p className="small mirror-error">{status.error}</p>}
        {status.running ? (
          <div className="row gap mirror-form">
            <span className="pill pill-ok">{status.watch ? 'Watching' : 'Forwarding to'} {status.target}</span>
            {!status.watch && <span className="muted small">Send requests to</span>}
            {status.urls.map((u) => (
              <button key={u} type="button" className="btn btn-sm mono" title="Copy" onClick={async () => (await copyText(u)) && toast.success('Copied')}>
                {u} <Icon name="copy" size={12} />
              </button>
            ))}
          </div>
        ) : (
          <p className="muted small">
            {watch
              ? 'Keep your app running as it is. Volley records HTTP requests made to this port from this machine.'
              : 'Volley records requests sent to the mirror port and forwards them to the target.'}
          </p>
        )}

        <div className="row gap">
          <input className="input input-sm grow" value={filter} placeholder="Filter by method, path or status" aria-label="Filter requests" onChange={(e) => setFilter(e.target.value)} />
          <button type="button" className="btn btn-sm" onClick={() => api.clearMirror().then(() => { setEntries([]); setSelected(0) }).catch(fail)}>Clear history</button>
        </div>

        <div className="mirror-split" style={height ? ({ '--mirror-h': height + 'px' } as React.CSSProperties) : undefined}>
          <div className="run-list mirror-list">
            {shown.length === 0 && <p className="empty-note">{entries.length ? 'No matching requests.' : 'No requests captured yet.'}</p>}
            {shown.map((e) => (
              <button key={e.id} type="button" className={'run-row mirror-row' + (e.id === selected ? ' on' : '')} onClick={() => setSelected(e.id)}>
                <span className="muted small">{formatClock(e.time)}</span>
                <span className={'method-badge m-' + e.method.toLowerCase()}>{e.method}</span>
                <span className="run-name mono" title={e.uri}>{e.replayOf ? '↻ ' : ''}{e.uri}</span>
                <span className={'status-text ' + statusClass(e.status)}>{e.done ? e.status || 'failed' : '…'}</span>
                <span className="muted small">{e.done ? Math.round(e.totalMs) + ' ms' : ''}</span>
              </button>
            ))}
          </div>

          <div className="run-list mirror-detail">
            {detail ? (
              <Detail key={detail.id} e={detail} busy={busy} onReplay={(edit) => void replay(detail.id, edit)} />
            ) : (
              <p className="empty-note pad">Select a request to inspect it.</p>
            )}
          </div>
        </div>
        <div className="mirror-grip" role="separator" aria-orientation="horizontal" title="Drag to resize. Double-click to reset." onPointerDown={resize} onDoubleClick={() => { setHeight(0); savePref('mirrorHeight', 0) }} />
      </div>
    </Modal>
  )
}
