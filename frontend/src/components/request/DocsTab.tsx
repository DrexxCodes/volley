import { useState } from 'react'
import type { MouseEvent } from 'react'
import { openExternal } from '../../bridge/api'
import type { Request } from '../../types/models'
import { renderMarkdown } from '../../utils/markdown'
import { CodeArea } from '../common/CodeArea'
import type { UpdateRequest } from './types'

export function DocsTab({ req, update }: { req: Request; update: UpdateRequest }) {
  const [reading, setReading] = useState((req.docs ?? '') !== '')
  const docs = req.docs ?? ''

  const onClick = (e: MouseEvent<HTMLDivElement>) => {
    const a = (e.target as HTMLElement).closest('a')
    const href = a?.getAttribute('data-href')
    if (href) {
      e.preventDefault()
      openExternal(href)
    }
  }

  return (
    <div className="pane-pad stack">
      <div className="row gap">
        <button type="button" className={'btn btn-sm' + (!reading ? ' btn-primary' : '')} onClick={() => setReading(false)}>
          Edit
        </button>
        <button type="button" className={'btn btn-sm' + (reading ? ' btn-primary' : '')} onClick={() => setReading(true)}>
          Read
        </button>
        <span className="muted small">Markdown: headings, **bold**, `code`, lists and links.</span>
      </div>
      {reading ? (
        docs.trim() === '' ? (
          <p className="empty-note">No notes yet.</p>
        ) : (
          <div className="markdown" onClick={onClick} dangerouslySetInnerHTML={{ __html: renderMarkdown(docs) }} />
        )
      ) : (
        <CodeArea
          value={docs}
          onChange={(v) => update((r) => ({ ...r, docs: v }))}
          minHeight={260}
          wrap
          ariaLabel="Request notes"
          placeholder="# Notes about this request"
        />
      )}
    </div>
  )
}
