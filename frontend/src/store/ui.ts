import { createStore } from './createStore'
import { loadPref, savePref } from '../utils/storage'
import type { Request } from '../types/models'

export type ModalState =
  | { type: 'settings' }
  | { type: 'environments' }
  | { type: 'import' }
  | { type: 'snippet'; tabId: string }
  | { type: 'runner'; path?: string }
  | { type: 'loadtest'; path?: string; tabId?: string }
  | { type: 'mock' }
  | { type: 'mirror' }
  | { type: 'remote'; tab?: 'tunnel' | 'regions' | 'account' }
  | { type: 'folder'; path: string }
  | { type: 'saveRequest'; tabId: string; closeAfter?: boolean }
  | { type: 'schema'; text: string }
  | {
      type: 'confirm'
      title: string
      message: string
      confirmLabel: string
      danger?: boolean
      onConfirm: () => void
    }
  | {
      type: 'prompt'
      title: string
      label: string
      initial: string
      confirmLabel: string
      onSubmit: (value: string) => void
    }

export type SidebarTab = 'collections' | 'history'

interface UiState {
  modals: ModalState[]
  sidebarWidth: number
  sidebarCollapsed: boolean
  sidebarTab: SidebarTab
  expanded: Record<string, boolean>
  splitRatio: number
  curlDraft: Request | null
}

export const uiStore = createStore<UiState>({
  modals: [],
  sidebarWidth: loadPref('sidebarWidth', 280),
  sidebarCollapsed: loadPref('sidebarCollapsed', false),
  sidebarTab: loadPref<SidebarTab>('sidebarTab', 'collections'),
  expanded: loadPref<Record<string, boolean>>('expanded', {}),
  splitRatio: loadPref('splitRatio', 0.5),
  curlDraft: null,
})

// Persist the small prefs whenever they change.
let prev = uiStore.get()
uiStore.subscribe(() => {
  const s = uiStore.get()
  if (s.sidebarWidth !== prev.sidebarWidth) savePref('sidebarWidth', s.sidebarWidth)
  if (s.sidebarCollapsed !== prev.sidebarCollapsed) savePref('sidebarCollapsed', s.sidebarCollapsed)
  if (s.sidebarTab !== prev.sidebarTab) savePref('sidebarTab', s.sidebarTab)
  if (s.expanded !== prev.expanded) savePref('expanded', s.expanded)
  if (s.splitRatio !== prev.splitRatio) savePref('splitRatio', s.splitRatio)
  prev = s
})

export function openModal(m: ModalState): void {
  uiStore.set((s) => ({ modals: [...s.modals, m] }))
}

export function closeTopModal(): void {
  uiStore.set((s) => ({ modals: s.modals.slice(0, -1) }))
}

export function closeModalAt(index: number): void {
  uiStore.set((s) => ({ modals: s.modals.filter((_, i) => i !== index) }))
}

export function confirmDialog(opts: {
  title: string
  message: string
  confirmLabel?: string
  danger?: boolean
  onConfirm: () => void
}): void {
  openModal({
    type: 'confirm',
    title: opts.title,
    message: opts.message,
    confirmLabel: opts.confirmLabel ?? 'Confirm',
    danger: opts.danger ?? false,
    onConfirm: opts.onConfirm,
  })
}

export function promptDialog(opts: {
  title: string
  label: string
  initial?: string
  confirmLabel?: string
  onSubmit: (value: string) => void
}): void {
  openModal({
    type: 'prompt',
    title: opts.title,
    label: opts.label,
    initial: opts.initial ?? '',
    confirmLabel: opts.confirmLabel ?? 'OK',
    onSubmit: opts.onSubmit,
  })
}

export function toggleExpanded(path: string, value?: boolean): void {
  uiStore.set((s) => {
    const next = { ...s.expanded }
    const cur = next[path] === true
    const want = value === undefined ? !cur : value
    if (want) next[path] = true
    else delete next[path]
    return { expanded: next }
  })
}
