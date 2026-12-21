import type { KeyValue } from '../../types/models'
import { copyText } from '../../utils/download'
import { toast } from '../../store/toasts'

export function HeadersView({ headers }: { headers: KeyValue[] }) {
  if (headers.length === 0) return <p className="empty-note pad">No headers.</p>
  return (
    <div className="pad">
      <table className="data-table">
        <thead>
          <tr>
            <th>Name</th>
            <th>Value (click to copy)</th>
          </tr>
        </thead>
        <tbody>
          {headers.map((h, i) => (
            <tr key={i}>
              <td className="mono nowrap">{h.key}</td>
              <td
                className="mono copyable"
                onClick={async () => {
                  if (await copyText(h.value)) toast.success('Copied value')
                }}
              >
                {h.value}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
