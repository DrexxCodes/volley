import type { Response } from '../../types/models'
import { formatBytes } from '../../utils/format'
import { Icon } from '../common/Icon'

export function SentView({ res }: { res: Response }) {
  const s = res.sent
  return (
    <div className="pad stack">
      {res.unresolved.length > 0 && (
        <div className="callout callout-warn">
          <Icon name="warning" size={14} /> Unresolved variables: {res.unresolved.map((v) => '{{' + v + '}}').join(', ')}
        </div>
      )}
      <div className="kv-line">
        <strong>{s.method || '-'}</strong> <span className="mono break">{s.url || '-'}</span>
      </div>
      <h4 className="subhead">Headers</h4>
      {s.headers.length === 0 ? (
        <p className="empty-note">No headers were sent.</p>
      ) : (
        <table className="data-table">
          <tbody>
            {s.headers.map((h, i) => (
              <tr key={i}>
                <td className="mono nowrap">{h.key}</td>
                <td className="mono break">{h.value}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <h4 className="subhead">Body ({formatBytes(s.bodySize)})</h4>
      {s.body === '' ? <p className="empty-note">No body.</p> : <pre className="code-out wrap box">{s.body}</pre>}
    </div>
  )
}
