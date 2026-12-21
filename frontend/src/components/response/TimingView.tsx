import type { Timing } from '../../types/models'
import { formatMs } from '../../utils/format'

const PHASES: Array<{ key: keyof Omit<Timing, 'total'>; label: string; tip: string }> = [
  { key: 'dns', label: 'DNS lookup', tip: 'Time spent resolving the host name to an IP address.' },
  { key: 'tcp', label: 'TCP connect', tip: 'Time to open the TCP connection to the server.' },
  { key: 'tls', label: 'TLS handshake', tip: 'Time to negotiate encryption (HTTPS only).' },
  { key: 'send', label: 'Send', tip: 'Time to write the request to the connection.' },
  { key: 'wait', label: 'Wait (TTFB)', tip: 'Time until the first byte of the response arrived. Mostly server processing time.' },
  { key: 'download', label: 'Download', tip: 'Time to read the response body.' },
]

export function TimingView({ timing }: { timing: Timing }) {
  const sum = PHASES.reduce((a, p) => a + Math.max(0, timing[p.key]), 0)
  const denom = sum > 0 ? sum : 1
  return (
    <div className="pad">
      <div className="waterfall" role="img" aria-label="Request timing breakdown">
        {PHASES.filter((p) => timing[p.key] > 0).map((p) => (
          <div
            key={p.key}
            className={'wf-seg ph-' + p.key}
            style={{ width: (timing[p.key] / denom) * 100 + '%' }}
            title={p.label + ': ' + formatMs(timing[p.key])}
          />
        ))}
      </div>
      <table className="data-table timing-table">
        <tbody>
          {PHASES.map((p) => (
            <tr key={p.key} className={timing[p.key] <= 0 ? 'zero' : ''}>
              <td>
                <span className={'swatch ph-' + p.key} /> {p.label}
              </td>
              <td className="num">{formatMs(timing[p.key])}</td>
              <td className="num muted">{sum > 0 ? ((timing[p.key] / denom) * 100).toFixed(1) + '%' : '0%'}</td>
              <td className="muted small">{p.tip}</td>
            </tr>
          ))}
          <tr className="total">
            <td>Total</td>
            <td className="num">{formatMs(timing.total)}</td>
            <td />
            <td />
          </tr>
        </tbody>
      </table>
    </div>
  )
}
