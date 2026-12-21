import { api } from '../bridge/api'
import type { AppInfo, Environment, HistoryEntry, Settings, TreeNode } from '../types/models'
import { DEFAULT_SETTINGS } from '../utils/defaults'
import { createStore } from './createStore'
import { errMsg, toast } from './toasts'

interface WorkspaceState {
  loaded: boolean
  loadError: string
  tree: TreeNode[]
  environments: Environment[]
  globals: Environment | null
  settings: Settings
  history: HistoryEntry[]
  appInfo: AppInfo | null
  // Bumped whenever variables may have changed, so inputs can refetch.
  varsVersion: number
}

export const workspaceStore = createStore<WorkspaceState>({
  loaded: false,
  loadError: '',
  tree: [],
  environments: [],
  globals: null,
  settings: DEFAULT_SETTINGS,
  history: [],
  appInfo: null,
  varsVersion: 0,
})

export async function refreshTree(): Promise<void> {
  try {
    const tree = await api.listCollections()
    workspaceStore.set({ tree: tree ?? [], varsVersion: workspaceStore.get().varsVersion + 1 })
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function refreshEnvironments(): Promise<void> {
  try {
    const [environments, globals, settings] = await Promise.all([
      api.listEnvironments(),
      api.getGlobals(),
      api.getSettings(),
    ])
    workspaceStore.set({
      environments: environments ?? [],
      globals: globals ?? null,
      settings: { ...DEFAULT_SETTINGS, ...settings },
      varsVersion: workspaceStore.get().varsVersion + 1,
    })
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function refreshHistory(): Promise<void> {
  try {
    const history = await api.listHistory()
    workspaceStore.set({ history: history ?? [] })
  } catch {
    // history is non critical
  }
}

export async function loadWorkspace(): Promise<void> {
  try {
    const [settings, appInfo, tree, environments, globals, history] = await Promise.all([
      api.getSettings(),
      api.appInfo(),
      api.listCollections(),
      api.listEnvironments(),
      api.getGlobals(),
      api.listHistory(),
    ])
    workspaceStore.set({
      loaded: true,
      loadError: '',
      settings: { ...DEFAULT_SETTINGS, ...settings },
      appInfo,
      tree: tree ?? [],
      environments: environments ?? [],
      globals: globals ?? null,
      history: history ?? [],
    })
  } catch (e) {
    workspaceStore.set({ loaded: true, loadError: errMsg(e) })
  }
}

// Saves a partial settings change. Returns true on success.
export async function updateSettings(patch: Partial<Settings>): Promise<boolean> {
  const before = workspaceStore.get().settings
  const merged = { ...before, ...patch }
  workspaceStore.set({ settings: merged })
  try {
    const saved = await api.saveSettings(merged)
    workspaceStore.set({ settings: { ...DEFAULT_SETTINGS, ...(saved ?? merged) } })
    return true
  } catch (e) {
    workspaceStore.set({ settings: before })
    toast.error(errMsg(e))
    return false
  }
}

export async function setActiveEnvironment(id: string): Promise<void> {
  const before = workspaceStore.get().settings
  workspaceStore.set({
    settings: { ...before, activeEnvironment: id },
    varsVersion: workspaceStore.get().varsVersion + 1,
  })
  try {
    await api.setActiveEnvironment(id)
  } catch (e) {
    workspaceStore.set({ settings: before })
    toast.error(errMsg(e))
  }
}
