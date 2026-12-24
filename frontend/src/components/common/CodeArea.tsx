import { useRef, type ChangeEvent, type KeyboardEvent } from 'react'
import { segsToHtml, tokenizeScript } from '../../utils/highlight'

interface Props {
  value: string
  onChange: (v: string) => void
  placeholder?: string
  minHeight?: number
  readOnly?: boolean
  ariaLabel?: string
  className?: string
  wrap?: boolean
  language?: 'ts' // colours the text as it is typed
}

// Monospace textarea where Tab inserts two spaces instead of moving focus.
export function CodeArea({ value, onChange, placeholder, minHeight = 160, readOnly, ariaLabel, className, wrap = false, language }: Props) {
  const layer = useRef<HTMLElement>(null)
  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key !== 'Tab' || e.shiftKey || e.ctrlKey || e.metaKey || readOnly) return
    e.preventDefault()
    const ta = e.currentTarget
    const s = ta.selectionStart
    const en = ta.selectionEnd
    const next = value.slice(0, s) + '  ' + value.slice(en)
    onChange(next)
    requestAnimationFrame(() => {
      ta.selectionStart = s + 2
      ta.selectionEnd = s + 2
    })
  }
  const area = (
    <textarea
      className={'code-area' + (className ? ' ' + className : '')}
      style={{ minHeight, whiteSpace: wrap && !language ? 'pre-wrap' : 'pre' }}
      value={value}
      readOnly={readOnly}
      placeholder={placeholder}
      aria-label={ariaLabel}
      spellCheck={false}
      autoCapitalize="off"
      autoCorrect="off"
      onKeyDown={onKeyDown}
      onChange={(e: ChangeEvent<HTMLTextAreaElement>) => onChange(e.target.value)}
      onScroll={(e) => {
        const { scrollLeft, scrollTop } = e.currentTarget
        if (layer.current) layer.current.style.transform = `translate(${-scrollLeft}px, ${-scrollTop}px)`
      }}
    />
  )
  if (!language) return area

  // The textarea's own text is invisible; a coloured copy sits right behind it.
  // segsToHtml escapes every piece of the text.
  return (
    <div className="code-wrap">
      <pre className="code-area code-layer" aria-hidden="true">
        <code ref={layer} dangerouslySetInnerHTML={{ __html: segsToHtml(tokenizeScript(value), '').html + '\n' }} />
      </pre>
      {area}
    </div>
  )
}
