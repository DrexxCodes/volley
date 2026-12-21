// Open request tabs. Each tab holds the working copy of a request, a snapshot
// of its last saved state (for dirty tracking) and the latest response.
import { api } from '../bridge/api'
import type { Request, RequestKind, Response } from '../types/models'
import { errorResponse, newGraphQLRequest, newRequest, normalizeRequest, normalizeResponse } from '../utils/defaults'
import { uid } from '../utils/id'
import { isUnder } from '../utils/tree'
import { createStore } from './createStore'
import { errMsg, toast } from './toasts'
import { removeSession, disconnectStream } from './streams'
import { confirmDialog, openModal } from './ui'
import { refreshEnvironments, refreshHistory, refreshTree } from './workspace'

export interface Tab {
  id: string // session id for streams and React key, never changes
  path: string // saved path, '' for drafts
  request: Request
  // JSON of the request at the last save/open. The tab is dirty when the
  // current request serializes differently.
  snapshot: string
  response: Response | null
  loading: boolean
  cancelling: boolean
  runId: string
  startedAt: number
  reqTab: string
  resTab: string
  bannerDismissed: boolean
}

interface TabsState {
  tabs: Tab[]
  activeId: string
}

export const tabsStore = createStore<TabsState>({ tabs: [], activeId: '' })

export function snapshotOf(req: Request): string {
  return JSON.stringify(req)
}

export function isDirty(tab: Tab): boolean {
  return snapshotOf(tab.request) !== tab.snapshot
}

export function getTab(id: string): Tab | undefined {
  return tabsStore.get().tabs.find((t) => t.id === id)
}

function makeTab(request: Request, path: string): Tab {
  return {
    id: uid(),
    path,
    request,
    snapshot: snapshotOf(request),
    response: null,
    loading: false,
    cancelling: false,
    runId: '',
    startedAt: 0,
    reqTab: 'params',
    resTab: 'body',
    bannerDismissed: false,
  }
}

export function patchTab(id: string, patch: Partial<Tab>): void {
  tabsStore.set((s) => ({ tabs: s.tabs.map((t) => (t.id === id ? { ...t, ...patch } : t)) }))
}

export function updateRequest(id: string, fn: (r: Request) => Request): void {
  tabsStore.set((s) => ({
    tabs: s.tabs.map((t) => (t.id === id ? { ...t, request: fn(t.request) } : t)),
  }))
}

export function setActive(id: string): void {
  tabsStore.set({ activeId: id })
}

export function openDraftTab(req?: Request): string {
  const tab = makeTab(req ?? newRequest('http'), '')
  tabsStore.set((s) => ({ tabs: [...s.tabs, tab], activeId: tab.id }))
  return tab.id
}

export function openNewOfKind(kind: RequestKind | 'graphql'): string {
  if (kind === 'graphql') return openDraftTab(newGraphQLRequest())
  const name =
    kind === 'websocket' ? 'New WebSocket' : kind === 'sse' ? 'New SSE Stream' : 'New Request'
  return openDraftTab(newRequest(kind, name))
}

export function openFromHistory(req: Request): void {
  openDraftTab({ ...normalizeRequest(req), id: uid() })
}

export async function openRequest(path: string): Promise<void> {
  const existing = tabsStore.get().tabs.find((t) => t.path === path)
  if (existing) {
    setActive(existing.id)
    return
  }
  try {
    const req = normalizeRequest(await api.getRequest(path))
    const tab = makeTab(req, path)
    tabsStore.set((s) => ({ tabs: [...s.tabs, tab], activeId: tab.id }))
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export function closeTab(id: string, force = false): void {
  const tab = getTab(id)
  if (!tab) return
  if (!force && isDirty(tab)) {
    confirmDialog({
      title: 'Discard unsaved changes?',
      message: '"' + (tab.request.name || 'Untitled') + '" has unsaved changes.',
      confirmLabel: 'Close without saving',
      danger: true,
      onConfirm: () => closeTab(id, true),
    })
    return
  }
  if (tab.loading) void api.cancel(tab.runId).catch(() => undefined)
  if (tab.request.kind !== 'http') {
    void disconnectStream(id, tab.request.kind)
    removeSession(id)
  }
  const { tabs, activeId } = tabsStore.get()
  const idx = tabs.findIndex((t) => t.id === id)
  const rest = tabs.filter((t) => t.id !== id)
  let next = activeId
  if (activeId === id) next = rest[Math.min(idx, rest.length - 1)]?.id ?? ''
  tabsStore.set({ tabs: rest, activeId: next })
  if (rest.length === 0) openDraftTab()
}

export function cycleTab(delta: number): void {
  const { tabs, activeId } = tabsStore.get()
  if (tabs.length < 2) return
  const i = tabs.findIndex((t) => t.id === activeId)
  const n = (i + delta + tabs.length) % tabs.length
  const target = tabs[n]
  if (target) setActive(target.id)
}

export async function sendTab(id: string): Promise<void> {
  const tab = getTab(id)
  if (!tab || tab.loading || tab.request.kind !== 'http') return
  if (tab.request.url.trim() === '') {
    toast.error('Enter a URL first')
    return
  }
  const runId = uid()
  const req = tab.request
  patchTab(id, { loading: true, cancelling: false, runId, startedAt: Date.now(), bannerDismissed: false })
  let res: Response
  try {
    res = normalizeResponse(await api.sendRequest(req, tab.path, runId))
  } catch (e) {
    res = errorResponse(req, errMsg(e), getTab(id)?.cancelling === true)
  }
  if (getTab(id)) {
    const cur = getTab(id)
    // Failed requests land on the Request tab so users see what was sent.
    patchTab(id, {
      loading: false,
      cancelling: false,
      response: res,
      resTab: res.error && cur && cur.resTab === 'body' ? 'request' : (cur?.resTab ?? 'body'),
    })
  }
  const updates = res.envUpdates
  if (updates && Object.keys(updates).length > 0) void refreshEnvironments()
  void refreshHistory()
}

export async function cancelTab(id: string): Promise<void> {
  const tab = getTab(id)
  if (!tab || !tab.loading) return
  patchTab(id, { cancelling: true })
  try {
    await api.cancel(tab.runId)
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function saveTab(id: string): Promise<boolean> {
  const tab = getTab(id)
  if (!tab) return false
  if (tab.path === '') {
    openModal({ type: 'saveRequest', tabId: id })
    return false
  }
  const req = tab.request
  try {
    const node = await api.saveRequest(tab.path, req)
    patchTab(id, { path: node?.path || tab.path, snapshot: snapshotOf(req) })
    void refreshTree()
    toast.success('Saved')
    return true
  } catch (e) {
    toast.error(errMsg(e))
    return false
  }
}

export async function saveTabAs(id: string, parentPath: string, name: string): Promise<boolean> {
  const tab = getTab(id)
  if (!tab) return false
  const req: Request = { ...tab.request, name }
  try {
    const node = await api.createRequest(parentPath, req)
    patchTab(id, { path: node.path, request: req, snapshot: snapshotOf(req) })
    void refreshTree()
    toast.success('Saved')
    return true
  } catch (e) {
    toast.error(errMsg(e))
    return false
  }
}

// After a rename or move: point open tabs at the new path.
export function remapPaths(oldPath: string, newPath: string): void {
  tabsStore.set((s) => ({
    tabs: s.tabs.map((t) =>
      t.path !== '' && isUnder(t.path, oldPath) ? { ...t, path: newPath + t.path.slice(oldPath.length) } : t,
    ),
  }))
}

// After a delete: tabs that pointed inside it become unsaved drafts.
export function detachPaths(deleted: string): void {
  tabsStore.set((s) => ({
    tabs: s.tabs.map((t) => (t.path !== '' && isUnder(t.path, deleted) ? { ...t, path: '', snapshot: '' } : t)),
  }))
}

// Reload a clean tab from disk (used after a rename changed the stored name).
export async function reloadIfClean(path: string): Promise<void> {
  const tab = tabsStore.get().tabs.find((t) => t.path === path)
  if (!tab || isDirty(tab)) return
  try {
    const req = normalizeRequest(await api.getRequest(path))
    patchTab(tab.id, { request: req, snapshot: snapshotOf(req) })
  } catch {
    // ignore
  }
}
