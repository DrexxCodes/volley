import { useEffect, useRef } from 'react'
import type { ChangeEvent, ClipboardEvent, KeyboardEvent, ReactNode } from 'react'
import type { ResolvedVariable } from '../../types/models'

interface Props {
  value: string
  onChange: (v: string) => void
  vars: Map<string, ResolvedVariable>
  placeholder?: string
  ariaLabel?: string
  className?: string
  onPaste?: (e: ClipboardEvent<HTMLInputElement>) => void
  onKeyDown?: (e: KeyboardEvent<HTMLInputElement>) => void
}

// A transparent input stacked over a mirror div that paints {{variables}}
// green (resolvable) or red (missing). Both use identical text metrics, and
// the mirror's scroll position follows the input's.
export function VarInput({ value, onChange, vars, placeholder, ariaLabel, className, onPaste, onKeyDown }: Props) {
  const mirrorRef = useRef<HTMLDivElement | null>(null)
  const inputRef = useRef<HTMLInputElement | null>(null)

  const syncScroll = () => {
    if (mirrorRef.current && inputRef.current) mirrorRef.current.scrollLeft = inputRef.current.scrollLeft
  }
  useEffect(syncScroll, [value])

  const parts: ReactNode[] = value.split(/(\{\{[^{}]*\}\})/).map((chunk, i) => {
    if (i % 2 === 0) return chunk
    const name = chunk.slice(2, -2).trim()
    return (
      <span key={i} className={vars.has(name) ? 'var-ok' : 'var-bad'} title={vars.has(name) ? 'Resolves to a value' : 'Not defined'}>
        {chunk}
      </span>
    )
  })

  return (
    <div className={'var-input' + (className ? ' ' + className : '')}>
      <div ref={mirrorRef} className="var-mirror" aria-hidden="true">
        {parts}
        {'\u200b'}
      </div>
      <input
        ref={inputRef}
        className="var-field"
        value={value}
        placeholder={placeholder}
        aria-label={ariaLabel}
        spellCheck={false}
        autoCapitalize="off"
        autoCorrect="off"
        onChange={(e: ChangeEvent<HTMLInputElement>) => onChange(e.target.value)}
        onScroll={syncScroll}
        onKeyUp={syncScroll}
        onSelect={syncScroll}
        onPaste={onPaste}
        onKeyDown={onKeyDown}
      />
    </div>
  )
}
