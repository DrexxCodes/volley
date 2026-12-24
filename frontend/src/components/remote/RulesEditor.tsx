import { useState } from 'react'
import type { PlanLimits, TunnelRules } from '../../types/models'
import { KeyValueTable } from '../common/KeyValueTable'
import { METHODS } from './limits'

interface Props {
  rules: TunnelRules
  limits: PlanLimits
  onChange: (r: TunnelRules) => void
}

// Edits the rules of a tunnel. The gates (key, IPs, methods, CORS) are
// enforced by the relay and need a plan with access rules; the request edits
// (headers, user agent, timeout) always work.
export function RulesEditor({ rules, limits, onChange }: Props) {
  const [showKey, setShowKey] = useState(false)
  const set = (p: Partial<TunnelRules>) => onChange({ ...rules, ...p })
  const gated = limits.access_rules
  const toggleMethod = (m: string) => {
    const has = rules.allowedMethods.includes(m)
    set({ allowedMethods: has ? rules.allowedMethods.filter((x) => x !== m) : [...rules.allowedMethods, m] })
  }
  const maxTimeout = limits.max_timeout_sec > 0 ? limits.max_timeout_sec : 3600

  return (
    <div className="stack">
      <div className={'rule-block stack' + (gated ? '' : ' locked')}>
        <div className="row gap">
          <h4 className="subhead grow">Who can call this tunnel</h4>
          {!gated && <span className="pill pill-warn">Not in your plan</span>}
        </div>
        <div className="form-grid">
          <label className="stack">
            <span className="field-label">API key header</span>
            <input className="input mono" disabled={!gated} value={rules.apiKeyHeader} aria-label="API key header" onChange={(e) => set({ apiKeyHeader: e.target.value })} />
          </label>
          <label className="stack">
            <span className="field-label">API key (empty means open)</span>
            <div className="row gap">
              <input className="input mono grow" disabled={!gated} type={showKey ? 'text' : 'password'} value={rules.apiKey} aria-label="API key" autoComplete="off" onChange={(e) => set({ apiKey: e.target.value })} />
              <button type="button" className="btn btn-sm" disabled={!gated} onClick={() => setShowKey(!showKey)}>{showKey ? 'Hide' : 'Show'}</button>
            </div>
          </label>
          <label className="stack span2">
            <span className="field-label">Allowed IPs or ranges, one per line (empty means everyone)</span>
            <textarea className="code-area" style={{ minHeight: 56 }} disabled={!gated} spellCheck={false} value={rules.allowedIps.join('\n')} aria-label="Allowed IPs" placeholder={'203.0.113.7\n10.0.0.0/8'} onChange={(e) => set({ allowedIps: e.target.value.split('\n').map((x) => x.trim()).filter(Boolean) })} />
          </label>
        </div>
        <div className="stack">
          <span className="field-label">Allowed methods (none ticked means all)</span>
          <div className="row gap wrap">
            {METHODS.map((m) => (
              <label key={m} className="check">
                <input type="checkbox" disabled={!gated} checked={rules.allowedMethods.includes(m)} onChange={() => toggleMethod(m)} /> {m}
              </label>
            ))}
          </div>
        </div>
        <label className="check">
          <input type="checkbox" disabled={!gated} checked={rules.cors} onChange={(e) => set({ cors: e.target.checked })} />
          Answer browser CORS requests (adds Access-Control headers)
        </label>
      </div>

      <h4 className="subhead">What your local server receives</h4>
      <div className="form-grid">
        <label className="stack">
          <span className="field-label">User agent (replaces the caller's)</span>
          <input className="input" value={rules.userAgent} aria-label="User agent" placeholder="Keep the caller's" onChange={(e) => set({ userAgent: e.target.value })} />
        </label>
        <label className="stack">
          <span className="field-label">Timeout in seconds (up to {maxTimeout})</span>
          <input className="input" type="number" min={1} max={maxTimeout} value={rules.timeoutSec} aria-label="Timeout" onChange={(e) => set({ timeoutSec: Math.min(maxTimeout, Math.max(1, Number(e.target.value) || 30)) })} />
        </label>
        <label className="stack">
          <span className="field-label">Host header (empty keeps the tunnel address)</span>
          <input className="input mono" value={rules.hostHeader} aria-label="Host header" placeholder="localhost:3000" onChange={(e) => set({ hostHeader: e.target.value })} />
        </label>
        <label className="stack">
          <span className="field-label">Remove headers, comma separated</span>
          <input className="input mono" value={rules.removeHeaders.join(', ')} aria-label="Remove headers" placeholder="Cookie, X-Debug" onChange={(e) => set({ removeHeaders: e.target.value.split(',').map((x) => x.trim()).filter(Boolean) })} />
        </label>
      </div>
      <span className="field-label">Add or replace headers</span>
      <KeyValueTable rows={rules.addHeaders} onChange={(rows) => set({ addHeaders: rows })} headerNames allowBulk={false} keyPlaceholder="Header" ariaPrefix="tunnel header" />
    </div>
  )
}
