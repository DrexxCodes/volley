import { useState } from 'react'
import { api } from '../../bridge/api'
import type { Body, BodyMode, FormField, KeyValue, Request } from '../../types/models'
import { errMsg, toast } from '../../store/toasts'
import { openModal } from '../../store/ui'
import { CodeArea } from '../common/CodeArea'
import { KeyValueTable } from '../common/KeyValueTable'
import { Select } from '../common/Select'
import { Spinner } from '../common/Spinner'
import { jsonError, tryPrettyJson } from '../../utils/highlight'
import { withBodyMode } from '../../utils/requestOps'
import { MultipartTable } from './MultipartTable'
import type { UpdateRequest } from './types'

const MODES: Array<{ value: BodyMode; label: string }> = [
  { value: 'none', label: 'None' },
  { value: 'json', label: 'JSON' },
  { value: 'text', label: 'Text' },
  { value: 'xml', label: 'XML' },
  { value: 'html', label: 'HTML' },
  { value: 'form-urlencoded', label: 'Form URL-encoded' },
  { value: 'multipart', label: 'Multipart' },
  { value: 'binary', label: 'Binary' },
  { value: 'graphql', label: 'GraphQL' },
]

interface Props {
  req: Request
  path: string
  update: UpdateRequest
}

export function BodyTab({ req, path, update }: Props) {
  const body = req.body
  const setBody = (p: Partial<Body>) => update((r) => ({ ...r, body: { ...r.body, ...p } }))

  return (
    <div className="pane-pad">
      <div className="row gap">
        <Select value={body.mode} options={MODES} ariaLabel="Body mode" onChange={(m) => update((r) => withBodyMode(r, m))} />
        {body.mode === 'graphql' && <span className="muted small">Method defaults to POST for GraphQL.</span>}
      </div>
      <div className="body-editor">
        {body.mode === 'none' && <p className="empty-note">This request has no body.</p>}
        {body.mode === 'json' && <JsonEditor value={body.raw} onChange={(v) => setBody({ raw: v })} />}
        {(body.mode === 'text' || body.mode === 'xml' || body.mode === 'html') && (
          <CodeArea value={body.raw} onChange={(v) => setBody({ raw: v })} minHeight={220} ariaLabel="Raw body" placeholder="Request body" />
        )}
        {body.mode === 'form-urlencoded' && (
          <KeyValueTable
            rows={(body.form ?? []).map((f) => ({ key: f.key, value: f.value, enabled: f.enabled }))}
            onChange={(rows: KeyValue[]) =>
              setBody({
                form: rows.map((r): FormField => ({ key: r.key, value: r.value, enabled: r.enabled, type: 'text' })),
              })
            }
            ariaPrefix="field"
          />
        )}
        {body.mode === 'multipart' && <MultipartTable fields={body.form ?? []} onChange={(form) => setBody({ form })} />}
        {body.mode === 'binary' && (
          <label className="field">
            <span className="field-label">File path</span>
            <input
              className="input mono"
              value={body.filePath ?? ''}
              placeholder="/path/to/file.bin"
              onChange={(e) => setBody({ filePath: e.target.value })}
            />
            <span className="hint">The path is read by the Volley backend on your machine when the request is sent.</span>
          </label>
        )}
        {body.mode === 'graphql' && <GraphQLEditor req={req} path={path} update={update} />}
      </div>
    </div>
  )
}

function JsonValidity({ text }: { text: string }) {
  const err = jsonError(text)
  if (text.trim() === '') return <span className="muted small">Empty</span>
  return err ? <span className="json-bad small">Invalid JSON: {err}</span> : <span className="json-ok small">Valid JSON</span>
}

function JsonEditor({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <>
      <div className="row gap toolbar">
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => {
            const p = tryPrettyJson(value)
            if (p === null) toast.error('Cannot beautify invalid JSON')
            else onChange(p)
          }}
        >
          Beautify
        </button>
        <button
          type="button"
          className="btn btn-sm"
          onClick={() => {
            try {
              onChange(JSON.stringify(JSON.parse(value)))
            } catch {
              toast.error('Cannot minify invalid JSON')
            }
          }}
        >
          Minify
        </button>
        <JsonValidity text={value} />
      </div>
      <CodeArea value={value} onChange={onChange} minHeight={240} ariaLabel="JSON body" placeholder='{ "key": "value" }' />
    </>
  )
}

function GraphQLEditor({ req, path, update }: { req: Request; path: string; update: UpdateRequest }) {
  const gql = req.body.graphql ?? { query: '', variables: '', operationName: '' }
  const [busy, setBusy] = useState(false)
  const setGql = (p: Partial<typeof gql>) =>
    update((r) => ({ ...r, body: { ...r.body, graphql: { ...gql, ...p } } }))

  const fetchSchema = async () => {
    setBusy(true)
    try {
      const res = await api.graphqlIntrospect(req, path)
      if (res.error) {
        toast.error(res.error)
        return
      }
      const text = res.bodyEncoding === 'text' ? res.body : ''
      openModal({ type: 'schema', text: tryPrettyJson(text) ?? text })
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="stack">
      <div className="row gap toolbar">
        <button type="button" className="btn btn-sm" disabled={busy} onClick={fetchSchema}>
          {busy && <Spinner size={12} />} Fetch schema
        </button>
        <label className="inline-field">
          <span className="muted small">Operation name</span>
          <input
            className="input input-sm"
            value={gql.operationName ?? ''}
            aria-label="Operation name"
            onChange={(e) => setGql({ operationName: e.target.value })}
          />
        </label>
      </div>
      <span className="field-label">Query</span>
      <CodeArea value={gql.query} onChange={(v) => setGql({ query: v })} minHeight={180} ariaLabel="GraphQL query" placeholder="query { ... }" />
      <div className="row gap">
        <span className="field-label">Variables (JSON)</span>
        <JsonValidity text={gql.variables} />
      </div>
      <CodeArea value={gql.variables} onChange={(v) => setGql({ variables: v })} minHeight={100} ariaLabel="GraphQL variables" placeholder="{}" />
    </div>
  )
}
