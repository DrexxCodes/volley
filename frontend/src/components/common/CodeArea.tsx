import type { ChangeEvent, KeyboardEvent } from 'react'

interface Props {
  value: string
  onChange: (v: string) => void
  placeholder?: string
  minHeight?: number
  readOnly?: boolean
  ariaLabel?: string
  className?: string
  wrap?: boolean
}

// Monospace textarea where Tab inserts two spaces instead of moving focus.
export function CodeArea({ value, onChange, placeholder, minHeight = 160, readOnly, ariaLabel, className, wrap = false }: Props) {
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
  return (
    <textarea
      className={'code-area' + (className ? ' ' + className : '')}
      style={{ minHeight, whiteSpace: wrap ? 'pre-wrap' : 'pre' }}
      value={value}
      readOnly={readOnly}
      placeholder={placeholder}
      aria-label={ariaLabel}
      spellCheck={false}
      autoCapitalize="off"
      autoCorrect="off"
      onKeyDown={onKeyDown}
      onChange={(e: ChangeEvent<HTMLTextAreaElement>) => onChange(e.target.value)}
    />
  )
}
