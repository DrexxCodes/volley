import type { Capture, CaptureSource, Request } from '../../types/models'
import { newCapture } from '../../utils/defaults'
import { Icon } from '../common/Icon'
import type { UpdateRequest } from './types'

export function CapturesTab({ req, update }: { req: Request; update: UpdateRequest }) {
  const rows = req.captures ?? []
  const set = (id: string, p: Partial<Capture>) =>
    update((r) => ({ ...r, captures: (r.captures ?? []).map((c) => (c.id === id ? { ...c, ...p } : c)) }))
  return (
    <div className="pane-pad">
      <p className="hint top">
        Extracted values are saved into the active environment, or into globals when no environment is selected. Use them
        later as {'{{variableName}}'}.
      </p>
      <div className="kv-table">
        {rows.map((c) => (
          <div key={c.id} className={'kv-row kv-capture' + (!c.enabled ? ' kv-off' : '')}>
            <input type="checkbox" checked={c.enabled} aria-label="Capture enabled" onChange={(e) => set(c.id, { enabled: e.target.checked })} />
            <input className="input mono" value={c.variable} placeholder="Variable name" aria-label="Variable name" onChange={(e) => set(c.id, { variable: e.target.value })} />
            <select className="select" value={c.source} aria-label="Source" onChange={(e) => set(c.id, { source: e.target.value as CaptureSource })}>
              <option value="json">JSON path</option>
              <option value="header">Header</option>
              <option value="regex">Regex (body)</option>
            </select>
            <input
              className="input mono"
              value={c.path}
              aria-label="Path"
              placeholder={c.source === 'json' ? 'data.token' : c.source === 'header' ? 'X-Request-Id' : 'token=(\\w+)'}
              onChange={(e) => set(c.id, { path: e.target.value })}
            />
            <button type="button" className="icon-btn" aria-label="Delete capture" onClick={() => update((r) => ({ ...r, captures: (r.captures ?? []).filter((x) => x.id !== c.id) }))}>
              <Icon name="x" size={14} />
            </button>
          </div>
        ))}
      </div>
      <button type="button" className="btn btn-sm" onClick={() => update((r) => ({ ...r, captures: [...(r.captures ?? []), newCapture()] }))}>
        <Icon name="plus" size={13} /> Add capture
      </button>
    </div>
  )
}
