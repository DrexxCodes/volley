import { useEffect } from 'react'
import { BACKEND_MISSING, backendAvailable } from './bridge/api'
import { AppShell } from './components/layout/AppShell'
import { useTheme } from './hooks/useTheme'
import { useHotkeys } from './hooks/useHotkeys'
import { initCloud } from './store/cloud'
import { useStore } from './store/createStore'
import { initStreams } from './store/streams'
import { openDraftTab, tabsStore } from './store/tabs'
import { loadWorkspace, workspaceStore } from './store/workspace'
import { Spinner } from './components/common/Spinner'
import { WhatsNewModal } from './components/modals/WhatsNewModal'
import logoUrl from './assets/volley-logo.svg'

export function App() {
  const available = backendAvailable()
  useTheme()

  if (!available) {
    return (
      <div className="fullscreen-msg">
        <img src={logoUrl} alt="Volley" width={220} />
        <h1>Volley needs its backend</h1>
        <p>{BACKEND_MISSING}</p>
      </div>
    )
  }
  return <Ready />
}

function Ready() {
  const loaded = useStore(workspaceStore, (s) => s.loaded)
  const loadError = useStore(workspaceStore, (s) => s.loadError)
  useHotkeys()

  useEffect(() => {
    initStreams()
    initCloud()
    void loadWorkspace()
    if (tabsStore.get().tabs.length === 0) openDraftTab()
  }, [])

  if (!loaded) {
    return (
      <div className="fullscreen-msg">
        <Spinner size={28} />
      </div>
    )
  }
  return (
    <>
      {loadError && (
        <div className="banner-warn">Could not load the workspace: {loadError}</div>
      )}
      <AppShell />
      <WhatsNewModal />
    </>
  )
}
