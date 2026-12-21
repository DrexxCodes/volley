import { useStore } from '../../store/createStore'
import { uiStore } from '../../store/ui'
import type { SidebarTab } from '../../store/ui'
import { Tabs } from '../common/Tabs'
import { CollectionTree } from './CollectionTree'
import { HistoryList } from './HistoryList'

export function Sidebar() {
  const tab = useStore(uiStore, (s) => s.sidebarTab)
  return (
    <div className="sidebar-inner">
      <Tabs
        className="side-tabs"
        active={tab}
        onChange={(id) => uiStore.set({ sidebarTab: id as SidebarTab })}
        tabs={[
          { id: 'collections', label: 'Collections' },
          { id: 'history', label: 'History' },
        ]}
      />
      {tab === 'collections' ? <CollectionTree /> : <HistoryList />}
    </div>
  )
}
