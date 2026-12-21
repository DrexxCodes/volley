// The only module that talks to the Go backend. Wails injects
// `window.go.api.Service.<Method>` and `window.runtime` at runtime, so there is
// no generated code to import and the UI can be type-checked on its own.

import type {
  AppInfo,
  Environment,
  ExportedFile,
  ExportFormat,
  FolderMeta,
  HistoryEntry,
  ImportFormat,
  ImportSummary,
  LoadConfig,
  LoadResult,
  MockConfig,
  MockLog,
  MockStatus,
  OAuth2,
  Request,
  ResolvedVariable,
  Response,
  RunConfig,
  RunSummary,
  Settings,
  SnippetLanguage,
  TreeNode,
  UpdateInfo,
} from '../types/models'

type Method = (...args: unknown[]) => Promise<unknown>

interface WailsRuntime {
  EventsOn?: (name: string, cb: (...data: any[]) => void) => (() => void) | void
  EventsOff?: (name: string) => void
  BrowserOpenURL?: (url: string) => void
  ClipboardSetText?: (text: string) => Promise<boolean>
}

declare global {
  interface Window {
    go?: { api?: { Service?: Record<string, Method> } }
    runtime?: WailsRuntime
  }
}

export const BACKEND_MISSING =
  'The Volley backend is not available. Start the app with `wails dev` or run a built binary.'

export function backendAvailable(): boolean {
  return Boolean(window.go?.api?.Service)
}

async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  const svc = window.go?.api?.Service
  if (!svc || typeof svc[method] !== 'function') throw new Error(BACKEND_MISSING)
  try {
    return (await svc[method](...args)) as T
  } catch (e) {
    // Wails rejects with the Go error string.
    throw new Error(typeof e === 'string' ? e : ((e as Error)?.message ?? String(e)))
  }
}

export const api = {
  appInfo: () => call<AppInfo>('AppInfo'),
  checkForUpdate: () => call<UpdateInfo>('CheckForUpdate'),
  releaseNotes: () => call<string>('ReleaseNotes'),
  installUpdate: () => call<string>('InstallUpdate'),

  // Sending. `path` is the saved request path ('' for drafts) and is used to
  // resolve inherited headers, auth and variables. `runId` is a unique id the
  // UI chooses so the request can be cancelled with `cancel(runId)`.
  sendRequest: (req: Request, path: string, runId: string) =>
    call<Response>('SendRequest', req, path, runId),
  cancel: (runId: string) => call<void>('Cancel', runId),
  graphqlIntrospect: (req: Request, path: string) =>
    call<Response>('GraphQLIntrospect', req, path),
  parseCurl: (text: string) => call<Request>('ParseCurl', text),
  snippetLanguages: () => call<SnippetLanguage[]>('SnippetLanguages'),
  generateSnippet: (lang: string, req: Request, path: string) =>
    call<string>('GenerateSnippet', lang, req, path),
  fetchOAuth2Token: (cfg: OAuth2, path: string) => call<OAuth2>('FetchOAuth2Token', cfg, path),

  // Collections. Everything is addressed by tree path.
  listCollections: () => call<TreeNode[]>('ListCollections'),
  createCollection: (name: string) => call<TreeNode>('CreateCollection', name),
  createFolder: (parentPath: string, name: string) =>
    call<TreeNode>('CreateFolder', parentPath, name),
  createRequest: (parentPath: string, req: Request) =>
    call<TreeNode>('CreateRequest', parentPath, req),
  getRequest: (path: string) => call<Request>('GetRequest', path),
  saveRequest: (path: string, req: Request) => call<TreeNode>('SaveRequest', path, req),
  getFolderMeta: (path: string) => call<FolderMeta>('GetFolderMeta', path),
  saveFolderMeta: (path: string, meta: FolderMeta) => call<void>('SaveFolderMeta', path, meta),
  renameNode: (path: string, newName: string) => call<TreeNode>('RenameNode', path, newName),
  deleteNode: (path: string) => call<void>('DeleteNode', path),
  duplicateNode: (path: string) => call<TreeNode>('DuplicateNode', path),
  moveNode: (path: string, newParentPath: string) =>
    call<TreeNode>('MoveNode', path, newParentPath),

  // Environments and variables.
  listEnvironments: () => call<Environment[]>('ListEnvironments'),
  saveEnvironment: (env: Environment) => call<Environment>('SaveEnvironment', env),
  deleteEnvironment: (id: string) => call<void>('DeleteEnvironment', id),
  getGlobals: () => call<Environment>('GetGlobals'),
  saveGlobals: (env: Environment) => call<void>('SaveGlobals', env),
  setActiveEnvironment: (id: string) => call<void>('SetActiveEnvironment', id),
  listVariables: (path: string) => call<ResolvedVariable[]>('ListVariables', path),

  // History, settings, cookies.
  listHistory: () => call<HistoryEntry[]>('ListHistory'),
  deleteHistoryEntry: (id: string) => call<void>('DeleteHistoryEntry', id),
  clearHistory: () => call<void>('ClearHistory'),
  getSettings: () => call<Settings>('GetSettings'),
  saveSettings: (s: Settings) => call<Settings>('SaveSettings', s),
  clearCookies: () => call<void>('ClearCookies'),

  // Import / export.
  detectImportFormat: (text: string) => call<string>('DetectImportFormat', text),
  importData: (format: ImportFormat, text: string) =>
    call<ImportSummary>('ImportData', format, text),
  exportCollection: (path: string, format: ExportFormat) =>
    call<ExportedFile>('ExportCollection', path, format),

  // Runner and load test. Progress arrives as events (see `events`).
  runCollection: (cfg: RunConfig, runId: string) => call<RunSummary>('RunCollection', cfg, runId),
  runLoadTest: (cfg: LoadConfig, runId: string) => call<LoadResult>('RunLoadTest', cfg, runId),

  // Mock server.
  getMockConfig: () => call<MockConfig>('GetMockConfig'),
  saveMockConfig: (cfg: MockConfig) => call<void>('SaveMockConfig', cfg),
  startMock: () => call<MockStatus>('StartMock'),
  stopMock: () => call<MockStatus>('StopMock'),
  getMockStatus: () => call<MockStatus>('GetMockStatus'),
  getMockLogs: () => call<MockLog[]>('GetMockLogs'),
  clearMockLogs: () => call<void>('ClearMockLogs'),

  // WebSocket and SSE sessions. `id` is chosen by the UI (use the tab id).
  wsConnect: (id: string, req: Request, path: string) => call<void>('WSConnect', id, req, path),
  wsSend: (id: string, message: string, binary: boolean) =>
    call<void>('WSSend', id, message, binary),
  wsClose: (id: string) => call<void>('WSClose', id),
  sseConnect: (id: string, req: Request, path: string) => call<void>('SSEConnect', id, req, path),
  sseClose: (id: string) => call<void>('SSEClose', id),
}

// Backend event channels and their payload types:
//   runner:progress   RunResult      one per finished request during a run
//   loadtest:progress LoadProgress   about once per second during a load test
//   mock:log          MockLog        every request the mock server receives
//   stream:event      StreamEvent    WebSocket and SSE session activity
export type EventName =
  | 'update:progress'
  | 'update:installing'
  | 'runner:progress' | 'loadtest:progress' | 'mock:log' | 'stream:event'

export function onEvent<T>(name: EventName, cb: (data: T) => void): () => void {
  const rt = window.runtime
  if (!rt?.EventsOn) return () => {}
  const off = rt.EventsOn(name, cb as (...d: any[]) => void)
  return typeof off === 'function' ? off : () => rt.EventsOff?.(name)
}

export function openExternal(url: string): void {
  if (window.runtime?.BrowserOpenURL) window.runtime.BrowserOpenURL(url)
  else window.open(url, '_blank', 'noopener')
}
