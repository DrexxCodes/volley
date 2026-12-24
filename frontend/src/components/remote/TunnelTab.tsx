import { useEffect, useState } from 'react'
import { api } from '../../bridge/api'
import { cloudStore } from '../../store/cloud'
import { useStore } from '../../store/createStore'
import { errMsg, toast } from '../../store/toasts'
import type { TunnelRules } from '../../types/models'
import { copyText } from '../../utils/download'
import { formatBytes } from '../../utils/format'
import { loadPref, savePref } from '../../utils/storage'
import { Icon } from '../common/Icon'
import { DEFAULT_RULES, fmtNum } from './limits'
import { RulesEditor } from './RulesEditor'
import { TunnelLogList } from './TunnelLogList'

const NAME_RE = /^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$/

const PILL: Record<string, string> = {
  idle: 'pill-muted', connecting: 'pill-info', online: 'pill-ok', reconnecting: 'pill-warn', error: 'pill-err',
}
const LABEL: Record<string, string> = {
  idle: 'Stopped', connecting: 'Connecting', online: 'Online', reconnecting: 'Reconnecting', error: 'Error',
}

export function TunnelTab({ goAccount }: { goAccount: () => void }) {
  const status = useStore(cloudStore, (s) => s.status)
  const tunnel = useStore(cloudStore, (s) => s.tunnel)
  const [port, setPort] = useState<number>(() => loadPref('tunnelPort', 3000))
  const [name, setName] = useState<string>(() => loadPref('tunnelName', ''))
  const [rules, setRules] = useState<TunnelRules>(() => ({ ...DEFAULT_RULES, ...loadPref<Partial<TunnelRules>>('tunnelRules', {}), apiKey: '' }))
  const [busy, setBusy] = useState(false)
  const [showRules, setShowRules] = useState(false)

  const live = tunnel.state === 'online' || tunnel.state === 'reconnecting' || tunnel.state === 'connecting'
  const limits = status.limits
  const nameOk = name === '' || NAME_RE.test(name)

  // The API key is a secret, so it is not remembered between sessions.
  useEffect(() => {
    savePref('tunnelPort', port)
    savePref('tunnelName', name)
    savePref('tunnelRules', { ...rules, apiKey: '' })
  }, [port, name, rules])

  if (!status.linked) {
    return (
      <div className="stack">
        <p className="modal-text">Link your Volley account to open a public address for a server running on this computer.</p>
        <div><button type="button" className="btn btn-primary" onClick={goAccount}>Go to Account</button></div>
      </div>
    )
  }

  const start = async () => {
    if (!nameOk) {
      toast.error('Names use 3 to 32 lowercase letters, digits and dashes.')
      return
    }
    setBusy(true)
    try {
      const st = await api.tunnelStart({ port, name, rules })
      cloudStore.set({ tunnel: st })
    } catch (e) {
      toast.error(errMsg(e))
      cloudStore.set({ tunnel: await api.tunnelStatus().catch(() => tunnel) })
    } finally {
      setBusy(false)
    }
  }

  const stop = async () => {
    setBusy(true)
    try {
      cloudStore.set({ tunnel: await api.tunnelStop() })
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  const applyRules = async () => {
    try {
      await api.tunnelUpdateRules(rules)
      toast.success('Rules applied to the running tunnel')
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  return (
    <div className="stack">
      <div className="form-grid">
        <label className="stack">
          <span className="field-label">Local port to share</span>
          <input className="input mono" type="number" min={1} max={65535} disabled={live} value={port} aria-label="Local port" onChange={(e) => setPort(Number(e.target.value) || 0)} />
        </label>
        <label className="stack">
          <span className="field-label">Tunnel name</span>
          <input
            className="input mono"
            disabled={live || !limits.custom_subdomain}
            value={limits.custom_subdomain ? name : ''}
            aria-label="Tunnel name"
            placeholder={limits.custom_subdomain ? 'leave empty to generate one' : 'generated for you'}
            onChange={(e) => setName(e.target.value.toLowerCase())}
          />
          {!limits.custom_subdomain && <span className="muted small">Choosing a name is not part of your plan.</span>}
          {!nameOk && <span className="small" style={{ color: 'var(--danger)' }}>Use 3 to 32 lowercase letters, digits and dashes.</span>}
        </label>
      </div>

      <div className="row gap">
        <span className={'pill ' + PILL[tunnel.state]}>{LABEL[tunnel.state]}</span>
        {tunnel.url && (
          <>
            <code className="grow tunnel-url">{tunnel.url}</code>
            <button
              type="button"
              className="icon-btn"
              aria-label="Copy tunnel address"
              onClick={async () => {
                if (await copyText(tunnel.url)) toast.success('Copied')
              }}
            >
              <Icon name="copy" size={14} />
            </button>
          </>
        )}
        {!tunnel.url && <span className="grow" />}
        {live ? (
          <button type="button" className="btn btn-danger" disabled={busy} onClick={() => void stop()}>Stop tunnel</button>
        ) : (
          <button type="button" className="btn btn-primary" disabled={busy || port < 1} onClick={() => void start()}>Start tunnel</button>
        )}
      </div>
      {tunnel.error && <p className="banner-warn">{tunnel.error}</p>}
      {tunnel.state === 'online' && (
        <span className="muted small">
          {tunnel.requests.toLocaleString()} requests · {formatBytes(tunnel.bytesIn)} in · {formatBytes(tunnel.bytesOut)} out
        </span>
      )}
      <span className="muted small">
        Your plan: {fmtNum(limits.requests_per_minute)} requests per minute, {fmtNum(limits.requests_per_day)} per day, bodies up to {fmtNum(limits.max_body_mb, 'MB')}.
        WebSocket and streaming connections are not supported through tunnels yet.
      </span>

      <div className="row gap">
        <button type="button" className="btn btn-sm" onClick={() => setShowRules(!showRules)}>
          {showRules ? 'Hide rules' : 'Rules and headers'}
        </button>
        {showRules && tunnel.state === 'online' && (
          <button type="button" className="btn btn-sm btn-primary" onClick={() => void applyRules()}>Apply to running tunnel</button>
        )}
        {showRules && <span className="muted small">Your API key is not saved when you close Volley.</span>}
      </div>
      {showRules && <RulesEditor rules={rules} limits={limits} onChange={setRules} />}

      <TunnelLogList />
    </div>
  )
}
