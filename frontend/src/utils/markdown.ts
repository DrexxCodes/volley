// Very small markdown renderer for request docs: headings, bold, italic,
// inline code, code blocks, lists and links. Input is escaped first.
import { escapeHtml } from './highlight'

function inline(s: string): string {
  let t = escapeHtml(s)
  t = t.replace(/`([^`]+)`/g, '<code>$1</code>')
  t = t.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  t = t.replace(/(^|[^*])\*([^*]+)\*/g, '$1<em>$2</em>')
  t = t.replace(
    /\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g,
    (_m, label: string, url: string) => `<a href="#" data-href="${url}">${label}</a>`,
  )
  return t
}

export function renderMarkdown(src: string): string {
  const lines = src.split('\n')
  const out: string[] = []
  let inCode = false
  let inList = false
  const closeList = () => {
    if (inList) {
      out.push('</ul>')
      inList = false
    }
  }
  for (const line of lines) {
    if (line.trim().startsWith('```')) {
      closeList()
      out.push(inCode ? '</pre>' : '<pre>')
      inCode = !inCode
      continue
    }
    if (inCode) {
      out.push(escapeHtml(line) + '\n')
      continue
    }
    const h = /^(#{1,4})\s+(.*)$/.exec(line)
    if (h) {
      closeList()
      const level = (h[1] ?? '#').length
      out.push(`<h${level}>${inline(h[2] ?? '')}</h${level}>`)
      continue
    }
    const li = /^\s*[-*]\s+(.*)$/.exec(line)
    if (li) {
      if (!inList) {
        out.push('<ul>')
        inList = true
      }
      out.push(`<li>${inline(li[1] ?? '')}</li>`)
      continue
    }
    closeList()
    if (line.trim() === '') out.push('')
    else out.push(`<p>${inline(line)}</p>`)
  }
  closeList()
  if (inCode) out.push('</pre>')
  return out.join('\n')
}
