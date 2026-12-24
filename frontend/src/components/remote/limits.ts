import type { PlanLimits, TunnelRules } from '../../types/models'

// -1 means unlimited and 0 means the plan does not include the feature.
export function fmtNum(n: number, unit = ''): string {
  if (n < 0) return 'Unlimited'
  if (n === 0) return 'Not included'
  return n.toLocaleString() + (unit ? ' ' + unit : '')
}

export function fmtFlag(on: boolean): string {
  return on ? 'Included' : 'Not included'
}

export function fmtRegions(l: PlanLimits): string {
  if (l.regions.includes('*')) return 'All regions'
  return l.regions.length > 0 ? l.regions.join(', ') : 'Not included'
}

export interface LimitRow {
  label: string
  value: (l: PlanLimits) => string
}

// The rows shown in the plan summary, grouped the way the pricing page is.
export const LIMIT_ROWS: LimitRow[] = [
  { label: 'Tunnels at once', value: (l) => fmtNum(l.max_tunnels) },
  { label: 'Choose the tunnel name', value: (l) => fmtFlag(l.custom_subdomain) },
  { label: 'Reserved names', value: (l) => fmtNum(l.max_reserved_names) },
  { label: 'Requests per minute', value: (l) => fmtNum(l.requests_per_minute) },
  { label: 'Requests per day', value: (l) => fmtNum(l.requests_per_day) },
  { label: 'Bandwidth per day', value: (l) => fmtNum(l.bandwidth_mb_per_day, 'MB') },
  { label: 'Largest body', value: (l) => fmtNum(l.max_body_mb, 'MB') },
  { label: 'Longest timeout', value: (l) => fmtNum(l.max_timeout_sec, 's') },
  { label: 'Session length', value: (l) => fmtNum(l.max_session_hours, 'h') },
  { label: 'Idle shutdown', value: (l) => fmtNum(l.idle_timeout_min, 'min') },
  { label: 'API key, IP and CORS rules', value: (l) => fmtFlag(l.access_rules) },
  { label: 'Regions', value: fmtRegions },
  { label: 'Remote runs per day', value: (l) => fmtNum(l.worker_runs_per_day) },
  { label: 'Requests per remote run', value: (l) => fmtNum(l.worker_max_requests) },
  { label: 'Remote concurrency', value: (l) => fmtNum(l.worker_concurrency) },
  { label: 'Data retention', value: (l) => fmtNum(l.data_retention_days, 'days') },
  { label: 'Cloud sync', value: (l) => fmtFlag(l.cloud_sync) },
  { label: 'Sync storage', value: (l) => fmtNum(l.sync_storage_mb, 'MB') },
]

export const DEFAULT_RULES: TunnelRules = {
  apiKeyHeader: 'X-API-Key',
  apiKey: '',
  addHeaders: [],
  removeHeaders: [],
  userAgent: '',
  timeoutSec: 30,
  allowedMethods: [],
  allowedIps: [],
  cors: false,
  hostHeader: '',
}

export const METHODS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS']
