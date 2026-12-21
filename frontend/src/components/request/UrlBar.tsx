import type { ClipboardEvent } from 'react'
import { api } from '../../bridge/api'
import { useVariables } from '../../hooks/useVariables'
import { errMsg, toast } from '../../store/toasts'
import type { Tab } from '../../store/tabs'
import { updateRequest } from '../../store/tabs'
import { VarInput } from '../common/VarInput'
import { normalizeRequest } from '../../utils/defaults'
import { METHODS, methodClass, withUrl } from '../../utils/requestOps'
import { nameFromUrl, paramsFromUrl } from '../../utils/url'

interface Props {
  tab: Tab
}

export function UrlBar({ tab }: Props) {
  const req = tab.request
  const vars = useVariables(tab.path)
  const isHttp = req.kind === 'http'

  const onPaste = (e: ClipboardEvent<HTMLInputElement>) => {
    const text = e.clipboardData.getData('text')
    if (!/^\s*curl\s/.test(text)) return
    e.preventDefault()
    api
      .parseCurl(text)
      .then((parsed) => {
        const next = normalizeRequest(parsed)
        updateRequest(tab.id, (old) => ({
          ...next,
          id: old.id,
          kind: old.kind,
          name: nameFromUrl(next.url),
          params: paramsFromUrl(next.url, []),
        }))
        toast.success('Imported cURL command')
      })
      .catch((err) => toast.error(errMsg(err)))
  }

  return (
    <div className="url-bar">
      {isHttp ? (
        <>
          <input
            className={'method-input ' + methodClass(req.method)}
            value={req.method}
            list="method-list"
            aria-label="HTTP method"
            spellCheck={false}
            onChange={(e) => updateRequest(tab.id, (r) => ({ ...r, method: e.target.value.toUpperCase() }))}
          />
          <datalist id="method-list">
            {METHODS.map((m) => (
              <option key={m} value={m} />
            ))}
          </datalist>
        </>
      ) : (
        <span className={'method-input static ' + methodClass(req.kind === 'websocket' ? 'WS' : 'SSE')}>
          {req.kind === 'websocket' ? 'WS' : 'SSE'}
        </span>
      )}
      <VarInput
        value={req.url}
        vars={vars}
        ariaLabel="Request URL"
        placeholder={
          req.kind === 'websocket' ? 'wss://echo.example.com/socket' : 'Enter URL or paste a cURL command'
        }
        onChange={(v) => updateRequest(tab.id, (r) => withUrl(r, v))}
        onPaste={onPaste}
      />
    </div>
  )
}
