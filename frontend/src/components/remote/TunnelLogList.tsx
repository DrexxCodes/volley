import { api } from '../../bridge/api'
import { cloudStore } from '../../store/cloud'
import { useStore } from '../../store/createStore'
import { statusClass } from '../common/Badge'
import { formatBytes, formatClock, formatMs } from '../../utils/format'

// The requests that crossed the tunnel, newest first. Bodies are never kept.
export function TunnelLogList() {
  const logs = useStore(cloudStore, (s) => s.logs)
  return (
    <div className="stack">
      <div className="row gap">
        <h4 className="subhead grow">Traffic</h4>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => {
            void api.tunnelClearLogs()
            cloudStore.set({ logs: [] })
          }}
        >
          Clear
        </button>
      </div>
      <div className="run-list">
        {logs.length === 0 && <p className="empty-note">No requests yet. Send one to the public address.</p>}
        {[...logs].reverse().map((l, i) => (
          <div key={i} className="run-row" title={l.error || l.remoteIp}>
            <span className="muted small">{formatClock(l.time)}</span>
            <span className={'method-badge m-' + (l.method || 'get').toLowerCase()}>{l.method || '-'}</span>
            <span className="run-name mono">{l.path || l.error}</span>
            {l.blocked && <span className="pill pill-warn">blocked</span>}
            <span className={'status-text ' + statusClass(l.status)}>{l.status || ''}</span>
            {!l.blocked && <span className="muted small">{formatMs(l.durationMs)} · {formatBytes(l.bytesOut)}</span>}
          </div>
        ))}
      </div>
    </div>
  )
}
