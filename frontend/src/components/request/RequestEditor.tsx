import { useCallback } from 'react'
import type { Request } from '../../types/models'
import { cancelTab, patchTab, saveTab, sendTab, updateRequest, isDirty } from '../../store/tabs'
import type { Tab } from '../../store/tabs'
import { connectStream, disconnectStream, streamStore } from '../../store/streams'
import { useStore } from '../../store/createStore'
import { openModal } from '../../store/ui'
import { Count } from '../common/Badge'
import { Icon } from '../common/Icon'
import { Spinner } from '../common/Spinner'
import { Tabs } from '../common/Tabs'
import type { TabDef } from '../common/Tabs'
import { countEnabled } from '../../utils/keyvalue'
import { AuthTab } from './AuthTab'
import { BodyTab } from './BodyTab'
import { CapturesTab } from './CapturesTab'
import { DocsTab } from './DocsTab'
import { HeadersTab } from './HeadersTab'
import { ParamsTab } from './ParamsTab'
import { RequestSettingsTab } from './RequestSettingsTab'
import { ScriptsTab } from './ScriptsTab'
import { StreamPanel } from './StreamPanel'
import { TestsTab } from './TestsTab'
import { UrlBar } from './UrlBar'
import type { UpdateRequest } from './types'

function dot(on: boolean) {
  return on ? <span className="dot-badge" aria-hidden="true" /> : null
}

function httpTabs(r: Request): TabDef[] {
  const overrides = Object.values(r.settings ?? {}).some((v) => v !== null && v !== undefined)
  return [
    { id: 'params', label: 'Params', badge: <Count n={countEnabled(r.params)} /> },
    { id: 'headers', label: 'Headers', badge: <Count n={countEnabled(r.headers)} /> },
    { id: 'body', label: 'Body', badge: dot(r.body.mode !== 'none') },
    { id: 'auth', label: 'Auth', badge: dot(r.auth.type !== 'inherit' && r.auth.type !== 'none') },
    { id: 'scripts', label: 'Scripts', badge: dot((r.preScript ?? '') !== '' || (r.postScript ?? '') !== '') },
    { id: 'tests', label: 'Tests', badge: <Count n={(r.assertions ?? []).filter((a) => a.enabled).length} /> },
    { id: 'extract', label: 'Extract', badge: <Count n={(r.captures ?? []).filter((c) => c.enabled).length} /> },
    { id: 'settings', label: 'Settings', badge: dot(overrides) },
    { id: 'docs', label: 'Docs', badge: dot((r.docs ?? '') !== '') },
  ]
}

function streamTabs(r: Request): TabDef[] {
  return [
    { id: 'messages', label: 'Messages' },
    { id: 'params', label: 'Params', badge: <Count n={countEnabled(r.params)} /> },
    { id: 'headers', label: 'Headers', badge: <Count n={countEnabled(r.headers)} /> },
    { id: 'auth', label: 'Auth', badge: dot(r.auth.type !== 'inherit' && r.auth.type !== 'none') },
  ]
}

export function RequestEditor({ tab }: { tab: Tab }) {
  const req = tab.request
  const isHttp = req.kind === 'http'
  const update: UpdateRequest = useCallback((fn) => updateRequest(tab.id, fn), [tab.id])
  const defs = isHttp ? httpTabs(req) : streamTabs(req)
  const active = defs.some((d) => d.id === tab.reqTab) ? tab.reqTab : (defs[0]?.id ?? 'params')
  const dirty = isDirty(tab)
  const sessionState = useStore(streamStore, (s) => s.sessions[tab.id]?.state ?? 'idle')
  const connected = sessionState === 'open' || sessionState === 'connecting'

  return (
    <div className="request-editor">
      <div className="req-head">
        <input
          className="name-input"
          value={req.name}
          aria-label="Request name"
          placeholder="Untitled request"
          onChange={(e) => update((r) => ({ ...r, name: e.target.value }))}
        />
        {dirty && <span className="dirty-dot" title="Unsaved changes" />}
        <span className="grow" />
        {isHttp && (
          <button type="button" className="btn btn-sm" onClick={() => openModal({ type: 'snippet', tabId: tab.id })}>
            <Icon name="code" size={14} /> {'</>'} Code
          </button>
        )}
        <button type="button" className="btn btn-sm" onClick={() => void saveTab(tab.id)} title="Save (Ctrl+S)">
          <Icon name="save" size={14} /> Save
        </button>
      </div>
      <div className="url-row">
        <UrlBar tab={tab} />
        {isHttp ? (
          tab.loading ? (
            <button type="button" className="btn btn-send btn-cancel" onClick={() => void cancelTab(tab.id)}>
              <Spinner size={14} /> Cancel
            </button>
          ) : (
            <button type="button" className="btn btn-send" onClick={() => void sendTab(tab.id)} title="Send (Ctrl+Enter)">
              <Icon name="send" size={14} /> Send
            </button>
          )
        ) : connected ? (
          <button type="button" className="btn btn-send btn-cancel" onClick={() => void disconnectStream(tab.id, req.kind)}>
            Disconnect
          </button>
        ) : (
          <button
            type="button"
            className="btn btn-send"
            disabled={req.url.trim() === ''}
            onClick={() => void connectStream(tab.id, req, tab.path)}
          >
            Connect
          </button>
        )}
      </div>
      <Tabs tabs={defs} active={active} onChange={(id) => patchTab(tab.id, { reqTab: id })} className="req-tabs" />
      <div className={'req-pane' + (active === 'messages' ? ' req-pane-flex' : '')}>
        {active === 'params' && <ParamsTab req={req} update={update} />}
        {active === 'headers' && <HeadersTab req={req} update={update} />}
        {active === 'body' && <BodyTab req={req} path={tab.path} update={update} />}
        {active === 'auth' && <AuthTab req={req} path={tab.path} update={update} />}
        {active === 'scripts' && <ScriptsTab req={req} update={update} />}
        {active === 'tests' && <TestsTab req={req} update={update} />}
        {active === 'extract' && <CapturesTab req={req} update={update} />}
        {active === 'settings' && <RequestSettingsTab req={req} update={update} />}
        {active === 'docs' && <DocsTab req={req} update={update} />}
        {active === 'messages' && <StreamPanel tab={tab} />}
      </div>
    </div>
  )
}
