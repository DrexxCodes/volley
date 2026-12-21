import { useEffect, useState } from 'react'
import { api, onEvent } from '../../bridge/api'
import type { RunResult, RunSummary } from '../../types/models'
import { useStore } from '../../store/createStore'
import { errMsg, toast } from '../../store/toasts'
import { workspaceStore } from '../../store/workspace'
import { formatMs } from '../../utils/format'
import { uid } from '../../utils/id'
import { listRunnable } from '../../utils/tree'
import { statusClass } from '../common/Badge'
import { Select } from '../common/Select'
import { Spinner } from '../common/Spinner'
import { Modal } from './Modal'

export function RunnerModal({ path, onClose }: { path?: string; onClose: () => void }) {
  const tree = useStore(workspaceStore, (s) => s.tree)
  const options = listRunnable(tree)
  const [target, setTarget] = useState(path ?? options[0]?.path ?? '')
  const [iterations, setIterations] = useState(1)
  const [delayMs, setDelayMs] = useState(0)
  const [stopOnFail, setStopOnFail] = useState(false)
  const [running, setRunning] = useState(false)
  const [runId, setRunId] = useState('')
  const [results, setResults] = useState<RunResult[]>([])
  const [summary, setSummary] = useState<RunSummary | null>(null)

  useEffect(() => onEvent<RunResult>('runner:progress', (r) => setResults((prev) => [...prev, r])), [])

  const start = async () => {
    const id = uid()
    setRunId(id)
    setResults([])
    setSummary(null)
    setRunning(true)
    try {
      const s = await api.runCollection({ path: target, iterations, delayMs, stopOnFail }, id)
      setSummary(s)
      if (s.results?.length) setResults(s.results)
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setRunning(false)
    }
  }

  return (
    <Modal
      title="Collection runner"
      onClose={onClose}
      width={780}
      className="modal-tall"
      footer={
        <>
          {running ? (
            <button type="button" className="btn btn-danger" onClick={() => void api.cancel(runId).catch(() => undefined)}>Cancel run</button>
          ) : (
            <button type="button" className="btn btn-primary" disabled={target === ''} onClick={() => void start()}>Run</button>
          )}
          <button type="button" className="btn" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        <div className="form-grid">
          <label className="field span2">
            <span className="field-label">Target</span>
            <Select value={target} ariaLabel="Run target" disabled={running} options={options.map((o) => ({ value: o.path, label: o.label + ' (' + o.type + ')' }))} onChange={setTarget} />
          </label>
          <label className="field">
            <span className="field-label">Iterations</span>
            <input className="input" type="number" min={1} value={iterations} disabled={running} onChange={(e) => setIterations(Math.max(1, Number(e.target.value) || 1))} />
          </label>
          <label className="field">
            <span className="field-label">Delay between requests (ms)</span>
            <input className="input" type="number" min={0} value={delayMs} disabled={running} onChange={(e) => setDelayMs(Math.max(0, Number(e.target.value) || 0))} />
          </label>
          <label className="check"><input type="checkbox" checked={stopOnFail} disabled={running} onChange={(e) => setStopOnFail(e.target.checked)} /> Stop on first failure</label>
        </div>
        {summary && (
          <div className="stat-row">
            <Stat label="Requests passed" value={String(summary.total - summary.failed)} tone="ok" />
            <Stat label="Requests failed" value={String(summary.failed)} tone={summary.failed > 0 ? 'err' : ''} />
            <Stat label="Tests passed" value={String(summary.testsPassed)} tone="ok" />
            <Stat label="Tests failed" value={String(summary.testsFailed)} tone={summary.testsFailed > 0 ? 'err' : ''} />
            <Stat label="Duration" value={formatMs(summary.durationMs)} />
          </div>
        )}
        {summary?.cancelled && <div className="callout callout-warn">The run was cancelled.</div>}
        {running && (
          <div className="row gap muted">
            <Spinner size={13} /> Running... {results.length} finished
          </div>
        )}
        <div className="run-list">
          {results.map((r, i) => (
            <div key={i} className="run-row">
              <span className="muted small">#{r.iteration}</span>
              <span className={'method-badge m-' + r.method.toLowerCase()}>{r.method}</span>
              <span className="run-name" title={r.url}>{r.name}</span>
              <span className={'status-text ' + statusClass(r.status, Boolean(r.error))}>{r.status === 0 ? 'Error' : r.status}</span>
              <span className="muted small">{formatMs(r.timeMs)}</span>
              <span className={r.failed > 0 ? 'json-bad small' : 'json-ok small'}>{r.passed + '/' + (r.passed + r.failed) + ' tests'}</span>
              {r.error && <span className="json-bad small run-err">{r.error}</span>}
            </div>
          ))}
          {results.length === 0 && !running && <p className="empty-note">Results appear here while the run progresses.</p>}
        </div>
      </div>
    </Modal>
  )
}

export function Stat({ label, value, tone = '' }: { label: string; value: string; tone?: string }) {
  return (
    <div className={'stat ' + (tone ? 'stat-' + tone : '')}>
      <div className="stat-value">{value}</div>
      <div className="stat-label">{label}</div>
    </div>
  )
}
