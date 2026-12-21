import type { ChangeEvent } from 'react'

export interface Option<T extends string> {
  value: T
  label: string
}

interface Props<T extends string> {
  value: T
  options: Array<Option<T>>
  onChange: (v: T) => void
  ariaLabel?: string
  className?: string
  disabled?: boolean
}

export function Select<T extends string>({ value, options, onChange, ariaLabel, className, disabled }: Props<T>) {
  return (
    <select
      className={'select' + (className ? ' ' + className : '')}
      value={value}
      disabled={disabled}
      aria-label={ariaLabel}
      onChange={(e: ChangeEvent<HTMLSelectElement>) => onChange(e.target.value as T)}
    >
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  )
}
