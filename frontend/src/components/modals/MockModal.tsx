import { useEffect, useState } from 'react'
import { api, onEvent } from '../../bridge/api'
import type { MockConfig, MockLog, MockRoute, MockStatus } from '../../types/models'
import { errMsg, toast } from '../../store/toasts'
import { copyText } from '../../utils/download'
import { formatClock } from '../../utils/format'
import { uid } from '../../utils/id'
import { statusClass } from '../common/Badge'
import { Icon } from '../common/Icon'
import { KeyValueTable } from '../common/KeyValueTable'
import { Modal } from './Modal'

const EMPTY: MockConfig = { port: 4010, cors: true, routes: [] }

function newRoute(): MockRoute {
  return { id: uid(), enabled: true, method: 'GET', path: '/hello', status: 200, headers: [{ key: 'Content-Type', value: 'application/json', enabled: true }], body: '{ "ok": true }', delayMs: 0 }
}

export function MockModal({ onClose }: { onClose: () => void }) {
  const [cfg, setCfg] = useState<MockConfig>(EMPTY)
  const [status, setStatus] = useState<MockStatus>({ running: false, port: 0, url: '' })
  const [logs, setLogs] = useState<MockLog[]>([])
  const [open, setOpen] = useState('')

  useEffect(() => {
    api.getMockConfig().then((c) => setCfg({ ...EMPTY, ...c, routes: c?.routes ?? [] })).catch((e) => toast.error(errMsg(e)))
    api.getMockStatus().then(setStatus).catch(() => undefined)
    api.getMockLogs().then((l) => setLogs(l ?? [])).catch(() => undefined)
    return onEvent<MockLog>('mock:log', (l) => setLogs((prev) => [...prev, l].slice(-500)))
  }, [])

  const patchRoute = (id: string, p: Partial<MockRoute>) =>
    setCfg((c) => ({ ...c, routes: c.routes.map((r) => (r.id === id ? { ...r, ...p } : r)) }))

  const save = async (): Promise<boolean> => {
    try {
      await api.saveMockConfig(cfg)
      return true
    } catch (e) {
      toast.error(errMsg(e))
      return false
    }
  }

  const toggle = async () => {
    try {
      if (status.running) setStatus(await api.stopMock())
      else {
        if (!(await save())) return
        const s = await api.startMock()
        setStatus(s)
        if (s.error) toast.error(s.error)
      }
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  return (
    <Modal
      title="Mock server"
      onClose={onClose}
      width={880}
      className="modal-tall"
      footer={
        <>
          <button
            type="button"
            className="btn"
            onClick={async () => {
              if (await save()) toast.success('Mock config saved')
            }}
          >
            Save config
          </button>
          <button type="button" className={'btn ' + (status.running ? 'btn-danger' : 'btn-primary')} onClick={() => void toggle()}>
            {status.running ? 'Stop' : 'Start'}
          </button>
          <button type="button" className="btn" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        <div className="row gap">
          <span className={'pill ' + (status.running ? 'pill-ok' : 'pill-muted')}>{status.running ? 'Running' : 'Stopped'}</span>
          {status.running && (
            <>
              <code>{status.url}</code>
              <button
                type="button"
                className="icon-btn"
                aria-label="Copy URL"
                onClick={async () => {
                  if (await copyText(status.url)) toast.success('Copied')
                }}
              >
                <Icon name="copy" size={14} />
              </button>
            </>
          )}
          <span className="grow" />
          <label className="inline-field">
            <span className="muted small">Port</span>
            <input className="input input-sm" type="number" value={cfg.port} disabled={status.running} aria-label="Port" onChange={(e) => setCfg({ ...cfg, port: Number(e.target.value) || 0 })} />
          </label>
          <label className="check"><input type="checkbox" checked={cfg.cors} onChange={(e) => setCfg({ ...cfg, cors: e.target.checked })} /> CORS</label>
        </div>
        <h4 className="subhead">Routes</h4>
        <div className="stack">
          {cfg.routes.map((r) => (
            <div key={r.id} className={'mock-route' + (!r.enabled ? ' kv-off' : '')}>
              <div className="kv-row kv-mock">
                <input type="checkbox" checked={r.enabled} aria-label="Route enabled" onChange={(e) => patchRoute(r.id, { enabled: e.target.checked })} />
                <select className="select" value={r.method} aria-label="Method" onChange={(e) => patchRoute(r.id, { method: e.target.value })}>
                  {['*', 'GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'].map((m) => (
                    <option key={m} value={m}>{m}</option>
                  ))}
                </select>
                <input className="input mono" value={r.path} aria-label="Path" placeholder="/users/:id" onChange={(e) => patchRoute(r.id, { path: e.target.value })} />
                <input className="input" type="number" value={r.status} aria-label="Status" onChange={(e) => patchRoute(r.id, { status: Number(e.target.value) || 200 })} />
                <input className="input" type="number" value={r.delayMs} aria-label="Delay ms" title="Delay (ms)" onChange={(e) => patchRoute(r.id, { delayMs: Number(e.target.value) || 0 })} />
                <button type="button" className="btn btn-sm" onClick={() => setOpen(open === r.id ? '' : r.id)}>{open === r.id ? 'Hide' : 'Edit'}</button>
                <button type="button" className="icon-btn" aria-label="Delete route" onClick={() => setCfg({ ...cfg, routes: cfg.routes.filter((x) => x.id !== r.id) })}>
                  <Icon name="x" size={14} />
                </button>
              </div>
              {open === r.id && (
                <div className="mock-detail stack">
                  <span className="field-label">Response headers</span>
                  <KeyValueTable rows={r.headers ?? []} onChange={(rows) => patchRoute(r.id, { headers: rows })} headerNames allowBulk={false} keyPlaceholder="Header" ariaPrefix="mock header" />
                  <span className="field-label">Response body</span>
                  <textarea className="code-area" style={{ minHeight: 110 }} value={r.body} aria-label="Response body" spellCheck={false} onChange={(e) => patchRoute(r.id, { body: e.target.value })} />
                </div>
              )}
            </div>
          ))}
          <div className="row gap">
            <button type="button" className="btn btn-sm" onClick={() => setCfg({ ...cfg, routes: [...cfg.routes, newRoute()] })}>
              <Icon name="plus" size={13} /> Add route
            </button>
            <span className="muted small">Columns: method, path (supports :param and a trailing *), status, delay in ms.</span>
          </div>
        </div>
        <div className="row gap">
          <h4 className="subhead grow">Request log</h4>
          <button
            type="button"
            className="btn btn-sm"
            onClick={async () => {
              try {
                await api.clearMockLogs()
                setLogs([])
              } catch (e) {
                toast.error(errMsg(e))
              }
            }}
          >
            Clear
          </button>
        </div>
        <div className="run-list">
          {logs.length === 0 && <p className="empty-note">No requests received yet.</p>}
          {[...logs].reverse().map((l, i) => (
            <div key={i} className="run-row" title={l.body}>
              <span className="muted small">{formatClock(l.time)}</span>
              <span className={'method-badge m-' + l.method.toLowerCase()}>{l.method}</span>
              <span className="run-name mono">{l.path}{l.query ? '?' + l.query : ''}</span>
              <span className={'status-text ' + statusClass(l.status)}>{l.status}</span>
            </div>
          ))}
        </div>
      </div>
    </Modal>
  )
}
