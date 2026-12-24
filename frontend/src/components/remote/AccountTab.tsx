import { useEffect, useState } from 'react'
import { api, openExternal } from '../../bridge/api'
import { useStore } from '../../store/createStore'
import { cloudStore, refreshCloud } from '../../store/cloud'
import { errMsg, toast } from '../../store/toasts'
import { confirmDialog } from '../../store/ui'
import type { CloudSettings, LinkSession } from '../../types/models'
import { formatDateTime } from '../../utils/format'
import { PlanSummary } from './PlanSummary'

export function AccountTab() {
  const status = useStore(cloudStore, (s) => s.status)
  const [session, setSession] = useState<LinkSession | null>(null)
  const [busy, setBusy] = useState(false)
  const [syncing, setSyncing] = useState(false)
  const [adv, setAdv] = useState<CloudSettings | null>(null)

  useEffect(() => {
    void refreshCloud(true)
    api.cloudGetSettings().then(setAdv).catch(() => undefined)
  }, [])

  useEffect(() => {
    if (status.linked) setSession(null)
  }, [status.linked])

  const link = async () => {
    setBusy(true)
    try {
      setSession(await api.cloudLinkStart())
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  const cancel = async () => {
    await api.cloudLinkCancel().catch(() => undefined)
    setSession(null)
  }

  const unlink = () =>
    confirmDialog({
      title: 'Unlink this computer?',
      message: 'The tunnel stops and this computer forgets your account. Your local collections are not touched.',
      confirmLabel: 'Unlink',
      danger: true,
      onConfirm: () => {
        api.cloudUnlink().then(() => refreshCloud(false)).catch((e) => toast.error(errMsg(e)))
      },
    })

  const syncNow = async () => {
    setSyncing(true)
    try {
      const r = await api.syncNow()
      if (r.disabled) toast.info('Turn on sync first')
      else toast.success(`Synced: ${r.pushed} sent, ${r.pulled} received` + (r.capped ? ' (storage limit reached)' : ''))
      await refreshCloud(false)
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setSyncing(false)
    }
  }

  const toggleSync = async (on: boolean) => {
    try {
      await api.setSyncEnabled(on)
      await refreshCloud(false)
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  const saveAdv = async () => {
    if (!adv) return
    try {
      setAdv(await api.cloudSaveSettings(adv))
      await refreshCloud(false)
      toast.success('Endpoints saved')
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  if (!status.linked) {
    return (
      <div className="stack">
        <p className="modal-text">
          Volley works fully offline and always will. Link a free Volley account to share your local server through a public
          address and to test your API from other regions.
        </p>
        {session ? (
          <div className="link-box stack">
            <span className="muted small">Approve this computer in your browser. The code on the page must match:</span>
            <span className="link-code mono">{session.userCode}</span>
            <div className="row gap">
              <button type="button" className="btn btn-sm" onClick={() => openExternal(session.verifyUrl)}>Open the page again</button>
              <button type="button" className="btn btn-sm" onClick={() => void cancel()}>Cancel</button>
              <span className="muted small">Waiting for approval...</span>
            </div>
          </div>
        ) : (
          <div className="row gap">
            <button type="button" className="btn btn-primary" disabled={busy} onClick={() => void link()}>Link your account</button>
            <span className="muted small">Opens volley.net in your browser. No password is typed into the app.</span>
          </div>
        )}
        {status.error && <p className="banner-warn">{status.error}</p>}
        <Endpoints adv={adv} setAdv={setAdv} onSave={() => void saveAdv()} />
      </div>
    )
  }

  return (
    <div className="stack">
      <div className="row gap">
        <span className="pill pill-ok">Linked</span>
        <strong>{status.email}</strong>
        <span className="pill pill-info">{status.planName || status.planSlug}</span>
        {status.offline && <span className="pill pill-warn">Offline, showing saved plan</span>}
        {status.devAccess && <span className="pill pill-muted">Developer access</span>}
        <span className="grow" />
        <button type="button" className="btn btn-sm" onClick={() => void refreshCloud(true)}>Refresh</button>
        <button type="button" className="btn btn-sm btn-danger" onClick={unlink}>Unlink</button>
      </div>
      {status.error && <p className="banner-warn">{status.error}</p>}

      <h4 className="subhead">Your plan</h4>
      <PlanSummary status={status} />

      <h4 className="subhead">Sync</h4>
      {status.limits.cloud_sync ? (
        <div className="row gap">
          <label className="check">
            <input type="checkbox" checked={status.syncEnabled} onChange={(e) => void toggleSync(e.target.checked)} />
            Sync history and remote test results every 10 minutes
          </label>
          <span className="grow" />
          <span className="muted small">{status.lastSync ? 'Last sync ' + formatDateTime(status.lastSync) : 'Never synced'}</span>
          <button type="button" className="btn btn-sm" disabled={syncing || !status.syncEnabled} onClick={() => void syncNow()}>Sync now</button>
        </div>
      ) : (
        <p className="muted small">Cloud sync is not part of your plan.</p>
      )}
      <p className="muted small">Credentials (auth settings, Authorization and Cookie headers, secret rows) and scripts are removed before anything is uploaded.</p>
      <Endpoints adv={adv} setAdv={setAdv} onSave={() => void saveAdv()} />
    </div>
  )
}

function Endpoints({ adv, setAdv, onSave }: { adv: CloudSettings | null; setAdv: (s: CloudSettings) => void; onSave: () => void }) {
  if (!adv) return null
  return (
    <details className="adv">
      <summary className="muted small">Advanced: server addresses</summary>
      <div className="stack adv-body">
        <label className="stack">
          <span className="field-label">Account address</span>
          <input className="input mono" value={adv.baseUrl} aria-label="Account address" onChange={(e) => setAdv({ ...adv, baseUrl: e.target.value })} />
        </label>
        <label className="stack">
          <span className="field-label">Tunnel relay address</span>
          <input className="input mono" value={adv.relayUrl} aria-label="Tunnel relay address" onChange={(e) => setAdv({ ...adv, relayUrl: e.target.value })} />
        </label>
        <p className="muted small">Use http://localhost:3000 and ws://localhost:8080/_volley/agent to work against a local cloud (see cloud/README.md).</p>
        <div><button type="button" className="btn btn-sm" onClick={onSave}>Save addresses</button></div>
      </div>
    </details>
  )
}
