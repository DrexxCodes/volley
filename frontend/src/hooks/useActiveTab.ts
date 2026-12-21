import { useStore } from '../store/createStore'
import { tabsStore } from '../store/tabs'
import type { Tab } from '../store/tabs'

export function useActiveTab(): Tab | undefined {
  const tabs = useStore(tabsStore, (s) => s.tabs)
  const activeId = useStore(tabsStore, (s) => s.activeId)
  return tabs.find((t) => t.id === activeId)
}
