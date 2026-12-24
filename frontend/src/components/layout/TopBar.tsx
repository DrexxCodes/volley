import { useEffect, useState } from 'react'
import { api, onEvent } from '../../bridge/api'
import type { MirrorStatus } from '../../types/models'
import { useStore } from '../../store/createStore'
import { cloudStore } from '../../store/cloud'
import { openModal, uiStore } from '../../store/ui'
import { setActiveEnvironment, updateSettings, workspaceStore } from '../../store/workspace'
import { Icon } from '../common/Icon'
import type { IconName } from '../common/Icon'
import iconUrl from '../../assets/volley-icon.svg'

function ToolButton({ icon, label, onClick }: { icon: IconName; label: string; onClick: () => void }) {
  return (
    <button type="button" className="btn btn-ghost btn-sm" onClick={onClick} title={label}>
      <Icon name={icon} size={15} />
      <span className="tb-label">{label}</span>
    </button>
  )
}

export function TopBar() {
  const [mirroring, setMirroring] = useState(false)
  useEffect(() => {
    api.mirrorStatus().then((s) => setMirroring(s.running)).catch(() => undefined)
    return onEvent<MirrorStatus>('mirror:status', (s) => setMirroring(s.running))
  }, [])
  const settings = useStore(workspaceStore, (s) => s.settings)
  const envs = useStore(workspaceStore, (s) => s.environments)
  const collapsed = useStore(uiStore, (s) => s.sidebarCollapsed)
  const theme = settings.theme
  const tunnelState = useStore(cloudStore, (s) => s.tunnel.state)

  const nextTheme = () => {
    const resolved = theme === 'system' ? (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : theme
    void updateSettings({ theme: resolved === 'dark' ? 'light' : 'dark' })
  }

  return (
    <header className="topbar">
      <button
        type="button"
        className="icon-btn"
        aria-label="Toggle sidebar"
        title="Toggle sidebar"
        onClick={() => uiStore.set({ sidebarCollapsed: !collapsed })}
      >
        <Icon name="sidebar" size={16} />
      </button>
      <div className="brand">
        <img src={iconUrl} width={22} height={22} alt="" />
        <span className="brand-name">Volley</span>
      </div>
      <div className="env-picker">
        <select
          className="select"
          aria-label="Active environment"
          value={settings.activeEnvironment}
          onChange={(e) => void setActiveEnvironment(e.target.value)}
        >
          <option value="">No environment</option>
          {envs.map((e) => (
            <option key={e.id} value={e.id}>
              {e.name}
            </option>
          ))}
        </select>
        <button type="button" className="btn btn-sm" onClick={() => openModal({ type: 'environments' })}>
          Manage
        </button>
      </div>
      <span className="grow" />
      <ToolButton icon="import" label="Import" onClick={() => openModal({ type: 'import' })} />
      <ToolButton icon="runner" label="Runner" onClick={() => openModal({ type: 'runner' })} />
      <ToolButton icon="bolt" label="Load Test" onClick={() => openModal({ type: 'loadtest' })} />
      <ToolButton icon="server" label="Mock Server" onClick={() => openModal({ type: 'mock' })} />
      <button type="button" className="btn btn-ghost btn-sm" onClick={() => openModal({ type: 'mirror' })} title="Port mirror">
        <Icon name="mirror" size={15} />
        <span className="tb-label">Mirror</span>
        {mirroring && <span className="dot-live" aria-label="Port mirror running" />}
      </button>
      <button type="button" className="btn btn-ghost btn-sm" onClick={() => openModal({ type: 'remote' })} title="Remote: tunnel and regions">
        <Icon name="globe" size={15} />
        <span className="tb-label">Remote</span>
        {tunnelState === 'online' && <span className="dot-live" aria-label="Tunnel online" />}
      </button>
      <button
        type="button"
        className="icon-btn"
        aria-label="Toggle layout"
        title={settings.layoutVertical ? 'Show response beside request' : 'Show response below request'}
        onClick={() => void updateSettings({ layoutVertical: !settings.layoutVertical })}
      >
        <Icon name={settings.layoutVertical ? 'layout-v' : 'layout-h'} size={16} />
      </button>
      <button type="button" className="icon-btn" aria-label="Toggle theme" title="Toggle theme" onClick={nextTheme}>
        <Icon name={theme === 'light' ? 'moon' : 'sun'} size={16} />
      </button>
      <button type="button" className="icon-btn" aria-label="Settings" title="Settings" onClick={() => openModal({ type: 'settings' })}>
        <Icon name="settings" size={16} />
      </button>
    </header>
  )
}
