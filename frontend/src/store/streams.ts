// WebSocket and SSE session state, keyed by tab id (the tab id is the session id).
import { api, onEvent } from '../bridge/api'
import type { Request, StreamEvent } from '../types/models'
import { uid } from '../utils/id'
import { createStore } from './createStore'
import { errMsg, toast } from './toasts'

export type StreamState = 'idle' | 'connecting' | 'open' | 'closed' | 'error'

export interface StreamMessage {
  id: string
  direction: 'in' | 'out' | 'system'
  time: number
  data: string
  binary: boolean
  event?: string
  lastId?: string
}

export interface StreamSession {
  state: StreamState
  error: string
  messages: StreamMessage[]
}

const EMPTY: StreamSession = { state: 'idle', error: '', messages: [] }
const MAX_MESSAGES = 5000

export const streamStore = createStore<{ sessions: Record<string, StreamSession> }>({ sessions: {} })

export function getSession(id: string): StreamSession {
  return streamStore.get().sessions[id] ?? EMPTY
}

function patchSession(id: string, fn: (s: StreamSession) => StreamSession): void {
  streamStore.set((st) => ({ sessions: { ...st.sessions, [id]: fn(st.sessions[id] ?? EMPTY) } }))
}

function addMessage(id: string, m: Omit<StreamMessage, 'id'>): void {
  patchSession(id, (s) => ({
    ...s,
    messages: [...s.messages, { ...m, id: uid() }].slice(-MAX_MESSAGES),
  }))
}

export function clearMessages(id: string): void {
  patchSession(id, (s) => ({ ...s, messages: [] }))
}

export function removeSession(id: string): void {
  streamStore.set((st) => {
    const next = { ...st.sessions }
    delete next[id]
    return { sessions: next }
  })
}

let started = false
export function initStreams(): void {
  if (started) return
  started = true
  onEvent<StreamEvent>('stream:event', (ev) => {
    if (!ev || !ev.id) return
    if (ev.type === 'open') {
      patchSession(ev.id, (s) => ({ ...s, state: 'open', error: '' }))
      addMessage(ev.id, { direction: 'system', time: ev.time, data: 'Connected', binary: false })
    } else if (ev.type === 'close') {
      patchSession(ev.id, (s) => ({ ...s, state: 'closed' }))
      addMessage(ev.id, {
        direction: 'system',
        time: ev.time,
        data: 'Disconnected' + (ev.error ? ': ' + ev.error : ''),
        binary: false,
      })
    } else if (ev.type === 'error') {
      patchSession(ev.id, (s) => ({ ...s, state: 'error', error: ev.error ?? 'Connection error' }))
      addMessage(ev.id, {
        direction: 'system',
        time: ev.time,
        data: 'Error: ' + (ev.error ?? 'unknown'),
        binary: false,
      })
    } else if (ev.type === 'message') {
      // Outgoing messages are logged locally when sent, so skip the echo.
      if (ev.direction === 'out') return
      const m: Omit<StreamMessage, 'id'> = {
        direction: 'in',
        time: ev.time,
        data: ev.data ?? '',
        binary: ev.binary ?? false,
      }
      if (ev.event) m.event = ev.event
      if (ev.lastId) m.lastId = ev.lastId
      addMessage(ev.id, m)
    }
  })
}

export async function connectStream(id: string, req: Request, path: string): Promise<void> {
  patchSession(id, (s) => ({ ...s, state: 'connecting', error: '' }))
  try {
    if (req.kind === 'websocket') await api.wsConnect(id, req, path)
    else await api.sseConnect(id, req, path)
  } catch (e) {
    patchSession(id, (s) => ({ ...s, state: 'error', error: errMsg(e) }))
    addMessage(id, { direction: 'system', time: Date.now(), data: 'Error: ' + errMsg(e), binary: false })
  }
}

export async function disconnectStream(id: string, kind: Request['kind']): Promise<void> {
  try {
    if (kind === 'websocket') await api.wsClose(id)
    else await api.sseClose(id)
  } catch {
    // already closed
  }
  patchSession(id, (s) => (s.state === 'idle' ? s : { ...s, state: 'closed' }))
}

export async function sendStreamMessage(id: string, message: string, binary: boolean): Promise<boolean> {
  try {
    await api.wsSend(id, message, binary)
    addMessage(id, { direction: 'out', time: Date.now(), data: message, binary })
    return true
  } catch (e) {
    toast.error(errMsg(e))
    return false
  }
}
