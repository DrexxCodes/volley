import { useRef } from 'react'
import type { PointerEvent } from 'react'
import { useActiveTab } from '../../hooks/useActiveTab'
import { useStore } from '../../store/createStore'
import { uiStore } from '../../store/ui'
import { workspaceStore } from '../../store/workspace'
import { Toasts } from '../common/Toasts'
import { ModalHost } from '../modals/ModalHost'
import { RequestEditor } from '../request/RequestEditor'
import { RequestTabs } from '../request/RequestTabs'
import { ResponsePanel } from '../response/ResponsePanel'
import { Sidebar } from '../sidebar/Sidebar'
import { Footer } from './Footer'
import { SplitPane } from './SplitPane'
import { TopBar } from './TopBar'

export function AppShell() {
  const width = useStore(uiStore, (s) => s.sidebarWidth)
  const collapsed = useStore(uiStore, (s) => s.sidebarCollapsed)
  const ratio = useStore(uiStore, (s) => s.splitRatio)
  const vertical = useStore(workspaceStore, (s) => s.settings.layoutVertical)
  const tab = useActiveTab()
  const startX = useRef(0)
  const startW = useRef(0)

  const onDown = (e: PointerEvent<HTMLDivElement>) => {
    e.preventDefault()
    const target = e.currentTarget
    target.setPointerCapture(e.pointerId)
    startX.current = e.clientX
    startW.current = width
    const move = (ev: globalThis.PointerEvent) => {
      uiStore.set({ sidebarWidth: Math.min(640, Math.max(180, startW.current + ev.clientX - startX.current)) })
    }
    const up = () => {
      target.removeEventListener('pointermove', move)
      target.removeEventListener('pointerup', up)
    }
    target.addEventListener('pointermove', move)
    target.addEventListener('pointerup', up)
  }

  return (
    <div className="app-shell">
      <TopBar />
      <div className="app-body">
        {!collapsed && (
          <>
            <aside className="sidebar" style={{ width }}>
              <Sidebar />
            </aside>
            <div className="sidebar-handle" role="separator" aria-orientation="vertical" onPointerDown={onDown} />
          </>
        )}
        <main className="main-area">
          <RequestTabs />
          {tab ? (
            tab.request.kind === 'http' ? (
              <SplitPane
                key={tab.id}
                vertical={vertical}
                ratio={ratio}
                onRatio={(r) => uiStore.set({ splitRatio: r })}
                first={<RequestEditor tab={tab} />}
                second={<ResponsePanel tab={tab} />}
              />
            ) : (
              <div className="main-single" key={tab.id}>
                <RequestEditor tab={tab} />
              </div>
            )
          ) : null}
        </main>
      </div>
      <Footer />
      <ModalHost />
      <Toasts />
    </div>
  )
}

