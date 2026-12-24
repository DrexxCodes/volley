// State of the optional Volley account, the tunnel and the regions. Nothing
// here talks to the network until the user opens Remote or links an account.
import { api, onEvent } from '../bridge/api'
import type { CloudStatus, Region, RemoteRun, SyncResult, TunnelLog, TunnelStatus } from '../types/models'
import { createStore } from './createStore'
import { errMsg, toast } from './toasts'
import { refreshHistory } from './workspace'

export const EMPTY_STATUS: CloudStatus = {
  linked: false,
  offline: false,
  email: '',
  planSlug: '',
  planName: '',
  limits: {
    max_tunnels: 0, max_reserved_names: 0, custom_subdomain: false, requests_per_minute: 0, requests_per_day: 0,
    bandwidth_mb_per_day: 0, max_body_mb: 0, max_timeout_sec: 0, idle_timeout_min: 0, max_session_hours: 0,
    access_rules: false, regions: [], worker_runs_per_day: 0, worker_max_requests: 0, worker_concurrency: 0,
    data_retention_days: 0, cloud_sync: false, sync_storage_mb: 0,
  },
  baseUrl: '',
  relayUrl: '',
  syncEnabled: false,
  lastSync: 0,
  devAccess: false,
  linkInFlight: false,
}

const IDLE: TunnelStatus = { state: 'idle', name: '', url: '', port: 0, since: 0, requests: 0, bytesIn: 0, bytesOut: 0 }

interface CloudState {
  status: CloudStatus
  tunnel: TunnelStatus
  logs: TunnelLog[]
  regions: Region[]
  runs: RemoteRun[]
}

export const cloudStore = createStore<CloudState>({
  status: EMPTY_STATUS,
  tunnel: IDLE,
  logs: [],
  regions: [],
  runs: [],
})

const MAX_LOGS = 300

export async function refreshCloud(refresh = true): Promise<void> {
  try {
    const status = await api.cloudStatus(refresh)
    cloudStore.set({ status: { ...EMPTY_STATUS, ...status, limits: { ...EMPTY_STATUS.limits, ...status.limits } } })
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function refreshTunnel(): Promise<void> {
  try {
    const [tunnel, logs] = await Promise.all([api.tunnelStatus(), api.tunnelLogs()])
    cloudStore.set({ tunnel, logs: logs ?? [] })
  } catch {
    // The backend is not ready yet, the next event will bring the state.
  }
}

export async function refreshRegions(): Promise<void> {
  try {
    cloudStore.set({ regions: (await api.cloudRegions()) ?? [] })
  } catch (e) {
    toast.error(errMsg(e))
  }
}

export async function refreshRuns(): Promise<void> {
  try {
    cloudStore.set({ runs: (await api.remoteRuns()) ?? [] })
  } catch {
    // Nothing saved yet.
  }
}

let started = false

// Subscribes to backend events once. Called when the app starts.
export function initCloud(): void {
  if (started) return
  started = true
  void refreshTunnel()
  void refreshCloud(false)
  onEvent<TunnelStatus>('tunnel:status', (tunnel) => cloudStore.set({ tunnel }))
  onEvent<TunnelLog>('tunnel:log', (l) =>
    cloudStore.set((s) => ({ logs: [...s.logs, l].slice(-MAX_LOGS) })),
  )
  onEvent<string>('cloud:linked', (err) => {
    if (err) toast.error(err)
    else toast.success('Account linked')
    void refreshCloud(true)
  })
  onEvent<SyncResult>('cloud:synced', () => {
    void refreshHistory()
    void refreshRuns()
  })
}
