import { useEffect, useState } from 'react'
import { api, onEvent, openExternal } from '../../bridge/api'
import type { UpdateInfo } from '../../types/models'
import { errMsg } from '../../store/toasts'
import { CHANGELOG_URL, ReleaseNotes } from './ReleaseNotes'

export function UpdatesPanel() {
  const [current, setCurrent] = useState('')
  const [info, setInfo] = useState<UpdateInfo | null>(null)
  const [busy, setBusy] = useState<'' | 'check' | 'install'>('')
  const [message, setMessage] = useState('')

  const [percent, setPercent] = useState<number | null>(null)
  const [installing, setInstalling] = useState(false)

  useEffect(() => {
    const offProgress = onEvent<{ done: number; total: number }>('update:progress', (p) =>
      setPercent(p.total > 0 ? Math.round((p.done * 100) / p.total) : null),
    )
    const offInstalling = onEvent<null>('update:installing', () => setInstalling(true))
    return () => {
      offProgress()
      offInstalling()
    }
  }, [])

  useEffect(() => {
    api.appInfo().then((a) => setCurrent(a.version)).catch(() => {})
  }, [])

  const run = async (kind: 'check' | 'install') => {
    setBusy(kind)
    setMessage('')
    setPercent(null)
    setInstalling(false)
    try {
      if (kind === 'check') setInfo(await api.checkForUpdate())
      else {
        await api.installUpdate()
        setMessage('Update installed. Restarting Volley…')
      }
    } catch (e) {
      setMessage(errMsg(e))
    } finally {
      setBusy('')
    }
  }

  return (
    <div className="form-grid">
      <div className="field span2">
        <span className="field-label">Installed version</span>
        <span>{current || 'Unknown'}</span>
      </div>
      <div className="row gap span2">
        <button type="button" className="btn" disabled={busy !== ''} onClick={() => void run('check')}>
          {busy === 'check' ? 'Checking…' : 'Check for updates'}
        </button>
        {info?.available && (
          <button type="button" className="btn btn-primary" disabled={busy !== ''} onClick={() => void run('install')}>
            {busy === 'install' ? (installing ? 'Installing…' : 'Downloading…') : `Download and install ${info.latest}`}
          </button>
        )}
        {info && (
          <button type="button" className="btn" onClick={() => window.runtime?.BrowserOpenURL?.(info.url)}>
            View on GitHub
          </button>
        )}
      </div>
      {busy === 'install' && (
        <div className="field span2" role="status">
          <progress
            style={{ width: '100%', accentColor: '#22C55E' }}
            max={100}
            value={installing ? 100 : (percent ?? undefined)}
          />
          <span className="hint">
            {installing ? 'Verified. Installing…' : percent === null ? 'Downloading…' : `Downloading… ${percent}%`}
          </span>
        </div>
      )}
      {info && !info.available && <span className="hint span2">You’re up to date.</span>}
      {info?.available && (
        <>
          <span className="hint span2">
            Save your open requests first. Volley closes and restarts to finish the update.
          </span>
          {info.notes && (
            <div className="span2" style={{ maxHeight: 180, overflow: 'auto' }}>
              <ReleaseNotes notes={info.notes} />
            </div>
          )}
        </>
      )}
      <div className="span2">
        <button type="button" className="btn btn-sm" onClick={() => openExternal(CHANGELOG_URL)}>
          View changelog on GitHub
        </button>
      </div>
      {message && <span className="hint span2" role="status">{message}</span>}
    </div>
  )
}
