import { useEffect, useState } from 'react'
import { api } from '../../bridge/api'
import type { SnippetLanguage } from '../../types/models'
import { getTab } from '../../store/tabs'
import { errMsg, toast } from '../../store/toasts'
import { copyText } from '../../utils/download'
import { Select } from '../common/Select'
import { Modal } from './Modal'

export function SnippetModal({ tabId, onClose }: { tabId: string; onClose: () => void }) {
  const tab = getTab(tabId)
  const [langs, setLangs] = useState<SnippetLanguage[]>([])
  const [lang, setLang] = useState('curl')
  const [code, setCode] = useState('')
  const [err, setErr] = useState('')

  useEffect(() => {
    api
      .snippetLanguages()
      .then((l) => {
        setLangs(l ?? [])
        const first = l?.[0]
        if (first && !l.some((x) => x.id === 'curl')) setLang(first.id)
      })
      .catch((e) => setErr(errMsg(e)))
  }, [])

  useEffect(() => {
    if (!tab) return
    let live = true
    api
      .generateSnippet(lang, tab.request, tab.path)
      .then((c) => {
        if (live) {
          setCode(c)
          setErr('')
        }
      })
      .catch((e) => {
        if (live) setErr(errMsg(e))
      })
    return () => {
      live = false
    }
  }, [lang, tab])

  return (
    <Modal
      title="Code snippet"
      onClose={onClose}
      width={720}
      footer={
        <>
          <button
            type="button"
            className="btn"
            onClick={async () => {
              if (await copyText(code)) toast.success('Copied')
              else toast.error('Copy failed')
            }}
          >
            Copy
          </button>
          <button type="button" className="btn btn-primary" onClick={onClose}>Close</button>
        </>
      }
    >
      <div className="stack">
        <Select
          value={lang}
          ariaLabel="Language"
          options={langs.map((l) => ({ value: l.id, label: l.label }))}
          onChange={setLang}
        />
        {err ? <div className="callout callout-err">{err}</div> : <pre className="code-view">{code}</pre>}
      </div>
    </Modal>
  )
}
