import type { Request, RequestSettings } from '../../types/models'
import { useStore } from '../../store/createStore'
import { workspaceStore } from '../../store/workspace'
import type { UpdateRequest } from './types'

export function RequestSettingsTab({ req, update }: { req: Request; update: UpdateRequest }) {
  const g = useStore(workspaceStore, (s) => s.settings)
  const s = req.settings ?? {}
  const set = (p: Partial<RequestSettings>) => update((r) => ({ ...r, settings: { ...r.settings, ...p } }))

  return (
    <div className="pane-pad stack">
      <p className="hint top">Leave a setting on "Use global" to follow Settings, or override it for this request only.</p>
      <NumberOverride
        label="Timeout (ms)"
        value={s.timeoutMs}
        global={g.timeoutMs}
        onChange={(v) => set({ timeoutMs: v })}
      />
      <BoolOverride label="Follow redirects" value={s.followRedirects} global={g.followRedirects} onChange={(v) => set({ followRedirects: v })} />
      <NumberOverride label="Max redirects" value={s.maxRedirects} global={g.maxRedirects} onChange={(v) => set({ maxRedirects: v })} />
      <BoolOverride label="Verify TLS certificates" value={s.verifyTls} global={g.verifyTls} onChange={(v) => set({ verifyTls: v })} />
    </div>
  )
}

function NumberOverride({ label, value, global, onChange }: { label: string; value: number | null | undefined; global: number; onChange: (v: number | null) => void }) {
  const overridden = value !== null && value !== undefined
  return (
    <div className="override-row">
      <span className="override-label">{label}</span>
      <select
        className="select"
        aria-label={label + ' mode'}
        value={overridden ? 'override' : 'global'}
        onChange={(e) => onChange(e.target.value === 'override' ? global : null)}
      >
        <option value="global">Use global</option>
        <option value="override">Override</option>
      </select>
      <input
        className="input"
        type="number"
        aria-label={label}
        disabled={!overridden}
        placeholder={String(global)}
        value={overridden ? value : ''}
        onChange={(e) => onChange(Number(e.target.value))}
      />
    </div>
  )
}

function BoolOverride({ label, value, global, onChange }: { label: string; value: boolean | null | undefined; global: boolean; onChange: (v: boolean | null) => void }) {
  const cur = value === null || value === undefined ? 'global' : value ? 'yes' : 'no'
  return (
    <div className="override-row">
      <span className="override-label">{label}</span>
      <select
        className="select"
        aria-label={label}
        value={cur}
        onChange={(e) => onChange(e.target.value === 'global' ? null : e.target.value === 'yes')}
      >
        <option value="global">Use global ({global ? 'on' : 'off'})</option>
        <option value="yes">On</option>
        <option value="no">Off</option>
      </select>
    </div>
  )
}
