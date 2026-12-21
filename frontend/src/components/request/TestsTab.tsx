import type { Assertion, AssertionOperator, AssertionTarget, Request } from '../../types/models'
import { newAssertion } from '../../utils/defaults'
import { Icon } from '../common/Icon'
import type { UpdateRequest } from './types'

const TARGETS: Array<{ value: AssertionTarget; label: string }> = [
  { value: 'status', label: 'Status code' },
  { value: 'header', label: 'Header' },
  { value: 'body', label: 'Body text' },
  { value: 'json', label: 'JSON path' },
  { value: 'time', label: 'Response time (ms)' },
  { value: 'size', label: 'Size (bytes)' },
]

const LABELS: Record<AssertionOperator, string> = {
  equals: 'equals',
  notEquals: 'does not equal',
  contains: 'contains',
  notContains: 'does not contain',
  matches: 'matches regex',
  exists: 'exists',
  notExists: 'does not exist',
  gt: 'is greater than',
  gte: 'is at least',
  lt: 'is less than',
  lte: 'is at most',
  type: 'has type',
}

const OPS: Record<AssertionTarget, AssertionOperator[]> = {
  status: ['equals', 'notEquals', 'gt', 'gte', 'lt', 'lte'],
  header: ['equals', 'notEquals', 'contains', 'notContains', 'matches', 'exists', 'notExists'],
  body: ['contains', 'notContains', 'equals', 'notEquals', 'matches'],
  json: ['equals', 'notEquals', 'contains', 'notContains', 'matches', 'exists', 'notExists', 'gt', 'gte', 'lt', 'lte', 'type'],
  time: ['lt', 'lte', 'gt', 'gte', 'equals'],
  size: ['lt', 'lte', 'gt', 'gte', 'equals'],
}

export function TestsTab({ req, update }: { req: Request; update: UpdateRequest }) {
  const rows = req.assertions ?? []
  const set = (id: string, p: Partial<Assertion>) =>
    update((r) => ({ ...r, assertions: (r.assertions ?? []).map((a) => (a.id === id ? { ...a, ...p } : a)) }))

  const changeTarget = (a: Assertion, target: AssertionTarget) => {
    const ops = OPS[target]
    const operator = ops.includes(a.operator) ? a.operator : (ops[0] ?? 'equals')
    set(a.id, { target, operator })
  }

  return (
    <div className="pane-pad">
      {rows.length === 0 && <p className="empty-note">No assertions yet. Add one to check the response after every send.</p>}
      <div className="kv-table">
        {rows.map((a) => (
          <div key={a.id} className={'kv-row kv-assert' + (!a.enabled ? ' kv-off' : '')}>
            <input type="checkbox" checked={a.enabled} aria-label="Assertion enabled" onChange={(e) => set(a.id, { enabled: e.target.checked })} />
            <select className="select" value={a.target} aria-label="Target" onChange={(e) => changeTarget(a, e.target.value as AssertionTarget)}>
              {TARGETS.map((t) => (
                <option key={t.value} value={t.value}>
                  {t.label}
                </option>
              ))}
            </select>
            {a.target === 'header' || a.target === 'json' ? (
              <input
                className="input mono"
                value={a.property}
                aria-label="Property"
                placeholder={a.target === 'header' ? 'Content-Type' : 'data.items[0].id'}
                onChange={(e) => set(a.id, { property: e.target.value })}
              />
            ) : (
              <span />
            )}
            <select className="select" value={a.operator} aria-label="Operator" onChange={(e) => set(a.id, { operator: e.target.value as AssertionOperator })}>
              {OPS[a.target].map((o) => (
                <option key={o} value={o}>
                  {LABELS[o]}
                </option>
              ))}
            </select>
            {a.operator === 'exists' || a.operator === 'notExists' ? (
              <span />
            ) : (
              <input className="input mono" value={a.expected} aria-label="Expected value" placeholder="Expected" onChange={(e) => set(a.id, { expected: e.target.value })} />
            )}
            <button
              type="button"
              className="icon-btn"
              aria-label="Delete assertion"
              onClick={() => update((r) => ({ ...r, assertions: (r.assertions ?? []).filter((x) => x.id !== a.id) }))}
            >
              <Icon name="x" size={14} />
            </button>
          </div>
        ))}
      </div>
      <button type="button" className="btn btn-sm" onClick={() => update((r) => ({ ...r, assertions: [...(r.assertions ?? []), newAssertion()] }))}>
        <Icon name="plus" size={13} /> Add assertion
      </button>
    </div>
  )
}
