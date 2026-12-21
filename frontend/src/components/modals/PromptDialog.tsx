import { useState } from 'react'
import { Modal } from './Modal'

interface Props {
  title: string
  label: string
  initial: string
  confirmLabel: string
  onSubmit: (value: string) => void
  onClose: () => void
}

export function PromptDialog({ title, label, initial, confirmLabel, onSubmit, onClose }: Props) {
  const [value, setValue] = useState(initial)
  const submit = () => {
    const v = value.trim()
    if (v === '') return
    onClose()
    onSubmit(v)
  }
  return (
    <Modal
      title={title}
      onClose={onClose}
      width={420}
      footer={
        <>
          <button type="button" className="btn" onClick={onClose}>
            Cancel
          </button>
          <button type="button" className="btn btn-primary" disabled={value.trim() === ''} onClick={submit}>
            {confirmLabel}
          </button>
        </>
      }
    >
      <label className="field">
        <span className="field-label">{label}</span>
        <input
          className="input"
          autoFocus
          value={value}
          onFocus={(e) => e.currentTarget.select()}
          onChange={(e) => setValue(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') submit()
          }}
        />
      </label>
    </Modal>
  )
}
