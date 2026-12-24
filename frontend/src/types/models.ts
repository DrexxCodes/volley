// Mirrors backend/models (Go). JSON field names are identical.
// The backend normalizes requests so arrays are never null, but treat every
// array defensively (`x ?? []`) because older files on disk may omit fields.

export type RequestKind = 'http' | 'websocket' | 'sse'

export type BodyMode =
  | 'none'
  | 'json'
  | 'text'
  | 'xml'
  | 'html'
  | 'form-urlencoded'
  | 'multipart'
  | 'binary'
  | 'graphql'

export type AuthType = 'inherit' | 'none' | 'bearer' | 'basic' | 'apikey' | 'oauth2'

export interface KeyValue {
  key: string
  value: string
  enabled: boolean
  description?: string
  secret?: boolean
}

export interface FormField {
  key: string
  value: string
  type: 'text' | 'file'
  enabled: boolean
}

export interface GraphQLBody {
  query: string
  variables: string
  operationName?: string
}

export interface Body {
  mode: BodyMode
  raw: string
  form: FormField[]
  filePath?: string
  graphql?: GraphQLBody
}

export type OAuth2Grant = 'client_credentials' | 'password' | 'authorization_code'

export interface OAuth2 {
  grantType: OAuth2Grant
  authUrl?: string
  tokenUrl: string
  clientId: string
  clientSecret: string
  scope?: string
  username?: string
  password?: string
  redirectPort?: number
  usePkce?: boolean
  clientAuth?: 'basic' | 'body'
  headerPrefix?: string
  accessToken?: string
  refreshToken?: string
  tokenType?: string
  expiresAt?: number // unix seconds
}

export interface Auth {
  type: AuthType
  token?: string
  username?: string
  password?: string
  keyName?: string
  keyValue?: string
  keyIn?: 'header' | 'query'
  oauth2?: OAuth2
}

// A null or missing field means "use the global setting".
export interface RequestSettings {
  timeoutMs?: number | null
  followRedirects?: boolean | null
  maxRedirects?: number | null
  verifyTls?: boolean | null
}

export type AssertionTarget = 'status' | 'header' | 'body' | 'json' | 'time' | 'size'
export type AssertionOperator =
  | 'equals'
  | 'notEquals'
  | 'contains'
  | 'notContains'
  | 'matches'
  | 'exists'
  | 'notExists'
  | 'gt'
  | 'gte'
  | 'lt'
  | 'lte'
  | 'type'

export interface Assertion {
  id: string
  enabled: boolean
  target: AssertionTarget
  property: string // header name or JSON path
  operator: AssertionOperator
  expected: string
}

export type CaptureSource = 'json' | 'header' | 'regex'

export interface Capture {
  id: string
  enabled: boolean
  variable: string
  source: CaptureSource
  path: string
}

// `url` is authoritative and includes the query string. `params` is a UI
// mirror of the query that the UI keeps in sync (disabled params live only
// in `params`). The engine never reads `params`.
export interface Request {
  id: string
  kind: RequestKind
  name: string
  method: string
  url: string
  params: KeyValue[]
  headers: KeyValue[]
  body: Body
  auth: Auth
  settings: RequestSettings
  preScript?: string
  postScript?: string
  assertions: Assertion[]
  captures: Capture[]
  docs?: string
  seq?: number
}

export interface Timing {
  dns: number
  tcp: number
  tls: number
  send: number
  wait: number
  download: number
  total: number
}

export interface Cookie {
  name: string
  value: string
  domain: string
  path: string
  expires?: string
  maxAge?: number
  secure: boolean
  httpOnly: boolean
  sameSite?: string
}

export interface Redirect {
  from: string
  to: string
  status: number
}

export interface TLSInfo {
  version: string
  cipherSuite: string
  serverName: string
  protocol?: string
  subject: string
  issuer: string
  notBefore: string
  notAfter: string
  dnsNames: string[]
  chainLength: number
}

export interface SentRequest {
  method: string
  url: string
  headers: KeyValue[]
  body: string
  bodySize: number
}

export interface TestResult {
  name: string
  passed: boolean
  message?: string
  source: 'assertion' | 'script'
}

export interface Response {
  status: number // 0 when the request failed before a response arrived
  statusText: string
  proto: string
  headers: KeyValue[]
  cookies: Cookie[]
  body: string
  bodyEncoding: 'text' | 'base64'
  contentType: string
  size: number
  truncated: boolean
  timing: Timing
  url: string
  remoteAddr?: string
  connReused: boolean
  redirects: Redirect[]
  tls?: TLSInfo
  sent: SentRequest
  error?: string
  errorHint?: string
  cancelled?: boolean
  tests: TestResult[]
  logs: string[]
  unresolved: string[]
  envUpdates?: Record<string, string>
}

export type NodeType = 'collection' | 'folder' | 'request'

export interface TreeNode {
  path: string // identifier, e.g. "my-api/users/get-user.request.json"
  name: string
  type: NodeType
  kind?: RequestKind
  method?: string
  children: TreeNode[]
}

export interface FolderMeta {
  name: string
  description?: string
  headers: KeyValue[]
  variables: KeyValue[]
  auth: Auth
  seq?: number
}

export interface Environment {
  id: string // empty when creating
  name: string
  variables: KeyValue[]
}

export interface ResolvedVariable {
  key: string
  value: string
  source: 'global' | 'collection' | 'environment'
  secret: boolean
}

export interface HistoryEntry {
  id: string
  timestamp: number // unix ms
  request: Request
  path?: string
  status: number
  statusText: string
  timeMs: number
  size: number
  error?: string
}

export interface ProxySettings {
  mode: 'none' | 'system' | 'custom'
  url: string
}

export interface Settings {
  theme: 'system' | 'light' | 'dark'
  timeoutMs: number
  followRedirects: boolean
  maxRedirects: number
  verifyTls: boolean
  proxy: ProxySettings
  caCertPath: string
  clientCertPath: string
  clientKeyPath: string
  maxResponseMb: number
  useCookieJar: boolean
  userAgent: string
  workspaceDir: string
  historyLimit: number
  activeEnvironment: string
  layoutVertical: boolean
  fontSize: number
}

export interface AppInfo {
  name: string
  version: string
  platform: string
  configDir: string
  workspaceDir: string
}

export interface SnippetLanguage {
  id: string
  label: string
}

export type ImportFormat = 'auto' | 'curl' | 'postman' | 'insomnia' | 'openapi' | 'volley'

export interface ImportSummary {
  format: string
  collections: string[]
  requests: number
  environments: number
  warnings: string[]
}

export type ExportFormat = 'volley' | 'postman'

export interface ExportedFile {
  fileName: string
  mimeType: string
  content: string
}

export interface RunConfig {
  path: string
  iterations: number
  delayMs: number
  stopOnFail: boolean
}

export interface RunResult {
  iteration: number
  path: string
  name: string
  method: string
  url: string
  status: number
  statusText: string
  timeMs: number
  size: number
  error?: string
  passed: number
  failed: number
  tests: TestResult[]
}

export interface RunSummary {
  total: number
  passed: number
  failed: number
  testsPassed: number
  testsFailed: number
  durationMs: number
  cancelled: boolean
  results: RunResult[]
}

export interface LoadConfig {
  path: string // saved request path; leave empty to use `request`
  request?: Request
  concurrency: number
  durationSec: number // 0 = no time limit
  totalRequests: number // 0 = no count limit
  steps?: Request[]
}

export interface LoadSecond {
  second: number
  count: number
  errors: number
  avgMs: number
}

export interface LoadProgress {
  elapsedSec: number
  sent: number
  success: number
  errors: number
  rps: number
  avgMs: number
}

export interface LoadResult {
  total: number
  success: number
  errors: number
  durationSec: number
  rps: number
  minMs: number
  maxMs: number
  avgMs: number
  p50Ms: number
  p90Ms: number
  p95Ms: number
  p99Ms: number
  bytesTotal: number
  statusCodes: Record<string, number>
  errorSamples: Record<string, number>
  series: LoadSecond[]
  cancelled: boolean
  steps?: LoadStep[]
}

export interface MockRoute {
  id: string
  enabled: boolean
  method: string // "*" matches any
  path: string // supports :param and a trailing *
  status: number
  headers: KeyValue[]
  body: string
  delayMs: number
  description?: string
}

export interface MockConfig {
  port: number
  cors: boolean
  routes: MockRoute[]
}

export interface MockStatus {
  running: boolean
  port: number
  url: string
  error?: string
}

export interface MockLog {
  time: number
  method: string
  path: string
  query: string
  status: number
  routeId?: string
  body: string
}

export interface StreamEvent {
  id: string // the session id the UI passed to WSConnect / SSEConnect
  protocol: 'ws' | 'sse'
  type: 'open' | 'message' | 'close' | 'error'
  direction?: 'in' | 'out'
  event?: string
  data?: string
  binary?: boolean
  lastId?: string
  error?: string
  time: number
}

export interface UpdateInfo {
  current: string
  latest: string
  available: boolean
  notes: string
  url: string
}

// ---- Cloud account, tunnel and remote regions (mirror of backend/models/cloud.go)

// -1 means unlimited.
export interface PlanLimits {
  max_tunnels: number
  max_reserved_names: number
  custom_subdomain: boolean
  requests_per_minute: number
  requests_per_day: number
  bandwidth_mb_per_day: number
  max_body_mb: number
  max_timeout_sec: number
  idle_timeout_min: number
  max_session_hours: number
  access_rules: boolean
  regions: string[]
  worker_runs_per_day: number
  worker_max_requests: number
  worker_concurrency: number
  data_retention_days: number
  cloud_sync: boolean
  sync_storage_mb: number
}

export interface TunnelRules {
  apiKeyHeader: string
  apiKey: string
  addHeaders: KeyValue[]
  removeHeaders: string[]
  userAgent: string
  timeoutSec: number
  allowedMethods: string[]
  allowedIps: string[]
  cors: boolean
  hostHeader: string
}

export interface TunnelConfig {
  port: number
  name: string
  rules: TunnelRules
}

export type TunnelState = 'idle' | 'connecting' | 'online' | 'reconnecting' | 'error'

export interface TunnelStatus {
  state: TunnelState
  name: string
  url: string
  port: number
  since: number
  requests: number
  bytesIn: number
  bytesOut: number
  error?: string
}

export interface TunnelLog {
  time: number
  method: string
  path: string
  status: number
  durationMs: number
  bytesIn: number
  bytesOut: number
  remoteIp: string
  blocked?: boolean
  error?: string
}

export interface CloudStatus {
  linked: boolean
  offline: boolean
  email: string
  planSlug: string
  planName: string
  limits: PlanLimits
  baseUrl: string
  relayUrl: string
  syncEnabled: boolean
  lastSync: number
  devAccess: boolean
  error?: string
  linkInFlight: boolean
}

export interface CloudSettings {
  baseUrl: string
  relayUrl: string
  syncEnabled: boolean
}

export interface LinkSession {
  userCode: string
  verifyUrl: string
  expiresIn: number
}

export interface Region {
  slug: string
  name: string
  country: string
  allowed: boolean
  isDev: boolean
  online: boolean
}

export interface RemoteRunConfig {
  regions: string[]
  repeat: number
  concurrency: number
}

export interface RemoteTiming {
  dns: number
  connect: number
  tls: number
  ttfb: number
  total: number
}

export interface RemoteRegionResult {
  region: string
  status: number
  error?: string
  remoteIp: string
  samples: RemoteTiming[]
  minMs: number
  avgMs: number
  p95Ms: number
  maxMs: number
  failures: number
  headers: KeyValue[]
  body: string
  bodyCutOff: boolean
}

export interface RemoteRun {
  id: string
  time: number
  method: string
  url: string
  results: RemoteRegionResult[]
  updatedAt: number
}

export interface SyncResult {
  pushed: number
  pulled: number
  at: number
  capped: boolean
  disabled: boolean
}

// Port mirror (backend/mirror).
export interface MirrorConfig {
  watch: boolean
  targetHost: string
  targetPort: number
  https: boolean
  listenPort: number
  lan: boolean
}

export interface MirrorStatus {
  running: boolean
  urls: string[]
  target: string
  watch: boolean
  error: string
}

export interface MirrorMessage {
  headers: { key: string; value: string }[]
  body: string
  binary: boolean
  truncated: boolean
  size: number
}

export interface MirrorEdit {
  method: string
  uri: string
  headers: { key: string; value: string }[]
  body: string
  keepBody: boolean
}

export interface MirrorEntry {
  id: number
  replayOf: number
  time: number
  client: string
  method: string
  uri: string
  proto: string
  done: boolean
  status: number
  error: string
  waitMs: number
  totalMs: number
  request: MirrorMessage
  response: MirrorMessage
}

export interface LoadStep {
  name: string
  count: number
  errors: number
  avgMs: number
  p95Ms: number
}

export interface StepOutcome {
  iteration: number
  user: number
  step: number
  name: string
  method: string
  url: string
  status: number
  ms: number
  ok: boolean
  error: string
  logs: string[] | null
  requestBody: string
  responseBody: string
}
