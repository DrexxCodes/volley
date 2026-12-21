import type { FormField } from '../../types/models'
import { Icon } from '../common/Icon'

interface Props {
  fields: FormField[]
  onChange: (fields: FormField[]) => void
}

export function MultipartTable({ fields, onChange }: Props) {
  const patch = (i: number, p: Partial<FormField>) => {
    if (i >= fields.length) {
      onChange([...fields, { key: '', value: '', type: 'text', enabled: true, ...p }])
      return
    }
    onChange(fields.map((f, idx) => (idx === i ? { ...f, ...p } : f)))
  }
  const rows: Array<FormField | null> = [...fields, null]
  return (
    <div className="kv-table">
      <div className="kv-row kv-multipart kv-head">
        <span />
        <span>Key</span>
        <span>Type</span>
        <span>Value or file path</span>
        <span />
      </div>
      {rows.map((f, i) => {
        const ghost = f === null
        const r: FormField = f ?? { key: '', value: '', type: 'text', enabled: true }
        return (
          <div key={i} className={'kv-row kv-multipart' + (ghost ? ' kv-ghost' : '') + (!r.enabled ? ' kv-off' : '')}>
            <input
              type="checkbox"
              checked={ghost ? false : r.enabled}
              disabled={ghost}
              aria-label={'field ' + (i + 1) + ' enabled'}
              onChange={(e) => patch(i, { enabled: e.target.checked })}
            />
            <input className="input mono" value={r.key} placeholder="Key" aria-label={'field ' + (i + 1) + ' key'} onChange={(e) => patch(i, { key: e.target.value })} />
            <select className="select" value={r.type} aria-label={'field ' + (i + 1) + ' type'} onChange={(e) => patch(i, { type: e.target.value === 'file' ? 'file' : 'text' })}>
              <option value="text">Text</option>
              <option value="file">File</option>
            </select>
            <input
              className="input mono"
              value={r.value}
              placeholder={r.type === 'file' ? '/path/to/file' : 'Value'}
              aria-label={'field ' + (i + 1) + ' value'}
              onChange={(e) => patch(i, { value: e.target.value })}
            />
            {ghost ? (
              <span />
            ) : (
              <button type="button" className="icon-btn" aria-label={'Delete field ' + (i + 1)} onClick={() => onChange(fields.filter((_, idx) => idx !== i))}>
                <Icon name="x" size={14} />
              </button>
            )}
          </div>
        )
      })}
      <p className="hint">File rows take a path on your machine. The path is read by the Volley backend when the request is sent.</p>
    </div>
  )
}
