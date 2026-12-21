import { useState } from 'react'
import { api } from '../../bridge/api'
import type { Settings } from '../../types/models'
import { useStore } from '../../store/createStore'
import { errMsg, toast } from '../../store/toasts'
import { loadWorkspace, updateSettings, workspaceStore } from '../../store/workspace'
import { Select } from '../common/Select'
import { Tabs } from '../common/Tabs'
import { Modal } from './Modal'
import { UpdatesPanel } from './UpdatesPanel'

export function SettingsModal({ onClose }: { onClose: () => void }) {
  const current = useStore(workspaceStore, (s) => s.settings)
  const [s, setS] = useState<Settings>(current)
  const [tab, setTab] = useState('general')
  const set = (p: Partial<Settings>) => setS((prev) => ({ ...prev, ...p }))

  const save = async () => {
    const dirChanged = s.workspaceDir !== current.workspaceDir
    const ok = await updateSettings(s)
    if (!ok) return
    if (dirChanged) await loadWorkspace()
    toast.success('Settings saved')
    onClose()
  }

  const num = (v: string, fallback: number) => {
    const n = Number(v)
    return Number.isFinite(n) ? n : fallback
  }

  return (
    <Modal
      title="Settings"
      onClose={onClose}
      width={620}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>Cancel</button>
          <button type="button" className="btn btn-primary" onClick={() => void save()}>Save</button>
        </>
      }
    >
      <Tabs
        tabs={[{ id: 'general', label: 'General' }, { id: 'network', label: 'Network' }, { id: 'updates', label: 'Updates' }]}
        active={tab}
        onChange={setTab}
      />
      {tab === 'general' && (
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Theme</span>
            <Select
              value={s.theme}
              ariaLabel="Theme"
              options={[{ value: 'system', label: 'Follow system' }, { value: 'dark', label: 'Dark' }, { value: 'light', label: 'Light' }]}
              onChange={(v) => set({ theme: v })}
            />
          </label>
          <label className="field">
            <span className="field-label">Font size (px)</span>
            <input className="input" type="number" min={10} max={20} value={s.fontSize} onChange={(e) => set({ fontSize: num(e.target.value, 13) })} />
          </label>
          <label className="field">
            <span className="field-label">Response layout</span>
            <Select
              value={s.layoutVertical ? 'below' : 'side'}
              ariaLabel="Layout"
              options={[{ value: 'below', label: 'Response below request' }, { value: 'side', label: 'Response beside request' }]}
              onChange={(v) => set({ layoutVertical: v === 'below' })}
            />
          </label>
          <label className="field">
            <span className="field-label">History limit</span>
            <input className="input" type="number" min={0} value={s.historyLimit} onChange={(e) => set({ historyLimit: num(e.target.value, 500) })} />
          </label>
          <label className="field span2">
            <span className="field-label">Workspace folder</span>
            <input className="input mono" value={s.workspaceDir} onChange={(e) => set({ workspaceDir: e.target.value })} />
            <span className="hint">Changing the workspace folder reloads the workspace. Your collections are read from this folder.</span>
          </label>
        </div>
      )}
      {tab === 'updates' && <UpdatesPanel />}
      {tab === 'network' && (
        <div className="form-grid">
          <label className="field">
            <span className="field-label">Timeout (ms)</span>
            <input className="input" type="number" min={0} value={s.timeoutMs} onChange={(e) => set({ timeoutMs: num(e.target.value, 30000) })} />
          </label>
          <label className="field">
            <span className="field-label">Max redirects</span>
            <input className="input" type="number" min={0} value={s.maxRedirects} onChange={(e) => set({ maxRedirects: num(e.target.value, 10) })} />
          </label>
          <label className="check"><input type="checkbox" checked={s.followRedirects} onChange={(e) => set({ followRedirects: e.target.checked })} /> Follow redirects</label>
          <label className="check"><input type="checkbox" checked={s.verifyTls} onChange={(e) => set({ verifyTls: e.target.checked })} /> Verify TLS certificates</label>
          <label className="field">
            <span className="field-label">Proxy</span>
            <Select
              value={s.proxy.mode}
              ariaLabel="Proxy mode"
              options={[{ value: 'none', label: 'No proxy' }, { value: 'system', label: 'System proxy' }, { value: 'custom', label: 'Custom proxy' }]}
              onChange={(v) => set({ proxy: { ...s.proxy, mode: v } })}
            />
          </label>
          <label className="field">
            <span className="field-label">Proxy URL</span>
            <input className="input mono" disabled={s.proxy.mode !== 'custom'} placeholder="http://127.0.0.1:8888" value={s.proxy.url} onChange={(e) => set({ proxy: { ...s.proxy, url: e.target.value } })} />
          </label>
          <label className="field span2">
            <span className="field-label">CA certificate path</span>
            <input className="input mono" value={s.caCertPath} onChange={(e) => set({ caCertPath: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Client certificate path</span>
            <input className="input mono" value={s.clientCertPath} onChange={(e) => set({ clientCertPath: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Client key path</span>
            <input className="input mono" value={s.clientKeyPath} onChange={(e) => set({ clientKeyPath: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Max response size (MB)</span>
            <input className="input" type="number" min={1} value={s.maxResponseMb} onChange={(e) => set({ maxResponseMb: num(e.target.value, 50) })} />
          </label>
          <label className="field">
            <span className="field-label">User agent</span>
            <input className="input" value={s.userAgent} placeholder="Default" onChange={(e) => set({ userAgent: e.target.value })} />
          </label>
          <div className="row gap span2">
            <label className="check"><input type="checkbox" checked={s.useCookieJar} onChange={(e) => set({ useCookieJar: e.target.checked })} /> Use cookie jar</label>
            <button
              type="button"
              className="btn btn-sm"
              onClick={async () => {
                try {
                  await api.clearCookies()
                  toast.success('Cookies cleared')
                } catch (e) {
                  toast.error(errMsg(e))
                }
              }}
            >
              Clear cookies
            </button>
          </div>
        </div>
      )}
    </Modal>
  )
}
