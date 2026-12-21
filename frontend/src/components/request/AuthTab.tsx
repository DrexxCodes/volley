import { useState } from 'react'
import type { Auth, AuthType, Request } from '../../types/models'
import { Select } from '../common/Select'
import { Icon } from '../common/Icon'
import { OAuth2Form } from './OAuth2Form'
import type { UpdateRequest } from './types'

const TYPES: Array<{ value: AuthType; label: string }> = [
  { value: 'inherit', label: 'Inherit from parent' },
  { value: 'none', label: 'None' },
  { value: 'bearer', label: 'Bearer token' },
  { value: 'basic', label: 'Basic auth' },
  { value: 'apikey', label: 'API key' },
  { value: 'oauth2', label: 'OAuth 2.0' },
]

export function AuthTab({ req, path, update }: { req: Request; path: string; update: UpdateRequest }) {
  const auth = req.auth
  const setAuth = (p: Partial<Auth>) => update((r) => ({ ...r, auth: { ...r.auth, ...p } }))
  return (
    <div className="pane-pad">
      <AuthEditor auth={auth} path={path} onChange={setAuth} allowInherit />
    </div>
  )
}

// Shared by the request Auth tab and the folder settings modal.
export function AuthEditor({
  auth,
  path,
  onChange,
  allowInherit,
}: {
  auth: Auth
  path: string
  onChange: (p: Partial<Auth>) => void
  allowInherit: boolean
}) {
  const [reveal, setReveal] = useState(false)
  const types = allowInherit ? TYPES : TYPES.filter((t) => t.value !== 'inherit')
  const secretType = reveal ? 'text' : 'password'
  return (
    <div className="stack">
      <label className="field">
        <span className="field-label">Type</span>
        <Select value={auth.type} options={types} ariaLabel="Auth type" onChange={(t) => onChange({ type: t })} />
      </label>
      {auth.type === 'inherit' && (
        <p className="hint">Inherit uses the nearest parent folder or collection auth. Set it in the folder or collection settings.</p>
      )}
      {auth.type === 'none' && <p className="hint">No authorization is added to this request.</p>}
      {auth.type === 'bearer' && (
        <label className="field">
          <span className="field-label">Token</span>
          <div className="row gap">
            <input className="input mono grow" type={secretType} value={auth.token ?? ''} aria-label="Bearer token" onChange={(e) => onChange({ token: e.target.value })} />
            <button type="button" className="icon-btn" aria-label="Reveal token" onClick={() => setReveal(!reveal)}>
              <Icon name={reveal ? 'eye-off' : 'eye'} size={15} />
            </button>
          </div>
        </label>
      )}
      {auth.type === 'basic' && (
        <>
          <label className="field">
            <span className="field-label">Username</span>
            <input className="input" value={auth.username ?? ''} onChange={(e) => onChange({ username: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Password</span>
            <input className="input" type={secretType} value={auth.password ?? ''} onChange={(e) => onChange({ password: e.target.value })} />
          </label>
        </>
      )}
      {auth.type === 'apikey' && (
        <>
          <label className="field">
            <span className="field-label">Name</span>
            <input className="input mono" value={auth.keyName ?? ''} placeholder="X-API-Key" onChange={(e) => onChange({ keyName: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Value</span>
            <input className="input mono" type={secretType} value={auth.keyValue ?? ''} onChange={(e) => onChange({ keyValue: e.target.value })} />
          </label>
          <label className="field">
            <span className="field-label">Add to</span>
            <Select
              value={auth.keyIn ?? 'header'}
              options={[
                { value: 'header', label: 'Header' },
                { value: 'query', label: 'Query params' },
              ]}
              ariaLabel="API key location"
              onChange={(v) => onChange({ keyIn: v })}
            />
          </label>
        </>
      )}
      {auth.type === 'oauth2' && <OAuth2Form auth={auth} path={path} onChange={onChange} />}
    </div>
  )
}
