import type { TestResult } from '../../types/models'
import { Icon } from '../common/Icon'

export function TestsView({ tests }: { tests: TestResult[] }) {
  if (tests.length === 0) {
    return (
      <p className="empty-note pad">
        No tests ran. Add assertions on the Tests tab, or write volley.test(...) calls in the post-response script.
      </p>
    )
  }
  return (
    <ul className="test-list pad">
      {tests.map((t, i) => (
        <li key={i} className={t.passed ? 'pass' : 'fail'}>
          <span className="test-icon">
            <Icon name={t.passed ? 'check' : 'x'} size={14} />
          </span>
          <div>
            <div>
              {t.name} <span className="muted small">({t.source})</span>
            </div>
            {t.message && <div className="muted small">{t.message}</div>}
          </div>
        </li>
      ))}
    </ul>
  )
}
