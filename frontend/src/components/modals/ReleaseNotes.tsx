import type { ReactNode } from 'react'
import { openExternal } from '../../bridge/api'

export const CHANGELOG_URL = 'https://github.com/DrexxCodes/volley/blob/main/CHANGELOG.md'

// Renders [text](https://…) as links and drops inline code backticks.
function inline(text: string): ReactNode[] {
  return text.split(/(\[[^\]]+\]\(https:\/\/[^)\s]+\))/).map((part, i) => {
    const m = /^\[([^\]]+)\]\((https:\/\/[^)\s]+)\)$/.exec(part)
    if (!m) return part.replace(/`/g, '')
    return (
      <a
        key={i}
        href={m[2]}
        onClick={(e) => {
          e.preventDefault()
          openExternal(m[2])
        }}
      >
        {m[1]}
      </a>
    )
  })
}

/** Shows one CHANGELOG.md version section: group headings and bullet points. */
export function ReleaseNotes({ notes }: { notes: string }) {
  return (
    <div>
      {notes.split('\n').map((line, i) => {
        if (!line.trim()) return null
        if (line.startsWith('### ')) return <h4 key={i} className="subhead">{line.slice(4)}</h4>
        if (line.startsWith('- ')) return <p key={i} style={{ margin: '4px 0' }}>• {inline(line.slice(2))}</p>
        return <p key={i}>{inline(line)}</p>
      })}
    </div>
  )
}
