import { createStore } from './createStore'
import { uid } from '../utils/id'

export type ToastKind = 'success' | 'error' | 'info'
export interface Toast {
  id: string
  kind: ToastKind
  message: string
}

export const toastStore = createStore<{ toasts: Toast[] }>({ toasts: [] })

export function dismissToast(id: string): void {
  toastStore.set((s) => ({ toasts: s.toasts.filter((t) => t.id !== id) }))
}

function push(kind: ToastKind, message: string, ms: number): void {
  const id = uid()
  toastStore.set((s) => ({ toasts: [...s.toasts, { id, kind, message }].slice(-5) }))
  setTimeout(() => dismissToast(id), ms)
}

export const toast = {
  success: (m: string) => push('success', m, 3000),
  info: (m: string) => push('info', m, 3500),
  error: (m: string) => push('error', m, 6500),
}

export function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : String(e)
}
