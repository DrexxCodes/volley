import type { Tab } from '../../store/tabs'
import { cancelTab, patchTab } from '../../store/tabs'
import { useElapsed } from '../../hooks/useElapsed'
import { formatBytes, formatMs } from '../../utils/format'
import { Count, StatusBadge } from '../common/Badge'
import { Icon } from '../common/Icon'
import { Spinner } from '../common/Spinner'
import { Tabs } from '../common/Tabs'
import type { TabDef } from '../common/Tabs'
import iconUrl from '../../assets/volley-icon.svg'
import { BodyView } from './BodyView'
import { ConsoleView } from './ConsoleView'
import { CookiesView } from './CookiesView'
import { HeadersView } from './HeadersView'
import { NetworkView } from './NetworkView'
import { SentView } from './SentView'
import { TestsView } from './TestsView'
import { TimingView } from './TimingView'

export function ResponsePanel({ tab }: { tab: Tab }) {
  const elapsed = useElapsed(tab.startedAt, tab.loading)

  if (tab.loading) {
    return (
      <div className="response-panel resp-center">
        <Spinner size={28} />
        <p className="resp-big">{tab.cancelling ? 'Cancelling...' : 'Sending request...'}</p>
        <p className="muted mono">{formatMs(elapsed)}</p>
        <button type="button" className="btn" onClick={() => void cancelTab(tab.id)}>
          Cancel
        </button>
      </div>
    )
  }

  const res = tab.response
  if (!res) {
    return (
      <div className="response-panel resp-center">
        <img src={iconUrl} width={64} height={64} alt="" className="empty-logo" />
        <p className="resp-big">Send a request to see the response</p>
        <ul className="shortcuts">
          <li><kbd>Ctrl</kbd> + <kbd>Enter</kbd> Send</li>
          <li><kbd>Ctrl</kbd> + <kbd>S</kbd> Save</li>
          <li><kbd>Ctrl</kbd> + <kbd>T</kbd> New tab</li>
          <li><kbd>Ctrl</kbd> + <kbd>W</kbd> Close tab</li>
        </ul>
      </div>
    )
  }

  const passed = res.tests.filter((t) => t.passed).length
  const failing = res.tests.length - passed
  const defs: TabDef[] = [
    { id: 'body', label: 'Body' },
    { id: 'headers', label: 'Headers', badge: <Count n={res.headers.length} /> },
    { id: 'cookies', label: 'Cookies', badge: <Count n={res.cookies.length} /> },
    { id: 'timing', label: 'Timing' },
    {
      id: 'tests',
      label: 'Tests',
      badge: res.tests.length > 0 ? (
        <span className={'count ' + (failing > 0 ? 'count-err' : 'count-ok')}>{passed + '/' + res.tests.length}</span>
      ) : null,
    },
    { id: 'console', label: 'Console', badge: <Count n={res.logs.length} /> },
    { id: 'request', label: 'Request' },
    { id: 'network', label: 'Network' },
  ]
  const active = tab.resTab

  return (
    <div className="response-panel">
      {res.unresolved.length > 0 && !tab.bannerDismissed && (
        <div className="banner-warn">
          <Icon name="warning" size={14} />
          <span>Unresolved variables: {res.unresolved.map((v) => '{{' + v + '}}').join(', ')}</span>
          <span className="grow" />
          <button type="button" className="icon-btn" aria-label="Dismiss" onClick={() => patchTab(tab.id, { bannerDismissed: true })}>
            <Icon name="x" size={13} />
          </button>
        </div>
      )}
      <div className="resp-strip">
        <StatusBadge status={res.status} text={res.statusText} error={Boolean(res.error)} />
        <span className="strip-item"><span className="muted">Time</span> {formatMs(res.timing.total)}</span>
        <span className="strip-item"><span className="muted">Size</span> {formatBytes(res.size)}</span>
        {res.tls && (
          <span className="strip-item" title={res.tls.cipherSuite}>
            <Icon name="lock" size={12} /> {res.tls.version}
          </span>
        )}
        {res.remoteAddr && <span className="strip-item muted mono">{res.remoteAddr}</span>}
        {res.connReused && <span className="strip-item muted">reused connection</span>}
        {res.truncated && <span className="pill pill-warn">Truncated by max response size</span>}
      </div>
      {res.cancelled && <div className="callout callout-warn">Request cancelled.</div>}
      {res.error && !res.cancelled && (
        <div className="callout callout-err">
          <strong>{res.error}</strong>
          {res.errorHint && <div>{res.errorHint}</div>}
        </div>
      )}
      <Tabs tabs={defs} active={active} onChange={(id) => patchTab(tab.id, { resTab: id })} className="res-tabs" />
      <div className="res-pane">
        {active === 'body' && <BodyView res={res} />}
        {active === 'headers' && <HeadersView headers={res.headers} />}
        {active === 'cookies' && <CookiesView cookies={res.cookies} />}
        {active === 'timing' && <TimingView timing={res.timing} />}
        {active === 'tests' && <TestsView tests={res.tests} />}
        {active === 'console' && <ConsoleView logs={res.logs} />}
        {active === 'request' && <SentView res={res} />}
        {active === 'network' && <NetworkView res={res} />}
      </div>
    </div>
  )
}
