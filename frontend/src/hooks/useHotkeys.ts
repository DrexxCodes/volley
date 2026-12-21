import { useEffect } from 'react'
import { closeTab, cycleTab, openDraftTab, saveTab, sendTab, tabsStore } from '../store/tabs'
import { uiStore } from '../store/ui'

// Global keyboard shortcuts. Ctrl or Cmd works on every platform.
export function useHotkeys(): void {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const mod = e.ctrlKey || e.metaKey
      if (!mod || uiStore.get().modals.length > 0) return
      const activeId = tabsStore.get().activeId
      if (e.key === 'Enter') {
        e.preventDefault()
        void sendTab(activeId)
      } else if (e.key.toLowerCase() === 's' && !e.shiftKey) {
        e.preventDefault()
        void saveTab(activeId)
      } else if (e.key.toLowerCase() === 't' && !e.shiftKey) {
        e.preventDefault()
        openDraftTab()
      } else if (e.key.toLowerCase() === 'w') {
        e.preventDefault()
        closeTab(activeId)
      } else if (e.shiftKey && e.code === 'BracketLeft') {
        e.preventDefault()
        cycleTab(-1)
      } else if (e.shiftKey && e.code === 'BracketRight') {
        e.preventDefault()
        cycleTab(1)
      } else if (e.key === 'Tab') {
        e.preventDefault()
        cycleTab(e.shiftKey ? -1 : 1)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])
}
