import { useMemo, useState } from 'react'
import type { Response } from '../../types/models'
import { base64ToBytes, copyText, downloadBlob } from '../../utils/download'
import { formatBytes } from '../../utils/format'
import { segsToHtml, tokenizeJson, tokenizeMarkup, tryPrettyJson } from '../../utils/highlight'
import type { Seg } from '../../utils/highlight'
import { toast } from '../../store/toasts'
import { Icon } from '../common/Icon'

type ViewMode = 'pretty' | 'raw' | 'preview'
type BodyKind = 'json' | 'xml' | 'html' | 'image' | 'text'

const LARGE = 1024 * 1024

function kindOf(res: Response): BodyKind {
  const ct = (res.contentType || '').toLowerCase()
  if (ct.startsWith('image/')) return 'image'
  if (ct.includes('json')) return 'json'
  if (ct.includes('html')) return 'html'
  if (ct.includes('xml')) return 'xml'
  if (res.bodyEncoding === 'text' && ct === '') {
    const t = res.body.trimStart()
    if ((t.startsWith('{') || t.startsWith('[')) && res.body.length < LARGE && tryPrettyJson(res.body) !== null) return 'json'
  }
  return 'text'
}

function extFor(res: Response): string {
  const ct = (res.contentType || '').toLowerCase()
  if (ct.includes('json')) return 'json'
  if (ct.includes('html')) return 'html'
  if (ct.includes('xml')) return 'xml'
  if (ct.includes('png')) return 'png'
  if (ct.includes('jpeg') || ct.includes('jpg')) return 'jpg'
  if (ct.includes('gif')) return 'gif'
  if (ct.includes('svg')) return 'svg'
  if (ct.includes('pdf')) return 'pdf'
  if (ct.includes('text')) return 'txt'
  return 'bin'
}

export function BodyView({ res }: { res: Response }) {
  const [mode, setMode] = useState<ViewMode>('pretty')
  const [query, setQuery] = useState('')
  const [wrap, setWrap] = useState(true)
  const isB64 = res.bodyEncoding === 'base64'
  const kind = kindOf(res)
  const large = !isB64 && res.body.length > LARGE
  const effective: ViewMode = isB64 ? 'preview' : mode

  const text = useMemo(() => {
    if (isB64) return ''
    if (effective === 'pretty' && kind === 'json' && !large) return tryPrettyJson(res.body) ?? res.body
    return res.body
  }, [res.body, isB64, effective, kind, large])

  const rendered = useMemo(() => {
    if (isB64 || effective === 'preview' || large) return null
    let segs: Seg[] = [{ t: text }]
    if (effective === 'pretty') {
      if (kind === 'json') segs = tokenizeJson(text)
      else if (kind === 'xml' || kind === 'html') segs = tokenizeMarkup(text)
    }
    return segsToHtml(segs, query)
  }, [text, effective, kind, query, large, isB64])

  const save = () => {
    const bytes = isB64 ? base64ToBytes(res.body) : res.body
    // Copy into a fresh ArrayBuffer-backed array so Blob accepts it.
    const part: BlobPart = typeof bytes === 'string' ? bytes : new Uint8Array(bytes)
    downloadBlob(new Blob([part], { type: res.contentType || 'application/octet-stream' }), 'response.' + extFor(res))
  }

  if (res.body === '' && !isB64) {
    return <p className="empty-note pad">The response has no body.</p>
  }

  return (
    <div className="body-view">
      <div className="body-toolbar">
        {!isB64 && (
          <div className="seg-toggle" role="group" aria-label="View mode">
            {(['pretty', 'raw', 'preview'] as ViewMode[]).map((m) => (
              <button key={m} type="button" className={mode === m ? 'active' : ''} onClick={() => setMode(m)}>
                {m === 'pretty' ? 'Pretty' : m === 'raw' ? 'Raw' : 'Preview'}
              </button>
            ))}
          </div>
        )}
        {!isB64 && effective !== 'preview' && !large && (
          <>
            <input
              className="input input-sm search-input"
              placeholder="Search"
              aria-label="Search in body"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
            {query !== '' && <span className="muted small">{rendered?.count ?? 0} matches</span>}
          </>
        )}
        <span className="grow" />
        {!isB64 && effective !== 'preview' && (
          <button type="button" className={'icon-btn' + (wrap ? ' on' : '')} aria-label="Toggle word wrap" title="Word wrap" onClick={() => setWrap(!wrap)}>
            <Icon name="wrap" size={15} />
          </button>
        )}
        {!isB64 && (
          <button
            type="button"
            className="icon-btn"
            aria-label="Copy body"
            title="Copy"
            onClick={async () => {
              if (await copyText(res.body)) toast.success('Copied')
              else toast.error('Copy failed')
            }}
          >
            <Icon name="copy" size={15} />
          </button>
        )}
        <button type="button" className="icon-btn" aria-label="Save body to file" title="Save as file" onClick={save}>
          <Icon name="download" size={15} />
        </button>
      </div>
      {large && effective !== 'preview' && (
        <div className="callout callout-warn">
          This body is {formatBytes(res.body.length)}. Highlighting and search are turned off for bodies over 1 MB.
        </div>
      )}
      <div className="body-scroll">
        {effective === 'preview' ? (
          <Preview res={res} kind={kind} isB64={isB64} onSave={save} />
        ) : large || rendered === null ? (
          <pre className={'code-out' + (wrap ? ' wrap' : '')}>{res.body}</pre>
        ) : (
          <pre className={'code-out' + (wrap ? ' wrap' : '')} dangerouslySetInnerHTML={{ __html: rendered.html }} />
        )}
      </div>
    </div>
  )
}

function Preview({ res, kind, isB64, onSave }: { res: Response; kind: BodyKind; isB64: boolean; onSave: () => void }) {
  if (kind === 'image' && isB64) {
    return (
      <div className="preview-center">
        <img className="preview-img" alt="Response preview" src={'data:' + res.contentType + ';base64,' + res.body} />
      </div>
    )
  }
  if (kind === 'html' && !isB64) {
    return <iframe className="preview-frame" sandbox="" srcDoc={res.body} title="HTML preview" />
  }
  if (isB64) {
    return (
      <div className="preview-center stack">
        <p>This is binary data ({res.contentType || 'unknown type'}), {formatBytes(res.size)}.</p>
        <button type="button" className="btn btn-primary" onClick={onSave}>
          <Icon name="download" size={14} /> Download
        </button>
      </div>
    )
  }
  if (kind === 'image') {
    return (
      <div className="preview-center">
        <img className="preview-img" alt="Response preview" src={'data:' + res.contentType + ';utf8,' + encodeURIComponent(res.body)} />
      </div>
    )
  }
  return <pre className="code-out wrap">{res.body}</pre>
}
