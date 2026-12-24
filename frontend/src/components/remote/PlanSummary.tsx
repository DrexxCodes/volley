import type { CloudStatus } from '../../types/models'
import { LIMIT_ROWS } from './limits'

// The limits of the linked account's plan, as returned by the server.
export function PlanSummary({ status }: { status: CloudStatus }) {
  return (
    <div className="plan-grid">
      {LIMIT_ROWS.map((r) => (
        <div key={r.label} className="plan-row">
          <span className="muted">{r.label}</span>
          <span className="mono">{r.value(status.limits)}</span>
        </div>
      ))}
    </div>
  )
}
