import { useEffect, useState } from 'react'
import { api, onEvent } from '../../bridge/api'
import type { LoadProgress, LoadResult } from '../../types/models'
import { useStore } from '../../store/createStore'
import { getTab } from '../../store/tabs'
import { errMsg, toast } from '../../store/toasts'
import { workspaceStore } from '../../store/workspace'
import { formatBytes, formatMs } from '../../utils/format'
import { uid } from '../../utils/id'
import { listRequests } from '../../utils/tree'
import { LineChart } from '../common/LineChart'
import { Select } from '../common/Select'
import { Modal } from './Modal'
import { hasAcceptedLoadTestTerms, LoadTestAgreement } from './LoadTestAgreement'
import { Stat } from './RunnerModal'

const TAB_TARGET = '__tab__'

export function LoadTestModal({ path, tabId, onClose }: { path?: string; tabId?: string; onClose: () => void }) {
  const [agreed, setAgreed] = useState(hasAcceptedLoadTestTerms)
  const tree = useStore(workspaceStore, (s) => s.tree)
  const requests = listRequests(tree)
  const tab = tabId ? getTab(tabId) : undefined
  const [target, setTarget] = useState(path ?? (tab ? TAB_TARGET : (requests[0]?.path ?? '')))
  const [concurrency, setConcurrency] = useState(10)
  const [durationSec, setDurationSec] = useState(10)
  const [totalRequests, setTotalRequests] = useState(0)
  const [running, setRunning] = useState(false)
  const [runId, setRunId] = useState('')
  const [progress, setProgress] = useState<LoadProgress[]>([])
  const [result, setResult] = useState<LoadResult | null>(null)

  useEffect(() => onEvent<LoadProgress>('loadtest:progress', (p) => setProgress((prev) => [...prev, p])), [])

  const options = [
    ...(tab ? [{ value: TAB_TARGET, label: 'Current tab: ' + tab.request.name }] : []),
    ...requests.map((r) => ({ value: r.path, label: r.label })),
  ]

  const start = async () => {
    const id = uid()
    setRunId(id)
    setProgress([])
    setResult(null)
    setRunning(true)
    try {
      const cfg =
        target === TAB_TARGET && tab
          ? { path: '', request: tab.request, concurrency, durationSec, totalRequests }
          : { path: target, concurrency, durationSec, totalRequests }
      setResult(await api.runLoadTest(cfg, id))
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setRunning(false)
    }
  }

  const last = progress[progress.length - 1]
  const series = result?.series ?? []
  const rpsValues = result ? series.map((s) => s.count) : progress.map((p) => p.rps)
  const latValues = result ? series.map((s) => s.avgMs) : progress.map((p) => p.avgMs)

  if (!agreed) return <LoadTestAgreement onAccept={() => setAgreed(true)} onClose={onClose} />

  return (
    <Modal
      title="Load test"
      onClose={onClose}
      width={800}
      className="modal-tall"
      footer={
        <>
          {running ? (
            <button type="button" className="btn btn-danger" onClick={() => void api.cancel(runId).catch(() => undefined)}>Cancel</button>
          ) : (
            <button type="button" className="btn btn-primary" disabled={target === ''} onClick={() => void start()}>Start</button>
          )}
          <button type="button" className="btn" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        <div className="form-grid">
          <label className="field span2">
            <span className="field-label">Request</span>
            <Select value={target} ariaLabel="Load test target" disabled={running} options={options} onChange={setTarget} />
          </label>
          <label className="field">
            <span className="field-label">Concurrency</span>
            <input className="input" type="number" min={1} value={concurrency} disabled={running} onChange={(e) => setConcurrency(Math.max(1, Number(e.target.value) || 1))} />
          </label>
          <label className="field">
            <span className="field-label">Duration (seconds, 0 for no limit)</span>
            <input className="input" type="number" min={0} value={durationSec} disabled={running} onChange={(e) => setDurationSec(Math.max(0, Number(e.target.value) || 0))} />
          </label>
          <label className="field">
            <span className="field-label">Total requests (0 for no limit)</span>
            <input className="input" type="number" min={0} value={totalRequests} disabled={running} onChange={(e) => setTotalRequests(Math.max(0, Number(e.target.value) || 0))} />
          </label>
        </div>
        {!result && last && (
          <div className="stat-row">
            <Stat label="Elapsed" value={last.elapsedSec.toFixed(0) + ' s'} />
            <Stat label="Sent" value={String(last.sent)} />
            <Stat label="Success" value={String(last.success)} tone="ok" />
            <Stat label="Errors" value={String(last.errors)} tone={last.errors > 0 ? 'err' : ''} />
            <Stat label="RPS" value={last.rps.toFixed(1)} />
            <Stat label="Avg latency" value={formatMs(last.avgMs)} />
          </div>
        )}
        {(running || result) && (
          <LineChart
            series={[
              { label: result ? 'Requests per second' : 'RPS', color: '#22C55E', values: rpsValues },
              { label: 'Avg latency (ms)', color: '#F59E0B', values: latValues },
            ]}
          />
        )}
        {result && (
          <>
            {result.cancelled && <div className="callout callout-warn">The test was cancelled.</div>}
            <div className="stat-row">
              <Stat label="Total" value={String(result.total)} />
              <Stat label="Success" value={String(result.success)} tone="ok" />
              <Stat label="Errors" value={String(result.errors)} tone={result.errors > 0 ? 'err' : ''} />
              <Stat label="RPS" value={result.rps.toFixed(1)} />
              <Stat label="Duration" value={result.durationSec.toFixed(1) + ' s'} />
              <Stat label="Data" value={formatBytes(result.bytesTotal)} />
            </div>
            <table className="data-table">
              <thead>
                <tr><th>Min</th><th>Avg</th><th>p50</th><th>p90</th><th>p95</th><th>p99</th><th>Max</th></tr>
              </thead>
              <tbody>
                <tr>
                  {[result.minMs, result.avgMs, result.p50Ms, result.p90Ms, result.p95Ms, result.p99Ms, result.maxMs].map((v, i) => (
                    <td key={i} className="mono">{formatMs(v)}</td>
                  ))}
                </tr>
              </tbody>
            </table>
            <h4 className="subhead">Status codes</h4>
            <div className="row gap wrap">
              {Object.entries(result.statusCodes ?? {}).map(([code, n]) => (
                <span key={code} className="pill pill-muted">{code}: {n}</span>
              ))}
            </div>
            {Object.keys(result.errorSamples ?? {}).length > 0 && (
              <>
                <h4 className="subhead">Error samples</h4>
                <ul className="plain-list">
                  {Object.entries(result.errorSamples).map(([msg, n]) => (
                    <li key={msg} className="json-bad small">{n} x {msg}</li>
                  ))}
                </ul>
              </>
            )}
          </>
        )}
      </div>
    </Modal>
  )
}
