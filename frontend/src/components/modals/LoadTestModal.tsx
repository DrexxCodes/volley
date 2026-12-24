import { useEffect, useState } from 'react'
import type React from 'react'
import { api, onEvent } from '../../bridge/api'
import type { LoadProgress, LoadResult, Request, StepOutcome } from '../../types/models'
import { useStore } from '../../store/createStore'
import { getTab } from '../../store/tabs'
import { errMsg, toast } from '../../store/toasts'
import { workspaceStore } from '../../store/workspace'
import { formatBytes, formatMs } from '../../utils/format'
import { newRequest } from '../../utils/defaults'
import { downloadText, readFileText } from '../../utils/download'
import { parseFlow } from '../../utils/flowFile'
import { compileSteps } from '../../utils/loadScript'
import { loadPref, savePref } from '../../utils/storage'
import { uid } from '../../utils/id'
import { listRequests } from '../../utils/tree'
import { Select } from '../common/Select'
import { LoadChart } from './LoadChart'
import { LoadOutcomes } from './LoadOutcomes'
import { LoadStepEditor } from './LoadStepEditor'
import { Modal } from './Modal'
import { hasAcceptedLoadTestTerms, LoadTestAgreement } from './LoadTestAgreement'
import { Stat } from './RunnerModal'

// A saved copy of a request, ready to be a step.
function asStep(r: Request): Request {
  return { ...structuredClone(r), id: uid() }
}

export function LoadTestModal({ path, tabId, onClose }: { path?: string; tabId?: string; onClose: () => void }) {
  const [agreed, setAgreed] = useState(hasAcceptedLoadTestTerms)
  const tree = useStore(workspaceStore, (s) => s.tree)
  const requests = listRequests(tree)
  const [steps, setSteps] = useState<Request[]>(() => {
    const tab = tabId ? getTab(tabId) : undefined
    if (tab?.request.url) return [asStep(tab.request)]
    const saved = loadPref<Request[]>('loadFlow', [])
    return saved.length ? saved : [newRequest('http', 'Step 1')]
  })
  const [index, setIndex] = useState(0)
  const [pasting, setPasting] = useState<string | null>(null)
  const [feed, setFeed] = useState<StepOutcome[]>([])
  const step = steps[Math.min(index, steps.length - 1)]

  const change = (next: Request[], select = index) => {
    setSteps(next)
    setIndex(Math.max(0, Math.min(select, next.length - 1)))
    savePref('loadFlow', next)
  }
  const add = (r: Request) => change([...steps, r], steps.length)
  const addSaved = async (p: string) => {
    try {
      add(asStep(await api.getRequest(p)))
    } catch (e) {
      toast.error(errMsg(e))
    }
  }
  const moveUp = () => {
    const next = [...steps]
    ;[next[index - 1], next[index]] = [next[index], next[index - 1]]
    change(next, index - 1)
  }

  const importFlow = (json: string) => {
    try {
      const flow = parseFlow(json)
      change(flow.steps, 0)
      if (flow.concurrency !== undefined) setConcurrency(flow.concurrency)
      if (flow.durationSec !== undefined) setDurationSec(flow.durationSec)
      if (flow.totalRequests !== undefined) setTotalRequests(flow.totalRequests)
      setResult(null)
      setFeed([])
      setPasting(null)
      toast.success(`Imported ${flow.steps.length} steps. Check the URLs and scripts before you start.`)
    } catch (e) {
      toast.error(errMsg(e))
    }
  }
  // No file picker: closing one can crash WebView2 on Windows.
  const dropFile = async (e: React.DragEvent) => {
    e.preventDefault()
    const file = e.dataTransfer.files[0]
    if (!file) return
    try {
      setPasting(await readFileText(file))
    } catch (err) {
      toast.error(errMsg(err))
    }
  }
  const exportFlow = () =>
    downloadText(JSON.stringify({ concurrency, durationSec, totalRequests, steps }, null, 2), 'load-test.json', 'application/json')

  // Opened from a saved request: start with it.
  useEffect(() => {
    if (path) api.getRequest(path).then((r) => change([asStep(r)], 0)).catch((e) => toast.error(errMsg(e)))
  }, [path])
  const [concurrency, setConcurrency] = useState(10)
  const [durationSec, setDurationSec] = useState(10)
  const [totalRequests, setTotalRequests] = useState(0)
  const [running, setRunning] = useState(false)
  const [runId, setRunId] = useState('')
  const [progress, setProgress] = useState<LoadProgress[]>([])
  const [result, setResult] = useState<LoadResult | null>(null)

  useEffect(() => onEvent<LoadProgress>('loadtest:progress', (p) => setProgress((prev) => [...prev, p])), [])

  useEffect(() => onEvent<StepOutcome[]>('loadtest:steps', (b) => setFeed((p) => [...p, ...b].slice(-500))), [])

  const start = async () => {
    let compiled: Request[]
    try {
      compiled = compileSteps(steps)
    } catch (e) {
      toast.error(errMsg(e))
      return
    }
    const id = uid()
    setRunId(id)
    setProgress([])
    setFeed([])
    setResult(null)
    setRunning(true)
    try {
      setResult(await api.runLoadFlow({ path: '', concurrency, durationSec, totalRequests, steps: compiled }, id))
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setRunning(false)
    }
  }

  const last = progress[progress.length - 1]
  if (!agreed) return <LoadTestAgreement onAccept={() => setAgreed(true)} onClose={onClose} />

  return (
    <Modal
      title="Load test"
      onClose={onClose}
      width={1240}
      className="modal-tall"
      footer={
        <>
          {running ? (
            <button type="button" className="btn btn-danger" onClick={() => void api.cancel(runId).catch(() => undefined)}>Cancel</button>
          ) : (
            <button type="button" className="btn btn-primary" disabled={steps.some((s) => !s.url.trim())} onClick={() => void start()}>Start</button>
          )}
          <button type="button" className="btn" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        {pasting !== null && !running && (
          <div className="stack">
            <textarea
              className="input mono"
              rows={8}
              spellCheck={false}
              autoFocus
              value={pasting}
              aria-label="Flow JSON"
              placeholder="Paste your flow JSON here, or drag the .json file onto this box"
              onChange={(e) => setPasting(e.target.value)}
              onDragOver={(e) => e.preventDefault()}
              onDrop={(e) => void dropFile(e)}
            />
            <div className="row gap">
              <button type="button" className="btn btn-sm btn-primary" disabled={!pasting.trim()} onClick={() => importFlow(pasting)}>Load steps</button>
              <button type="button" className="btn btn-sm" onClick={() => setPasting(null)}>Cancel</button>
            </div>
          </div>
        )}
        <div className="load-builder">
          <div className="stack">
            <span className="field-label">Steps, run in order. One full pass counts as one.</span>
            {steps.map((r, i) => (
              <button key={r.id} type="button" className={'btn btn-sm load-step-pick' + (i === index ? ' on' : '')} onClick={() => setIndex(i)}>
                <span className="muted">{i + 1}</span>
                <span className={'method-badge m-' + r.method.toLowerCase()}>{r.method}</span>
                <span className="grow">{r.name}</span>
              </button>
            ))}
            <div className="row gap">
              <button type="button" className="btn btn-sm" disabled={running} onClick={() => setPasting((p) => (p === null ? '' : null))}>Import JSON</button>
              <button type="button" className="btn btn-sm" onClick={exportFlow}>Export JSON</button>
            </div>
            <button type="button" className="btn btn-sm" disabled={running} onClick={() => add(newRequest('http', `Step ${steps.length + 1}`))}>Add step</button>
            {requests.length > 0 && (
              <Select value="" ariaLabel="Add a saved request" disabled={running} options={[{ value: '', label: 'Add saved request…' }, ...requests.map((r) => ({ value: r.path, label: r.label }))]} onChange={(p) => p && void addSaved(p)} />
            )}
            <div className="row gap">
              <button type="button" className="btn btn-sm" disabled={running || index === 0} onClick={moveUp}>Move up</button>
              <button type="button" className="btn btn-sm" disabled={running} onClick={() => add(asStep({ ...step, name: step.name + ' copy' }))}>Copy</button>
              <button type="button" className="btn btn-sm" disabled={running || steps.length === 1} onClick={() => change(steps.filter((_, i) => i !== index))}>Remove</button>
            </div>
          </div>
          <fieldset className="load-fieldset" disabled={running}>
            <LoadStepEditor key={step.id} req={step} update={(fn) => change(steps.map((r) => (r.id === step.id ? fn(r) : r)))} />
          </fieldset>
        </div>
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Virtual users at once</span>
            <input className="input" type="number" min={1} value={concurrency} disabled={running} onChange={(e) => setConcurrency(Math.max(1, Number(e.target.value) || 1))} />
          </label>
          <label className="field">
            <span className="field-label">Duration (seconds, 0 for no limit)</span>
            <input className="input" type="number" min={0} value={durationSec} disabled={running} onChange={(e) => setDurationSec(Math.max(0, Number(e.target.value) || 0))} />
          </label>
          <label className="field">
            <span className="field-label">Total passes (0 for no limit)</span>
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
        {(running || result) && <LoadChart progress={progress} result={result} />}
        {(running || feed.length > 0) && <LoadOutcomes items={feed} />}
        {result && (
          <>
            {result.steps && (
              <table className="data-table">
                <thead><tr><th>Step</th><th>Requests</th><th>Failed</th><th>Avg</th><th>p95</th></tr></thead>
                <tbody>
                  {result.steps.map((s, i) => (
                    <tr key={i}><td>{i + 1}. {s.name}</td><td>{s.count}</td><td>{s.errors}</td><td>{formatMs(s.avgMs)}</td><td>{formatMs(s.p95Ms)}</td></tr>
                  ))}
                </tbody>
              </table>
            )}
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
