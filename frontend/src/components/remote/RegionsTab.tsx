import { useEffect, useState } from 'react'
import { api } from '../../bridge/api'
import { useActiveTab } from '../../hooks/useActiveTab'
import { cloudStore, refreshRegions, refreshRuns } from '../../store/cloud'
import { useStore } from '../../store/createStore'
import { errMsg, toast } from '../../store/toasts'
import type { RemoteRegionResult, RemoteRun } from '../../types/models'
import { formatDateTime, formatMs } from '../../utils/format'
import { uid } from '../../utils/id'
import { loadPref, savePref } from '../../utils/storage'
import { statusClass } from '../common/Badge'
import { Icon } from '../common/Icon'
import { fmtNum } from './limits'

export function RegionsTab({ goAccount }: { goAccount: () => void }) {
  const status = useStore(cloudStore, (s) => s.status)
  const regions = useStore(cloudStore, (s) => s.regions)
  const runs = useStore(cloudStore, (s) => s.runs)
  const tab = useActiveTab()
  const [picked, setPicked] = useState<string[]>(() => loadPref('remoteRegions', []))
  const [repeat, setRepeat] = useState(3)
  const [concurrency, setConcurrency] = useState(1)
  const [running, setRunning] = useState(false)
  const [current, setCurrent] = useState<RemoteRun | null>(null)
  const limits = status.limits

  useEffect(() => {
    if (!status.linked) return
    void refreshRegions()
    void refreshRuns()
  }, [status.linked])

  useEffect(() => savePref('remoteRegions', picked), [picked])

  if (!status.linked) {
    return (
      <div className="stack">
        <p className="modal-text">Link your Volley account to send the request in the current tab from servers in other parts of the world.</p>
        <div><button type="button" className="btn btn-primary" onClick={goAccount}>Go to Account</button></div>
      </div>
    )
  }

  const toggle = (slug: string) => setPicked((p) => (p.includes(slug) ? p.filter((x) => x !== slug) : [...p, slug]))
  const maxRepeat = limits.worker_max_requests > 0 ? limits.worker_max_requests : 1
  const maxConc = limits.worker_concurrency > 0 ? limits.worker_concurrency : 1

  const run = async () => {
    if (!tab) return
    const chosen = picked.filter((s) => regions.some((r) => r.slug === s && r.allowed))
    if (chosen.length === 0) {
      toast.error('Choose at least one region')
      return
    }
    setRunning(true)
    try {
      const r = await api.remoteRun(tab.request, tab.path, { regions: chosen, repeat, concurrency }, uid())
      setCurrent(r)
      await refreshRuns()
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setRunning(false)
    }
  }

  return (
    <div className="stack">
      <div className="row gap">
        <span className="muted small">Request</span>
        <code className="grow tunnel-url">{tab ? `${tab.request.method} ${tab.request.url || '(empty URL)'}` : 'Open a request tab first'}</code>
      </div>
      <div className="stack">
        <span className="field-label">Regions</span>
        <div className="row gap wrap">
          {regions.length === 0 && <span className="muted small">No regions are available yet.</span>}
          {regions.map((r) => (
            <label key={r.slug} className={'region-chip' + (r.allowed ? '' : ' locked')} title={r.allowed ? '' : 'Not in your plan'}>
              <input type="checkbox" disabled={!r.allowed} checked={picked.includes(r.slug)} onChange={() => toggle(r.slug)} />
              <span>{r.name}</span>
              <span className="muted small">{r.country}</span>
              {r.isDev && <span className="pill pill-muted">dev</span>}
              {!r.online && <span className="pill pill-warn">offline</span>}
            </label>
          ))}
          <button type="button" className="icon-btn" aria-label="Refresh regions" onClick={() => void refreshRegions()}>
            <Icon name="refresh" size={14} />
          </button>
        </div>
      </div>
      <div className="row gap">
        <label className="inline-field">
          <span className="muted small">Requests per region</span>
          <input className="input input-sm" type="number" min={1} max={maxRepeat} value={repeat} aria-label="Requests per region" onChange={(e) => setRepeat(Math.min(maxRepeat, Math.max(1, Number(e.target.value) || 1)))} />
        </label>
        <label className="inline-field">
          <span className="muted small">At once</span>
          <input className="input input-sm" type="number" min={1} max={maxConc} value={concurrency} aria-label="Concurrency" onChange={(e) => setConcurrency(Math.min(maxConc, Math.max(1, Number(e.target.value) || 1)))} />
        </label>
        <span className="muted small">Plan: {fmtNum(limits.worker_runs_per_day)} runs per day, up to {fmtNum(limits.worker_max_requests)} requests each.</span>
        <span className="grow" />
        <button type="button" className="btn btn-primary" disabled={running || !tab} onClick={() => void run()}>
          {running ? 'Running...' : 'Run from regions'}
        </button>
      </div>

      {current && <RunView run={current} />}

      <h4 className="subhead">Saved runs</h4>
      <div className="run-list">
        {runs.length === 0 && <p className="empty-note">Remote runs you make are saved here, and sync to your other computers.</p>}
        {runs.map((r) => (
          <div key={r.id} className="run-row clickable" onClick={() => setCurrent(r)}>
            <span className="muted small">{formatDateTime(r.time)}</span>
            <span className={'method-badge m-' + r.method.toLowerCase()}>{r.method}</span>
            <span className="run-name mono">{r.url}</span>
            <span className="muted small">{r.results.map((x) => x.region).join(', ')}</span>
            <button
              type="button"
              className="icon-btn"
              aria-label="Delete run"
              onClick={(e) => {
                e.stopPropagation()
                void api.deleteRemoteRun(r.id).then(() => {
                  if (current?.id === r.id) setCurrent(null)
                  return refreshRuns()
                })
              }}
            >
              <Icon name="trash" size={13} />
            </button>
          </div>
        ))}
      </div>
    </div>
  )
}

function RunView({ run }: { run: RemoteRun }) {
  return (
    <div className="stack">
      <h4 className="subhead">Result: {run.method} {run.url}</h4>
      {run.results.map((r) => (
        <ResultRow key={r.region} r={r} />
      ))}
    </div>
  )
}

function ResultRow({ r }: { r: RemoteRegionResult }) {
  const [open, setOpen] = useState(false)
  return (
    <div className="mock-route">
      <div className="row gap">
        <strong className="region-name">{r.region}</strong>
        {r.status > 0 ? <span className={'status-text ' + statusClass(r.status)}>{r.status}</span> : <span className="pill pill-err">failed</span>}
        {r.status > 0 && (
          <span className="muted small mono">
            min {formatMs(r.minMs)} · avg {formatMs(r.avgMs)} · p95 {formatMs(r.p95Ms)} · max {formatMs(r.maxMs)}
          </span>
        )}
        {r.remoteIp && <span className="muted small mono">{r.remoteIp}</span>}
        <span className="grow" />
        {r.status > 0 && <button type="button" className="btn btn-sm" onClick={() => setOpen(!open)}>{open ? 'Hide' : 'Details'}</button>}
      </div>
      {r.error && <p className="small" style={{ color: 'var(--danger)', margin: '4px 0 0' }}>{r.error}</p>}
      {open && (
        <div className="stack" style={{ paddingTop: 8 }}>
          <div className="timing-table">
            <span className="muted small">#</span><span className="muted small">DNS</span><span className="muted small">Connect</span>
            <span className="muted small">TLS</span><span className="muted small">First byte</span><span className="muted small">Total</span>
            {r.samples.map((s, i) => (
              <span key={i} className="contents">
                <span className="muted small">{i + 1}</span><span className="mono small">{formatMs(s.dns)}</span>
                <span className="mono small">{formatMs(s.connect)}</span><span className="mono small">{formatMs(s.tls)}</span>
                <span className="mono small">{formatMs(s.ttfb)}</span><span className="mono small">{formatMs(s.total)}</span>
              </span>
            ))}
          </div>
          <span className="field-label">Response body{r.bodyCutOff ? ' (first 256 KB)' : ''}</span>
          <textarea className="code-area" style={{ minHeight: 110 }} readOnly value={r.body} aria-label="Remote response body" spellCheck={false} />
        </div>
      )}
    </div>
  )
}
