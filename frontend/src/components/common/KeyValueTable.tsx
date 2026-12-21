import { useState } from 'react'
import type { ChangeEvent } from 'react'
import type { KeyValue } from '../../types/models'
import { bulkToKv, COMMON_HEADERS, kvToBulk } from '../../utils/keyvalue'
import { Icon } from './Icon'

interface Props {
  rows: KeyValue[]
  onChange: (rows: KeyValue[]) => void
  keyPlaceholder?: string
  valuePlaceholder?: string
  showDescription?: boolean
  showSecret?: boolean
  headerNames?: boolean
  allowBulk?: boolean
  ariaPrefix?: string
}

// Editable key/value rows with an always-present empty row at the end.
export function KeyValueTable({
  rows,
  onChange,
  keyPlaceholder = 'Key',
  valuePlaceholder = 'Value',
  showDescription = false,
  showSecret = false,
  headerNames = false,
  allowBulk = true,
  ariaPrefix = 'row',
}: Props) {
  const [bulk, setBulk] = useState(false)
  const [bulkText, setBulkText] = useState('')

  const patch = (i: number, p: Partial<KeyValue>) => {
    if (i >= rows.length) {
      onChange([...rows, { key: '', value: '', enabled: true, ...p }])
      return
    }
    onChange(rows.map((r, idx) => (idx === i ? { ...r, ...p } : r)))
  }
  const remove = (i: number) => onChange(rows.filter((_, idx) => idx !== i))

  if (bulk) {
    return (
      <div className="kv-bulk">
        <div className="kv-toolbar">
          <span className="muted small">One per line as key:value. Start a line with # to disable it.</span>
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            onClick={() => {
              onChange(bulkToKv(bulkText, rows))
              setBulk(false)
            }}
          >
            Done
          </button>
        </div>
        <textarea
          className="code-area"
          style={{ minHeight: 140 }}
          value={bulkText}
          aria-label={ariaPrefix + ' bulk edit'}
          spellCheck={false}
          onChange={(e: ChangeEvent<HTMLTextAreaElement>) => setBulkText(e.target.value)}
        />
      </div>
    )
  }

  const cls = 'kv-row' + (showDescription ? ' kv-desc' : '') + (showSecret ? ' kv-secret' : '')
  const all = [...rows, null]
  return (
    <div className="kv-table">
      {allowBulk && (
        <div className="kv-toolbar">
          <span />
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            onClick={() => {
              setBulkText(kvToBulk(rows))
              setBulk(true)
            }}
          >
            Bulk edit
          </button>
        </div>
      )}
      {headerNames && (
        <datalist id="common-headers">
          {COMMON_HEADERS.map((h) => (
            <option key={h} value={h} />
          ))}
        </datalist>
      )}
      <div className={cls + ' kv-head'}>
        <span />
        <span>{keyPlaceholder}</span>
        <span>{valuePlaceholder}</span>
        {showDescription && <span>Description</span>}
        {showSecret && <span>Secret</span>}
        <span />
      </div>
      {all.map((row, i) => {
        const ghost = row === null
        const r: KeyValue = row ?? { key: '', value: '', enabled: true }
        return (
          <div key={i} className={cls + (ghost ? ' kv-ghost' : '') + (!r.enabled ? ' kv-off' : '')}>
            <input
              type="checkbox"
              checked={ghost ? false : r.enabled}
              disabled={ghost}
              aria-label={ariaPrefix + ' ' + (i + 1) + ' enabled'}
              onChange={(e) => patch(i, { enabled: e.target.checked })}
            />
            <input
              className="input mono"
              value={r.key}
              placeholder={keyPlaceholder}
              list={headerNames ? 'common-headers' : undefined}
              aria-label={ariaPrefix + ' ' + (i + 1) + ' key'}
              spellCheck={false}
              onChange={(e) => patch(i, { key: e.target.value })}
            />
            <input
              className="input mono"
              type={r.secret ? 'password' : 'text'}
              value={r.value}
              placeholder={valuePlaceholder}
              aria-label={ariaPrefix + ' ' + (i + 1) + ' value'}
              spellCheck={false}
              onChange={(e) => patch(i, { value: e.target.value })}
            />
            {showDescription && (
              <input
                className="input"
                value={r.description ?? ''}
                placeholder="Description"
                aria-label={ariaPrefix + ' ' + (i + 1) + ' description'}
                onChange={(e) => patch(i, { description: e.target.value })}
              />
            )}
            {showSecret && (
              <input
                type="checkbox"
                checked={r.secret === true}
                disabled={ghost}
                aria-label={ariaPrefix + ' ' + (i + 1) + ' secret'}
                onChange={(e) => patch(i, { secret: e.target.checked })}
              />
            )}
            {ghost ? (
              <span />
            ) : (
              <button type="button" className="icon-btn" aria-label={'Delete ' + ariaPrefix + ' ' + (i + 1)} onClick={() => remove(i)}>
                <Icon name="x" size={14} />
              </button>
            )}
          </div>
        )
      })}
    </div>
  )
}
