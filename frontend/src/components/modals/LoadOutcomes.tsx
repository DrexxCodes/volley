import { useState } from 'react'
import type { StepOutcome } from '../../types/models'
import { formatMs } from '../../utils/format'
import { statusClass } from '../common/Badge'

// The newest requests first; click one to see what was sent and returned.
export function LoadOutcomes({ items }: { items: StepOutcome[] }) {
  const [open, setOpen] = useState<StepOutcome | null>(null)
  const [onlyFailed, setOnlyFailed] = useState(false)
  const shown = items.filter((o) => !onlyFailed || !o.ok).slice(-150).reverse()

  return (
    <div className="stack">
      <div className="row gap">
        <h4 className="subhead grow">Requests as they happen</h4>
        <label className="check"><input type="checkbox" checked={onlyFailed} onChange={(e) => setOnlyFailed(e.target.checked)} /> Failures only</label>
      </div>
      <div className="run-list load-feed">
        {shown.length === 0 && <p className="empty-note pad">Nothing to show yet.</p>}
        {shown.map((o) => (
          <button key={`${o.iteration}-${o.step}`} type="button" className="run-row load-row" onClick={() => setOpen(o)}>
            <span className="muted small">#{o.iteration}.{o.step + 1}</span>
            <span className={'method-badge m-' + o.method.toLowerCase()}>{o.method}</span>
            <span className="run-name">{o.name}{o.error && <span className="json-bad small"> {o.error}</span>}</span>
            <span className={'status-text ' + statusClass(o.status)}>{o.status || 'failed'}</span>
            <span className="muted small">{formatMs(o.ms)}</span>
          </button>
        ))}
      </div>
      {open && (
        <div className="stack">
          <div className="row gap">
            <strong className="mono grow load-url">#{open.iteration}.{open.step + 1} {open.method} {open.url}</strong>
            <button type="button" className="btn btn-sm" onClick={() => setOpen(null)}>Hide</button>
          </div>
          {open.error && <p className="small json-bad">{open.error}</p>}
          {([['Sent body', open.requestBody], ['Response body', open.responseBody], ['Script logs', (open.logs ?? []).join('\n')]] as const).map(
            ([title, text]) => text && (
              <div key={title}>
                <span className="field-label">{title}</span>
                <pre className="mirror-pre mono load-pre">{text}</pre>
              </div>
            ),
          )}
        </div>
      )}
    </div>
  )
}
