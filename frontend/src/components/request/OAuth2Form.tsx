import { useState } from 'react'
import { api } from '../../bridge/api'
import type { Auth, OAuth2, OAuth2Grant } from '../../types/models'
import { useNow } from '../../hooks/useNow'
import { errMsg, toast } from '../../store/toasts'
import { Icon } from '../common/Icon'
import { Select } from '../common/Select'
import { Pill } from '../common/Badge'
import { Spinner } from '../common/Spinner'

const DEFAULT_CFG: OAuth2 = {
  grantType: 'client_credentials',
  tokenUrl: '',
  clientId: '',
  clientSecret: '',
  clientAuth: 'basic',
  headerPrefix: 'Bearer',
  usePkce: true,
  redirectPort: 8085,
}

function formatRemaining(sec: number): string {
  const s = Math.max(0, Math.floor(sec))
  const m = Math.floor(s / 60)
  const h = Math.floor(m / 60)
  if (h > 0) return h + 'h ' + (m % 60) + 'm'
  if (m > 0) return m + 'm ' + (s % 60) + 's'
  return s + 's'
}

export function OAuth2Form({ auth, path, onChange }: { auth: Auth; path: string; onChange: (p: Partial<Auth>) => void }) {
  const cfg: OAuth2 = { ...DEFAULT_CFG, ...(auth.oauth2 ?? {}) }
  const [busy, setBusy] = useState(false)
  const [reveal, setReveal] = useState(false)
  const now = useNow(1000, cfg.expiresAt !== undefined && cfg.expiresAt > 0)
  const set = (p: Partial<OAuth2>) => onChange({ oauth2: { ...cfg, ...p } })

  const getToken = async () => {
    setBusy(true)
    try {
      const got = await api.fetchOAuth2Token(cfg, path)
      onChange({ oauth2: { ...cfg, ...got } })
      toast.success('Access token received')
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  const code = cfg.grantType === 'authorization_code'
  const remaining = cfg.expiresAt && cfg.expiresAt > 0 ? cfg.expiresAt - now / 1000 : null

  return (
    <div className="stack">
      <label className="field">
        <span className="field-label">Grant type</span>
        <Select<OAuth2Grant>
          value={cfg.grantType}
          ariaLabel="Grant type"
          options={[
            { value: 'client_credentials', label: 'Client credentials' },
            { value: 'password', label: 'Password' },
            { value: 'authorization_code', label: 'Authorization code' },
          ]}
          onChange={(g) => set({ grantType: g })}
        />
      </label>
      {code && (
        <Field label="Auth URL" value={cfg.authUrl ?? ''} onChange={(v) => set({ authUrl: v })} mono />
      )}
      <Field label="Token URL" value={cfg.tokenUrl} onChange={(v) => set({ tokenUrl: v })} mono />
      <Field label="Client ID" value={cfg.clientId} onChange={(v) => set({ clientId: v })} mono />
      <Field label="Client secret" value={cfg.clientSecret} onChange={(v) => set({ clientSecret: v })} mono secret />
      <Field label="Scope" value={cfg.scope ?? ''} onChange={(v) => set({ scope: v })} mono />
      {cfg.grantType === 'password' && (
        <>
          <Field label="Username" value={cfg.username ?? ''} onChange={(v) => set({ username: v })} />
          <Field label="Password" value={cfg.password ?? ''} onChange={(v) => set({ password: v })} secret />
        </>
      )}
      {code && (
        <div className="row gap">
          <label className="check">
            <input type="checkbox" checked={cfg.usePkce === true} onChange={(e) => set({ usePkce: e.target.checked })} />
            Use PKCE
          </label>
          <label className="inline-field">
            <span className="muted small">Redirect port</span>
            <input
              className="input input-sm"
              type="number"
              value={cfg.redirectPort ?? 8085}
              aria-label="Redirect port"
              onChange={(e) => set({ redirectPort: Number(e.target.value) || 0 })}
            />
          </label>
        </div>
      )}
      <label className="field">
        <span className="field-label">Client authentication</span>
        <Select
          value={cfg.clientAuth ?? 'basic'}
          ariaLabel="Client authentication"
          options={[
            { value: 'basic', label: 'Send as Basic auth header' },
            { value: 'body', label: 'Send in request body' },
          ]}
          onChange={(v) => set({ clientAuth: v })}
        />
      </label>
      <Field label="Header prefix" value={cfg.headerPrefix ?? 'Bearer'} onChange={(v) => set({ headerPrefix: v })} />
      <div className="row gap">
        <button type="button" className="btn btn-primary" disabled={busy} onClick={getToken}>
          {busy && <Spinner size={13} />} Get new access token
        </button>
        {code && <span className="muted small">A browser window opens so you can sign in.</span>}
      </div>
      {cfg.accessToken && (
        <div className="token-box">
          <div className="row gap">
            <strong>Access token</strong>
            {cfg.tokenType && <Pill>{cfg.tokenType}</Pill>}
            {remaining !== null &&
              (remaining <= 0 ? <Pill tone="err">Expired</Pill> : <Pill tone="ok">Expires in {formatRemaining(remaining)}</Pill>)}
          </div>
          <div className="row gap">
            <code className="token-text">{reveal ? cfg.accessToken : '\u2022'.repeat(Math.min(32, cfg.accessToken.length))}</code>
            <button type="button" className="icon-btn" aria-label="Reveal access token" onClick={() => setReveal(!reveal)}>
              <Icon name={reveal ? 'eye-off' : 'eye'} size={15} />
            </button>
          </div>
        </div>
      )}
    </div>
  )
}

function Field({ label, value, onChange, mono, secret }: { label: string; value: string; onChange: (v: string) => void; mono?: boolean; secret?: boolean }) {
  return (
    <label className="field">
      <span className="field-label">{label}</span>
      <input className={'input' + (mono ? ' mono' : '')} type={secret ? 'password' : 'text'} value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}
