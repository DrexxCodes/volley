import { useRef, useState } from 'react'
import { useStore } from '../../store/createStore'
import { closeTab, isDirty, openNewOfKind, setActive, tabsStore } from '../../store/tabs'
import type { Tab } from '../../store/tabs'
import { MethodBadge } from '../common/Badge'
import { Icon } from '../common/Icon'
import { ContextMenu } from '../common/ContextMenu'
import { useOutsideClick } from '../../hooks/useOutsideClick'

export function RequestTabs() {
  const tabs = useStore(tabsStore, (s) => s.tabs)
  const activeId = useStore(tabsStore, (s) => s.activeId)
  const [menu, setMenu] = useState<{ x: number; y: number; id: string } | null>(null)

  return (
    <div className="req-tabs-bar">
      <div className="req-tabs-scroll" role="tablist">
        {tabs.map((t) => (
          <TabItem key={t.id} tab={t} active={t.id === activeId} onContext={(x, y) => setMenu({ x, y, id: t.id })} />
        ))}
      </div>
      <NewMenu />
      {menu && (
        <ContextMenu
          x={menu.x}
          y={menu.y}
          onClose={() => setMenu(null)}
          items={[
            { label: 'Close', onClick: () => closeTab(menu.id) },
            {
              label: 'Close others',
              onClick: () => tabs.filter((t) => t.id !== menu.id).forEach((t) => closeTab(t.id)),
            },
          ]}
        />
      )}
    </div>
  )
}

function TabItem({ tab, active, onContext }: { tab: Tab; active: boolean; onContext: (x: number, y: number) => void }) {
  const dirty = isDirty(tab)
  return (
    <div
      role="tab"
      tabIndex={0}
      aria-selected={active}
      className={'req-tab' + (active ? ' active' : '')}
      onClick={() => setActive(tab.id)}
      onKeyDown={(e) => {
        if (e.key === 'Enter') setActive(tab.id)
      }}
      onMouseDown={(e) => {
        if (e.button === 1) {
          e.preventDefault()
          closeTab(tab.id)
        }
      }}
      onContextMenu={(e) => {
        e.preventDefault()
        onContext(e.clientX, e.clientY)
      }}
      title={tab.request.name}
    >
      <MethodBadge method={tab.request.method} kind={tab.request.kind} />
      <span className="req-tab-name">{tab.request.name || 'Untitled'}</span>
      {dirty && <span className="dirty-dot" aria-label="Unsaved changes" />}
      <button
        type="button"
        className="icon-btn tab-close"
        aria-label={'Close ' + tab.request.name}
        onClick={(e) => {
          e.stopPropagation()
          closeTab(tab.id)
        }}
      >
        <Icon name="x" size={12} />
      </button>
    </div>
  )
}

function NewMenu() {
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement | null>(null)
  useOutsideClick(ref, () => setOpen(false), open)
  const pick = (k: 'http' | 'graphql' | 'websocket' | 'sse') => {
    setOpen(false)
    openNewOfKind(k)
  }
  return (
    <div className="new-menu" ref={ref}>
      <button type="button" className="icon-btn" aria-label="New request" title="New request (Ctrl+T)" onClick={() => setOpen(!open)}>
        <Icon name="plus" size={15} />
      </button>
      {open && (
        <div className="dropdown" role="menu">
          <button type="button" className="menu-item" onClick={() => pick('http')}>HTTP request</button>
          <button type="button" className="menu-item" onClick={() => pick('graphql')}>GraphQL</button>
          <button type="button" className="menu-item" onClick={() => pick('websocket')}>WebSocket</button>
          <button type="button" className="menu-item" onClick={() => pick('sse')}>Server-Sent Events</button>
        </div>
      )}
    </div>
  )
}
