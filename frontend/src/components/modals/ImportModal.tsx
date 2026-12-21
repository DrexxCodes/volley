import { useRef, useState } from 'react'
import { api } from '../../bridge/api'
import type { ImportFormat, ImportSummary } from '../../types/models'
import { errMsg, toast } from '../../store/toasts'
import { refreshEnvironments, refreshTree } from '../../store/workspace'
import { readFileText } from '../../utils/download'
import { Select } from '../common/Select'
import { Spinner } from '../common/Spinner'
import { Modal } from './Modal'

export function ImportModal({ onClose }: { onClose: () => void }) {
  const [text, setText] = useState('')
  const [format, setFormat] = useState<ImportFormat>('auto')
  const [detected, setDetected] = useState('')
  const [busy, setBusy] = useState(false)
  const [drag, setDrag] = useState(false)
  const [summary, setSummary] = useState<ImportSummary | null>(null)
  const fileRef = useRef<HTMLInputElement | null>(null)

  const detect = async (t: string) => {
    if (t.trim() === '') {
      setDetected('')
      return
    }
    try {
      setDetected(await api.detectImportFormat(t))
    } catch {
      setDetected('')
    }
  }

  const load = async (file: File | undefined) => {
    if (!file) return
    try {
      const t = await readFileText(file)
      setText(t)
      void detect(t)
    } catch (e) {
      toast.error(errMsg(e))
    }
  }

  const run = async () => {
    setBusy(true)
    try {
      const res = await api.importData(format, text)
      setSummary(res)
      await Promise.all([refreshTree(), refreshEnvironments()])
      toast.success('Import finished')
    } catch (e) {
      toast.error(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Import"
      onClose={onClose}
      width={640}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>{summary ? 'Close' : 'Cancel'}</button>
          {!summary && (
            <button type="button" className="btn btn-primary" disabled={busy || text.trim() === ''} onClick={() => void run()}>
              {busy && <Spinner size={13} />} Import
            </button>
          )}
        </>
      }
    >
      {summary ? (
        <div className="stack">
          <p>
            Imported <strong>{summary.requests}</strong> requests and <strong>{summary.environments}</strong> environments from{' '}
            <strong>{summary.format}</strong>.
          </p>
          {summary.collections.length > 0 && <p className="muted">Collections: {summary.collections.join(', ')}</p>}
          {(summary.warnings ?? []).length > 0 && (
            <div className="callout callout-warn">
              <strong>Warnings</strong>
              <ul>
                {summary.warnings.map((w, i) => (
                  <li key={i}>{w}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      ) : (
        <div className="stack">
          <div
            className={'dropzone' + (drag ? ' drag' : '')}
            onDragOver={(e) => {
              e.preventDefault()
              setDrag(true)
            }}
            onDragLeave={() => setDrag(false)}
            onDrop={(e) => {
              e.preventDefault()
              setDrag(false)
              void load(e.dataTransfer.files[0])
            }}
          >
            <p>Drop a file here</p>
            <button type="button" className="btn btn-sm" onClick={() => fileRef.current?.click()}>
              Choose file
            </button>
            <input ref={fileRef} type="file" hidden onChange={(e) => void load(e.target.files?.[0])} />
          </div>
          <label className="field">
            <span className="field-label">Or paste text (cURL command, Postman, Insomnia, OpenAPI or Volley JSON)</span>
            <textarea
              className="code-area"
              style={{ minHeight: 150 }}
              value={text}
              spellCheck={false}
              onChange={(e) => setText(e.target.value)}
              onBlur={() => void detect(text)}
            />
          </label>
          <div className="row gap">
            <label className="inline-field">
              <span className="muted small">Format</span>
              <Select
                value={format}
                ariaLabel="Import format"
                options={[
                  { value: 'auto', label: 'Auto detect' },
                  { value: 'curl', label: 'cURL' },
                  { value: 'postman', label: 'Postman' },
                  { value: 'insomnia', label: 'Insomnia' },
                  { value: 'openapi', label: 'OpenAPI' },
                  { value: 'volley', label: 'Volley' },
                ]}
                onChange={setFormat}
              />
            </label>
            {detected && <span className="muted small">Detected: {detected}</span>}
          </div>
        </div>
      )}
    </Modal>
  )
}
